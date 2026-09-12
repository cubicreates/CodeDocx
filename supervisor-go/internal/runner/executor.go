package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ExecutionResult holds output metrics from running a user source file.
type ExecutionResult struct {
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExitCode        int    `json:"exit_code"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
	TimedOut        bool   `json:"timed_out"`
	CompilerOutput  string `json:"compiler_output,omitempty"`
}

// LanguageStrategy defines compile and run configurations for an extension.
type LanguageStrategy struct {
	Name        string
	NeedsBuild  bool
	BuildCmd    func(src, out string) (string, []string)
	RunCmd      func(target string) (string, []string)
}

// GetStrategy returns the execution strategy based on file extension.
func GetStrategy(filePath string) (*LanguageStrategy, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".c":
		return &LanguageStrategy{
			Name:       "c",
			NeedsBuild: true,
			BuildCmd: func(src, out string) (string, []string) {
				return "gcc", []string{src, "-O2", "-Wall", "-o", out}
			},
			RunCmd: func(target string) (string, []string) {
				return target, []string{}
			},
		}, nil

	case ".cpp", ".cc", ".cxx":
		return &LanguageStrategy{
			Name:       "cpp",
			NeedsBuild: true,
			BuildCmd: func(src, out string) (string, []string) {
				return "g++", []string{src, "-std=c++17", "-O2", "-Wall", "-o", out}
			},
			RunCmd: func(target string) (string, []string) {
				return target, []string{}
			},
		}, nil

	case ".py":
		return &LanguageStrategy{
			Name:       "python",
			NeedsBuild: false,
			RunCmd: func(target string) (string, []string) {
				for _, candidate := range []string{"python3", "python", "py"} {
					if _, err := exec.LookPath(candidate); err == nil {
						return candidate, []string{target}
					}
				}
				return "python3", []string{target}
			},
		}, nil

	case ".java":
		return &LanguageStrategy{
			Name:       "java",
			NeedsBuild: true,
			BuildCmd: func(src, outDir string) (string, []string) {
				return "javac", []string{"-d", outDir, src}
			},
			RunCmd: func(target string) (string, []string) {
				// target is dir/ClassName
				dir := filepath.Dir(target)
				className := filepath.Base(target)
				return "java", []string{"-cp", dir, className}
			},
		}, nil

	case ".go":
		return &LanguageStrategy{
			Name:       "go",
			NeedsBuild: false,
			RunCmd: func(target string) (string, []string) {
				return "go", []string{"run", target}
			},
		}, nil

	case ".js":
		return &LanguageStrategy{
			Name:       "javascript",
			NeedsBuild: false,
			RunCmd: func(target string) (string, []string) {
				return "node", []string{target}
			},
		}, nil

	case ".rs":
		return &LanguageStrategy{
			Name:       "rust",
			NeedsBuild: true,
			BuildCmd: func(src, out string) (string, []string) {
				return "rustc", []string{src, "-O", "-o", out}
			},
			RunCmd: func(target string) (string, []string) {
				return target, []string{}
			},
		}, nil

	default:
		return nil, fmt.Errorf("unsupported source file extension: %s", ext)
	}
}

// ExecuteSource compiles (if required) and executes a source code file safely with timeout.
func ExecuteSource(
	parentCtx context.Context,
	filePath string,
	inputStdin string,
	extraEnv []string,
	timeout time.Duration,
) (*ExecutionResult, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid file path: %w", err)
	}

	strategy, err := GetStrategy(absPath)
	if err != nil {
		return nil, err
	}

	tmpDir, err := os.MkdirTemp("", "codedocx-run-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create sandbox temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	result := &ExecutionResult{}

	// 1. Compilation Phase
	runTarget := absPath
	if strategy.NeedsBuild {
		var buildProgram string
		var buildArgs []string

		if strategy.Name == "java" {
			base := filepath.Base(absPath)
			className := strings.TrimSuffix(base, filepath.Ext(base))
			runTarget = filepath.Join(tmpDir, className)
			buildProgram, buildArgs = strategy.BuildCmd(absPath, tmpDir)
		} else {
			binExt := ""
			if runtime.GOOS == "windows" {
				binExt = ".exe"
			}
			outBin := filepath.Join(tmpDir, "compiled_app"+binExt)
			runTarget = outBin
			buildProgram, buildArgs = strategy.BuildCmd(absPath, outBin)
		}

		buildCtx, buildCancel := context.WithTimeout(parentCtx, 30*time.Second)
		defer buildCancel()

		buildCmd := exec.CommandContext(buildCtx, buildProgram, buildArgs...)
		var buildOut bytes.Buffer
		buildCmd.Stdout = &buildOut
		buildCmd.Stderr = &buildOut

		if err := buildCmd.Run(); err != nil {
			result.ExitCode = 1
			if exitErr, ok := err.(*exec.ExitError); ok {
				result.ExitCode = exitErr.ExitCode()
			}
			result.Stderr = fmt.Sprintf("Build failed:\n%s", buildOut.String())
			result.CompilerOutput = buildOut.String()
			return result, nil
		}
	}

	// 2. Execution Phase with Timeout Guard & Process Isolation
	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	runProgram, runArgs := strategy.RunCmd(runTarget)
	cmd := exec.CommandContext(ctx, runProgram, runArgs...)
	cmd.Dir = filepath.Dir(absPath)

	// Combine environments
	cmd.Env = append(os.Environ(), extraEnv...)

	// Setup process isolation attributes
	setupProcessGroup(cmd)

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	if inputStdin != "" {
		cmd.Stdin = strings.NewReader(inputStdin)
	}

	startTime := time.Now()
	runErr := cmd.Start()
	if runErr != nil {
		return nil, fmt.Errorf("failed to start execution process: %w", runErr)
	}

	// Wait with timeout monitoring
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case <-ctx.Done():
		// Kill the entire process tree forcefully
		killProcessTree(cmd)
		result.TimedOut = true
		result.ExitCode = 124
		result.Stdout = stdoutBuf.String()
		result.Stderr = stderrBuf.String() + "\n[Execution terminated: timed out after " + timeout.String() + "]"
		result.ExecutionTimeMs = time.Since(startTime).Milliseconds()
		return result, nil

	case err := <-done:
		result.ExecutionTimeMs = time.Since(startTime).Milliseconds()
		result.Stdout = stdoutBuf.String()
		result.Stderr = stderrBuf.String()

		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				result.ExitCode = exitErr.ExitCode()
			} else {
				result.ExitCode = 1
				result.Stderr += "\n" + err.Error()
			}
		} else {
			result.ExitCode = 0
		}
		return result, nil
	}
}


