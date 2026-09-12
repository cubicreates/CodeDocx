package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/codedocx/codedocx-cli/internal/browser"
	"github.com/codedocx/codedocx-cli/internal/mobile"
	"github.com/codedocx/codedocx-cli/internal/notebook"
	"github.com/codedocx/codedocx-cli/internal/runner"
)

// DocPayload matches DocumentRequest in core-rust.
type DocPayload struct {
	Title    string            `json:"title"`
	Subtitle *string           `json:"subtitle,omitempty"`
	Author   *string           `json:"author,omitempty"`
	Styling  map[string]any    `json:"styling"`
	Metadata map[string]string `json:"metadata,omitempty"`
	Blocks   []map[string]any  `json:"blocks"`
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	subcommand := os.Args[1]

	switch subcommand {
	case "run":
		handleRun(os.Args[2:])
	case "notebook":
		handleNotebook(os.Args[2:])
	case "preview":
		handlePreview(os.Args[2:])
	case "mobile":
		handleMobile(os.Args[2:])
	case "pipe":
		handlePipe()
	case "version", "--version", "-v":
		fmt.Println("CodeDocx Supervisor CLI v0.1.0")
	case "help", "--help", "-h":
		printHelp()
	default:
		// If first arg is a file path, treat as `codedocx run <file>`
		if _, err := os.Stat(subcommand); err == nil {
			handleRun(os.Args[1:])
		} else {
			fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", subcommand)
			printHelp()
			os.Exit(1)
		}
	}
}

func printHelp() {
	fmt.Println(`CodeDocx — Automated Multi-Runtime IDE Extension & Assignment Report Compiler

Usage:
  codedocx run <source_file> [options]       Execute file and generate .docx lab report
  codedocx notebook <file.ipynb> [options]   Compile Jupyter Notebook to .docx
  codedocx preview <local_url> [options]     Capture headless web preview states
  codedocx mobile [options]                  Capture screen from connected ADB device
  codedocx pipe                              Read JSON payload from stdin (IDE Bridge mode)
  codedocx version                           Show version info

Options for 'run':
  --output <path>       Destination .docx path (default: <filename>_Report.docx)
  --stdin <text>        Interactive stdin data to pipe to process
  --stdin-file <path>   File containing stdin data
  --capture-plots       Silently intercept Matplotlib/Seaborn plots (Python only)
  --code-only           Skip execution; only snapshot syntax card
  --metadata <pairs>    Comma-separated metadata (e.g. "Name=Alice,Roll=101")
  --theme <name>        Syntax highlighting theme (default: base16-ocean.dark)
  --timeout <seconds>   Execution timeout limit in seconds (default: 10s)
  --title <title>       Document title`)
}

