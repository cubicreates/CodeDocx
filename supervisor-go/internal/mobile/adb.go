package mobile

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// DeviceInfo represents an Android device or emulator detected by adb.
type DeviceInfo struct {
	Serial string `json:"serial"`
	State  string `json:"state"`
	Model  string `json:"model,omitempty"`
}

// ListDevices invokes `adb devices -l` to discover connected hardware or emulators.
func ListDevices(ctx context.Context) ([]DeviceInfo, error) {
	cmd := exec.CommandContext(ctx, "adb", "devices", "-l")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("adb execution failed: %w, stderr: %s", err, stderr.String())
	}

	var devices []DeviceInfo
	lines := strings.Split(stdout.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) >= 2 {
			dev := DeviceInfo{
				Serial: parts[0],
				State:  parts[1],
			}
			for _, p := range parts[2:] {
				if strings.HasPrefix(p, "model:") {
					dev.Model = strings.TrimPrefix(p, "model:")
				}
			}
			devices = append(devices, dev)
		}
	}

	return devices, nil
}

// CaptureScreen grabs the device framebuffer via `adb exec-out screencap -p`.
func CaptureScreen(parentCtx context.Context, serial string) (string, error) {
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	defer cancel()

	args := []string{}
	if serial != "" {
		args = append(args, "-s", serial)
	}
	args = append(args, "exec-out", "screencap", "-p")

	cmd := exec.CommandContext(ctx, "adb", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("failed to capture device screen: %w, stderr: %s", err, stderr.String())
	}

	pngData := stdout.Bytes()
	if len(pngData) < 8 || !bytes.Equal(pngData[1:4], []byte("PNG")) {
		return "", fmt.Errorf("adb output did not contain valid PNG signature")
	}

	return base64.StdEncoding.EncodeToString(pngData), nil
}

// CaptureFirstAvailableDevice attempts to capture the screen from any online device or emulator.
func CaptureFirstAvailableDevice(ctx context.Context) (string, string, error) {
	devices, err := ListDevices(ctx)
	if err != nil {
		return "", "", err
	}

	var activeSerial string
	var activeModel string
	for _, dev := range devices {
		if dev.State == "device" {
			activeSerial = dev.Serial
			activeModel = dev.Model
			break
		}
	}

	if activeSerial == "" {
		return "", "", fmt.Errorf("no authorized Android devices or active emulators found")
	}

	b64, err := CaptureScreen(ctx, activeSerial)
	if err != nil {
		return "", "", err
	}

	return b64, activeModel, nil
}
