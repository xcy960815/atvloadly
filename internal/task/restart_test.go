package task

import (
	"testing"

	"github.com/bitxeno/atvloadly/internal/model"
)

func TestShouldRestartAppleTV(t *testing.T) {
	tv := model.InstalledApp{UDID: "tv", DeviceClass: "AppleTV", RestartAfterInstall: true}
	if !shouldRestartAppleTV(tv, false) {
		t.Fatal("a first install should restart the Apple TV")
	}
	tv.ID = 25
	tv.IpaPath = "https://example.com/release.ipa"
	if !shouldRestartAppleTV(tv, false) {
		t.Fatal("a source update should restart the Apple TV")
	}
	tv.IpaPath = "/data/ipa/25/app.ipa"
	if !shouldRestartAppleTV(tv, false) {
		t.Fatal("a reinstall should restart the Apple TV")
	}

	tests := []struct {
		name   string
		change func(v *model.InstalledApp, refresh *bool)
	}{
		{"refresh", func(_ *model.InstalledApp, refresh *bool) { *refresh = true }},
		{"preference disabled", func(v *model.InstalledApp, _ *bool) { v.RestartAfterInstall = false }},
		{"other platform", func(v *model.InstalledApp, _ *bool) { v.DeviceClass = "iPhone" }},
	}
	for _, tc := range tests {
		v, refresh := tv, false
		tc.change(&v, &refresh)
		if shouldRestartAppleTV(v, refresh) {
			t.Errorf("%s should not restart the Apple TV", tc.name)
		}
	}
}