func handleRun(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	outputPath := fs.String("output", "", "Output .docx path")
	stdinData := fs.String("stdin", "", "Interactive stdin text")
	stdinFile := fs.String("stdin-file", "", "File containing stdin data")
	capturePlots := fs.Bool("capture-plots", true, "Capture Matplotlib plots")
	codeOnly := fs.Bool("code-only", false, "Snapshot code only without execution")
	rawMetadata := fs.String("metadata", "", "Metadata key=value pairs")
	theme := fs.String("theme", "base16-ocean.dark", "Syntax theme")
	timeoutSec := fs.Int("timeout", 10, "Execution timeout in seconds")
	docTitle := fs.String("title", "", "Document title")

	_ = fs.Parse(args)
	remaining := fs.Args()
	if len(remaining) == 0 {
		fmt.Fprintln(os.Stderr, "Error: missing source file argument")
		os.Exit(1)
	}
	sourceFile := remaining[0]

	fileBytes, err := os.ReadFile(sourceFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading source file %s: %v\n", sourceFile, err)
		os.Exit(1)
	}
	sourceCode := string(fileBytes)

	// Determine output path
	if *outputPath == "" {
		ext := filepath.Ext(sourceFile)
		base := strings.TrimSuffix(sourceFile, ext)
		*outputPath = base + "_Report.docx"
	}

	// Prepare stdin
	actualStdin := *stdinData
	if *stdinFile != "" {
		if content, err := os.ReadFile(*stdinFile); err == nil {
			actualStdin = string(content)
		}
	}

	metadata := parseMetadata(*rawMetadata)
	title := *docTitle
	if title == "" {
		title = fmt.Sprintf("Lab Report: %s", filepath.Base(sourceFile))
	}

	ctx := context.Background()
	var execRes *runner.ExecutionResult
	var plots []runner.CapturedPlot

	ext := strings.ToLower(filepath.Ext(sourceFile))
	lang := strings.TrimPrefix(ext, ".")

	if !*codeOnly {
		var extraEnv []string
		var pyHook *runner.PythonPlotHook

		if *capturePlots && ext == ".py" {
			hook, env, err := runner.SetupPythonPlotHook()
			if err == nil {
				pyHook = hook
				extraEnv = env
				defer pyHook.Cleanup()
			}
		}

		fmt.Printf("Executing %s...\n", filepath.Base(sourceFile))
		res, err := runner.ExecuteSource(ctx, sourceFile, actualStdin, extraEnv, time.Duration(*timeoutSec)*time.Second)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Execution failed: %v\n", err)
		}
		execRes = res

		if pyHook != nil {
			collected, _ := pyHook.CollectPlots()
			plots = collected
		}
	}

	// Assemble Payload
	payload := DocPayload{
		Title: title,
		Styling: map[string]any{
			"fontFamily":       "Calibri",
			"codeFontFamily":   "Consolas",
			"primaryColor":     "003366",
			"secondaryColor":   "4A5568",
			"codeTheme":        *theme,
		},
		Metadata: metadata,
		Blocks:   []map[string]any{},
	}

	// Block 1: Source code snapshot
	payload.Blocks = append(payload.Blocks, map[string]any{
		"type":          "code_snapshot",
		"code":          sourceCode,
		"language":      lang,
		"filename":      filepath.Base(sourceFile),
		"line_numbers":  true,
		"window_chrome": true,
		"theme":         *theme,
	})

	// Block 2: Execution output (if not code-only)
	if execRes != nil {
		payload.Blocks = append(payload.Blocks, map[string]any{
			"type":               "execution_output",
			"stdout":             execRes.Stdout,
			"stderr":             execRes.Stderr,
			"execution_time_ms":  execRes.ExecutionTimeMs,
			"exit_code":          execRes.ExitCode,
		})
	}

	// Block 3: Plot Gallery
	if len(plots) > 0 {
		var imgList []map[string]any
		for _, p := range plots {
			imgList = append(imgList, map[string]any{
				"base64_png": p.Base64PNG,
				"caption":    p.Caption,
			})
		}
		payload.Blocks = append(payload.Blocks, map[string]any{
			"type":   "plot_gallery",
			"images": imgList,
		})
	}

	// Invoke Rust Engine
	if err := invokeRustEngine(payload, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Report generation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated report: %s\n", *outputPath)
}

func handleNotebook(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: missing notebook file (.ipynb)")
		os.Exit(1)
	}
	nbFile := args[0]
	parsedBlocks, err := notebook.ParseNotebookFile(nbFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse notebook: %v\n", err)
		os.Exit(1)
	}

	ext := filepath.Ext(nbFile)
	outPath := strings.TrimSuffix(nbFile, ext) + "_Notebook_Report.docx"

	payload := DocPayload{
		Title: fmt.Sprintf("Notebook Report: %s", filepath.Base(nbFile)),
		Styling: map[string]any{
			"fontFamily":       "Calibri",
			"codeFontFamily":   "Consolas",
			"primaryColor":     "003366",
			"secondaryColor":   "4A5568",
			"codeTheme":        "base16-ocean.dark",
		},
		Blocks: []map[string]any{},
	}

	for _, pb := range parsedBlocks {
		switch pb.Type {
		case "markdown":
			payload.Blocks = append(payload.Blocks, map[string]any{
				"type":    "markdown",
				"content": pb.Content,
			})
		case "code":
			payload.Blocks = append(payload.Blocks, map[string]any{
				"type":          "code_snapshot",
				"code":          pb.Content,
				"language":      pb.Language,
				"line_numbers":  true,
				"window_chrome": true,
			})

			if pb.Stdout != "" || pb.Stderr != "" {
				payload.Blocks = append(payload.Blocks, map[string]any{
					"type":      "execution_output",
					"stdout":    pb.Stdout,
					"stderr":    pb.Stderr,
					"exit_code": 0,
				})
			}

			for _, imgB64 := range pb.ImagesB64 {
				payload.Blocks = append(payload.Blocks, map[string]any{
					"type":       "image",
					"base64_png": imgB64,
					"caption":    "Notebook Output Plot",
				})
			}

			if pb.TableData != nil {
				payload.Blocks = append(payload.Blocks, map[string]any{
					"type":    "table",
					"title":   "DataFrame Preview",
					"headers": pb.TableData.Headers,
					"rows":    pb.TableData.Rows,
				})
			}
		}
	}

	if err := invokeRustEngine(payload, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "Report generation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated notebook report: %s\n", outPath)
}

