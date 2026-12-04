package service

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/bitxeno/atvloadly/internal/manager"
	"github.com/bitxeno/atvloadly/internal/model"
)

// ValidateInstallDeviceType accepts an empty value or a supported device class.
func ValidateInstallDeviceType(deviceType string) error {
	if deviceType == "" {
		return nil
	}

	switch model.DeviceClass(deviceType) {
	case model.DeviceClassAppleTV, model.DeviceClassiPhone, model.DeviceClassiPad:
		return nil
	default:
		return fmt.Errorf("invalid device_type: %s; valid values are: %s, %s, %s", deviceType, model.DeviceClassAppleTV, model.DeviceClassiPhone, model.DeviceClassiPad)
	}
}

// SelectInstallDevice picks the install target: the device with deviceID, or
// the only device matching deviceType when deviceID is empty. Several matching
// devices without a deviceID is refused rather than guessed.
func SelectInstallDevice(devices []model.Device, deviceID, deviceType string) (model.Device, error) {
	if deviceType != "" {
		filtered := make([]model.Device, 0, len(devices))
		for _, device := range devices {
			if device.DeviceClass == deviceType {
				filtered = append(filtered, device)
			}
		}
		devices = filtered
	}

	if len(devices) == 0 {
		if deviceType != "" {
			return model.Device{}, fmt.Errorf("no available devices found for device_type: %s", deviceType)
		}
		return model.Device{}, fmt.Errorf("no available devices found")
	}
	if deviceID != "" {
		for _, device := range devices {
			if device.ID == deviceID {
				return device, nil
			}
		}
		return model.Device{}, fmt.Errorf("device_id not found: %s", deviceID)
	}
	if len(devices) == 1 {
		return devices[0], nil
	}

	choices := make([]string, 0, len(devices))
	for _, device := range devices {
		choices = append(choices, fmt.Sprintf("%s (%s, %s)", device.ID, device.Name, device.DeviceClass))
	}
	sort.Strings(choices)
	return model.Device{}, fmt.Errorf("several devices are available, device_id is required: %s", strings.Join(choices, ", "))
}

// Plume strips these characters before appending the Apple developer team ID.
var invalidAppleIDBundleChars = regexp.MustCompile(`[^a-zA-Z0-9.-]`)

// PrepareAppleTVForInstall closes the copy of v installed on its Apple TV,
// with its extensions, so the installation can replace it.
func PrepareAppleTVForInstall(ctx context.Context, v model.InstalledApp) (string, error) {
	bundleID, err := installBundleIdentifier(v)
	if err != nil {
		return "", err
	}
	return manager.PrepareAppleTVForInstall(ctx, v.UDID, bundleID)
}

// installBundleIdentifier returns the main bundle identifier an installation
// of v puts on the device, as the engine and the external signing plan derive
// it. In Apple ID mode the bundle identifier of the IPA would match a separate
// App Store copy.
func installBundleIdentifier(v model.InstalledApp) (string, error) {
	if v.CustomIdentifier != "" {
		return v.CustomIdentifier, nil
	}
	if v.IsExternalSigning() {
		return v.BundleIdentifier, nil
	}
	accounts, err := manager.GetAppleAccounts()
	if err != nil {
		return "", fmt.Errorf("read signing account: %w", err)
	}
	teamID := accounts.Accounts[v.Account].TeamID
	base := invalidAppleIDBundleChars.ReplaceAllString(v.BundleIdentifier, "")
	if base == "" || teamID == "" {
		return "", fmt.Errorf("missing bundle identifier or signing team for the installed app")
	}
	return base + "." + teamID, nil
}
