package runner

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CapturedPlot represents an intercepted Matplotlib/Seaborn plot rendered to PNG.
type CapturedPlot struct {
	Index     int    `json:"index"`
	FilePath  string `json:"file_path"`
	Base64PNG string `json:"base64_png"`
	Caption   string `json:"caption"`
}

// PythonPlotHook manages silent interception of matplotlib.pyplot.show().
type PythonPlotHook struct {
	OutputDir string
	HookDir   string
}

// SetupPythonPlotHook creates a temporary sitecustomize environment that intercepts matplotlib.
func SetupPythonPlotHook() (*PythonPlotHook, []string, error) {
	tmpDir, err := os.MkdirTemp("", "codedocx-pyhook-*")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create pyhook temp dir: %w", err)
	}

	plotsDir := filepath.Join(tmpDir, "plots")
	if err := os.MkdirAll(plotsDir, 0755); err != nil {
		os.RemoveAll(tmpDir)
		return nil, nil, fmt.Errorf("failed to create plots dir: %w", err)
	}

	// Python sitecustomize script that hooks matplotlib silently
	sitecustomizeContent := fmt.Sprintf(`
import os
import sys

# Force non-interactive backend
os.environ["MPLBACKEND"] = "Agg"

def _codedocx_hook():
    try:
        import matplotlib
        matplotlib.use("Agg", force=True)
        import matplotlib.pyplot as plt
        import atexit

        _plots_dir = %q
        _counter = 0

        def _custom_show(*args, **kwargs):
            nonlocal _counter
            _counter += 1
            out_file = os.path.join(_plots_dir, f"plot_{_counter:03d}.png")
            try:
                plt.savefig(out_file, dpi=300, bbox_inches="tight")
                plt.close()
            except Exception as e:
                sys.stderr.write(f"[CodeDocx] Failed to intercept plot: {e}\n")

        plt.show = _custom_show

        @atexit.register
        def _save_remaining():
            try:
                if plt.get_fignums():
                    _custom_show()
            except Exception:
                pass
    except ImportError:
        pass

_codedocx_hook()
`, plotsDir)

	hookScriptPath := filepath.Join(tmpDir, "sitecustomize.py")
	if err := os.WriteFile(hookScriptPath, []byte(sitecustomizeContent), 0644); err != nil {
		os.RemoveAll(tmpDir)
		return nil, nil, fmt.Errorf("failed to write sitecustomize.py: %w", err)
	}

	// Build environment variables
	currentPythonPath := os.Getenv("PYTHONPATH")
	var newPythonPath string
	if currentPythonPath != "" {
		newPythonPath = tmpDir + string(os.PathListSeparator) + currentPythonPath
	} else {
		newPythonPath = tmpDir
	}

	extraEnv := []string{
		"MPLBACKEND=Agg",
		"PYTHONPATH=" + newPythonPath,
	}

	hook := &PythonPlotHook{
		OutputDir: plotsDir,
		HookDir:   tmpDir,
	}

	return hook, extraEnv, nil
}

// CollectPlots reads all intercepted PNG plot files generated during execution.
func (h *PythonPlotHook) CollectPlots() ([]CapturedPlot, error) {
	if h.OutputDir == "" {
		return nil, nil
	}

	entries, err := os.ReadDir(h.OutputDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".png") {
			files = append(files, filepath.Join(h.OutputDir, e.Name()))
		}
	}

	sort.Strings(files)

	var plots []CapturedPlot
	for i, fPath := range files {
		data, err := os.ReadFile(fPath)
		if err != nil {
			continue
		}

		b64 := base64.StdEncoding.EncodeToString(data)
		caption := fmt.Sprintf("Plot %d (300 DPI)", i+1)

		plots = append(plots, CapturedPlot{
			Index:     i + 1,
			FilePath:  fPath,
			Base64PNG: b64,
			Caption:   caption,
		})
	}

	return plots, nil
}

// Cleanup removes temporary files created for the hook.
func (h *PythonPlotHook) Cleanup() {
	if h.HookDir != "" {
		_ = os.RemoveAll(h.HookDir)
	}
}
