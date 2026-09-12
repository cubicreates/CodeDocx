package browser

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// ViewportPreset defines common device emulation resolutions.
type ViewportPreset struct {
	Name         string
	Width        int64
	Height       int64
	Scale        float64
	IsMobile     bool
	HasTouch     bool
}

var (
	ViewportDesktop = ViewportPreset{
		Name:     "Desktop 1080p",
		Width:    1920,
		Height:   1080,
		Scale:    1.0,
		IsMobile: false,
		HasTouch: false,
	}
	ViewportPixel7 = ViewportPreset{
		Name:     "Pixel 7",
		Width:    412,
		Height:   915,
		Scale:    2.625,
		IsMobile: true,
		HasTouch: true,
	}
	ViewportIPhone15 = ViewportPreset{
		Name:     "iPhone 15",
		Width:    393,
		Height:   852,
		Scale:    3.0,
		IsMobile: true,
		HasTouch: true,
	}
)

// FormAction describes an automated interaction on the web page.
type FormAction struct {
	Selector string `json:"selector"`
	Value    string `json:"value"`
	Submit   bool   `json:"submit"`
}

// WebCaptureResult stores before and after screenshot captures.
type WebCaptureResult struct {
	TargetURL       string `json:"target_url"`
	InitialStateB64 string `json:"initial_state_b64"`
	FinalStateB64   string `json:"final_state_b64,omitempty"`
	DeviceName      string `json:"device_name"`
}

// ValidateLoopbackURL ensures the target URL only points to local loopback hosts (SSRF defense).
func ValidateLoopbackURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}

	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("missing hostname in target URL")
	}

	allowed := host == "localhost" ||
		host == "127.0.0.1" ||
		host == "0.0.0.0" ||
		host == "::1" ||
		strings.HasSuffix(host, ".local")

	if !allowed {
		return fmt.Errorf("security policy violation: URL host %q is not a local loopback address", host)
	}

	return nil
}

// CaptureWebState navigates to a local web application and captures visual snapshots.
func CaptureWebState(
	parentCtx context.Context,
	targetURL string,
	preset ViewportPreset,
	actions []FormAction,
	timeout time.Duration,
) (*WebCaptureResult, error) {
	if err := ValidateLoopbackURL(targetURL); err != nil {
		return nil, err
	}

	if timeout <= 0 {
		timeout = 20 * time.Second
	}

	ctx, cancel := context.WithTimeout(parentCtx, timeout)
	defer cancel()

	// Chrome options: Headless, disable GPU, loopback only
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.DisableGPU,
		chromedp.NoSandbox,
		chromedp.Flag("headless", "new"),
		chromedp.Flag("hide-scrollbars", true),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx, opts...)
	defer allocCancel()

	taskCtx, taskCancel := chromedp.NewContext(allocCtx)
	defer taskCancel()

	result := &WebCaptureResult{
		TargetURL:  targetURL,
		DeviceName: preset.Name,
	}

	var initialBuf []byte
	var finalBuf []byte

	tasks := chromedp.Tasks{
		emulation.SetDeviceMetricsOverride(preset.Width, preset.Height, preset.Scale, preset.IsMobile),
		emulation.SetTouchEmulationEnabled(preset.HasTouch),
		chromedp.Navigate(targetURL),
		chromedp.Sleep(1500 * time.Millisecond),
		chromedp.CaptureScreenshot(&initialBuf),
	}

	if err := chromedp.Run(taskCtx, tasks); err != nil {
		return nil, fmt.Errorf("failed to capture initial web state: %w", err)
	}

	result.InitialStateB64 = base64.StdEncoding.EncodeToString(initialBuf)

	// If form actions are requested, execute them and capture final state
	if len(actions) > 0 {
		var actionTasks chromedp.Tasks
		for _, act := range actions {
			if act.Selector != "" && act.Value != "" {
				actionTasks = append(actionTasks, chromedp.SendKeys(act.Selector, act.Value, chromedp.ByQuery))
			}
			if act.Submit {
				actionTasks = append(actionTasks, chromedp.Click(act.Selector, chromedp.ByQuery))
			}
		}
		actionTasks = append(actionTasks,
			chromedp.Sleep(1000*time.Millisecond),
			chromedp.CaptureScreenshot(&finalBuf),
		)

		if err := chromedp.Run(taskCtx, actionTasks); err == nil && len(finalBuf) > 0 {
			result.FinalStateB64 = base64.StdEncoding.EncodeToString(finalBuf)
		}
	}

	return result, nil
}
