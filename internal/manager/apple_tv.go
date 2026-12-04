package manager

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/bitxeno/atvloadly/internal/app"
	"github.com/bitxeno/atvloadly/internal/model"
)

//go:embed apple_tv.py
var appleTVScript string

// PrepareAppleTVForInstall closes the installed app with the exact bundleID
// and its extensions so tvOS can replace them. It returns the outcome
// reported by the Apple TV.
func PrepareAppleTVForInstall(ctx context.Context, udid, bundleID string) (string, error) {
	dev, ok := GetDeviceByUDID(udid)
	if !ok {
		return "", fmt.Errorf("device is no longer connected")
	}
	if dev.Connection == model.DeviceConnectionRemote {
		if err := PrepareManualDevice(ctx, dev); err != nil {
			return "", err
		}
		// Process control needs the developer disk image, which tvOS unmounts
		// on every restart. plumesign skips an image that is already mounted.
		if _, err := NewScreenshotManager().EnsureMounted(ctx, dev); err != nil {
			return "", err
		}
	}
	return runAppleTVAction(ctx, dev, "prepare", bundleID)
}

func runAppleTVAction(ctx context.Context, dev *model.Device, action, bundleID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if dev == nil || dev.DeviceClass != string(model.DeviceClassAppleTV) || dev.UDID == "" {
		return "", errors.New("a paired Apple TV with a device identifier is required")
	}
	args := []string{"-I", "-c", appleTVScript, action, string(dev.Connection), dev.UDID, bundleID}
	if dev.Connection == model.DeviceConnectionRemote {
		if err := PrepareManualDevice(ctx, dev); err != nil {
			return "", err
		}
		args = append(args, dev.IP, strconv.Itoa(int(dev.Port)), filepath.Join(app.RemotePairingDir(), dev.UDID+".plist"))
	}
	python := "python3"
	if runtime.GOOS == "windows" {
		python = "python"
	}
	output, err := exec.CommandContext(ctx, python, args...).Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}