func handlePreview(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Error: missing target URL (e.g. http://localhost:3000)")
		os.Exit(1)
	}
	targetURL := args[0]
	fmt.Printf("Capturing web preview for %s...\n", targetURL)

	res, err := browser.CaptureWebState(context.Background(), targetURL, browser.ViewportDesktop, nil, 20*time.Second)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Browser capture failed: %v\n", err)
		os.Exit(1)
	}

	outPath := "Web_Preview_Report.docx"
	payload := DocPayload{
		Title: fmt.Sprintf("Web UI Snapshot: %s", targetURL),
		Styling: map[string]any{
			"fontFamily":   "Calibri",
			"primaryColor": "003366",
		},
		Blocks: []map[string]any{
			{
				"type":       "image",
				"title":      "Viewport: Desktop (1920x1080)",
				"base64_png": res.InitialStateB64,
				"caption":    "Initial State",
			},
		},
	}

	if res.FinalStateB64 != "" {
		payload.Blocks = append(payload.Blocks, map[string]any{
			"type":       "image",
			"title":      "Post-Action View",
			"base64_png": res.FinalStateB64,
			"caption":    "Submitted State",
		})
	}

	if err := invokeRustEngine(payload, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "Report generation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated preview report: %s\n", outPath)
}

func handleMobile(args []string) {
	fmt.Println("Connecting to ADB...")
	b64, model, err := mobile.CaptureFirstAvailableDevice(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "ADB capture error: %v\n", err)
		os.Exit(1)
	}

	outPath := "Mobile_Screen_Report.docx"
	payload := DocPayload{
		Title: fmt.Sprintf("Android Device Capture (%s)", model),
		Styling: map[string]any{
			"fontFamily":   "Calibri",
			"primaryColor": "003366",
		},
		Blocks: []map[string]any{
			{
				"type":       "image",
				"title":      fmt.Sprintf("Framebuffer: %s", model),
				"base64_png": b64,
				"caption":    "Native Framebuffer Capture via ADB",
			},
		},
	}

	if err := invokeRustEngine(payload, outPath); err != nil {
		fmt.Fprintf(os.Stderr, "Report generation failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully captured and generated: %s\n", outPath)
}

func handlePipe() {
	// Reads JSON from stdin and generates .docx file specified in the payload or argument
	inputBytes, err := io.ReadAll(os.Stdin)
	if err != nil {
		sendPipeResponse(false, "", fmt.Sprintf("Failed to read stdin: %v", err))
		return
	}

	var req struct {
		Payload    DocPayload `json:"payload"`
		OutputPath string     `json:"output_path"`
	}

	if err := json.Unmarshal(inputBytes, &req); err != nil {
		sendPipeResponse(false, "", fmt.Sprintf("Invalid JSON request: %v", err))
		return
	}

	if req.OutputPath == "" {
		req.OutputPath = "CodeDocx_Report.docx"
	}

	if err := invokeRustEngine(req.Payload, req.OutputPath); err != nil {
		sendPipeResponse(false, "", fmt.Sprintf("Engine compilation error: %v", err))
		return
	}

	sendPipeResponse(true, req.OutputPath, "")
}

func sendPipeResponse(success bool, path, errMsg string) {
	resp := map[string]any{
		"success":     success,
		"output_path": path,
		"error":       errMsg,
	}
	out, _ := json.Marshal(resp)
	os.Stdout.Write(out)
	os.Stdout.Write([]byte("\n"))
}

func invokeRustEngine(payload DocPayload, outputPath string) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize payload: %w", err)
	}

	enginePath := findRustEngineBinary()
	if enginePath == "" {
		return fmt.Errorf("codedocx-core binary not found in PATH or project target directories. Please run 'make build-rust' or 'cargo build --release' inside core-rust")
	}

	cmd := exec.Command(enginePath, outputPath)
	cmd.Stdin = bytes.NewReader(payloadBytes)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("core engine execution failed: %w, stderr: %s", err, stderr.String())
	}

	return nil
}

func findRustEngineBinary() string {
	candidates := []string{
		"codedocx-core",
		"codedocx-core.exe",
		"./bin/codedocx-core",
		"./bin/codedocx-core.exe",
		"../bin/codedocx-core",
		"../bin/codedocx-core.exe",
		"../core-rust/target/release/codedocx-core",
		"../core-rust/target/release/codedocx-core.exe",
		"../core-rust/target/debug/codedocx-core",
		"../core-rust/target/debug/codedocx-core.exe",
		"./core-rust/target/release/codedocx-core",
		"./core-rust/target/release/codedocx-core.exe",
	}

	for _, cand := range candidates {
		if path, err := exec.LookPath(cand); err == nil {
			return path
		}
		if _, err := os.Stat(cand); err == nil {
			abs, err := filepath.Abs(cand)
			if err == nil {
				return abs
			}
			return cand
		}
	}

	return ""
}

func parseMetadata(raw string) map[string]string {
	meta := make(map[string]string)
	if raw == "" {
		return meta
	}
	parts := strings.Split(raw, ",")
	for _, p := range parts {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) == 2 {
			meta[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
		}
	}
	return meta
}
