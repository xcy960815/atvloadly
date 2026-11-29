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

// QuitAppleTVApp closes the running user app with the exact signed bundle ID.
// It returns a log message when the app exited, was already stopped, or was absent.
func QuitAppleTVApp(ctx context.Context, dev *model.Device, bundleID string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return runAppleTVAction(ctx, dev, "quit", bundleID)
}

func runAppleTVAction(ctx context.Context, dev *model.Device, action, bundleID string) (string, error) {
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
