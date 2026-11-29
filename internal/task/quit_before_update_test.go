package task

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bitxeno/atvloadly/internal/app"
	"github.com/bitxeno/atvloadly/internal/model"
)

func TestQuitBeforeUpdateScope(t *testing.T) {
	installed := model.InstalledApp{UDID: "tv", DeviceClass: "AppleTV", Source: model.AppSource{QuitBeforeUpdate: true}}
	installed.ID = 25
	queued := installed
	queued.IpaPath = "https://example.com/release.ipa"
	if !shouldQuitForSourceUpdate(queued, installed) {
		t.Fatal("opted-in source update should quit the installed app")
	}
	tests := []struct {
		name   string
		change func(queued, installed *model.InstalledApp)
	}{
		{"first install", func(q, _ *model.InstalledApp) { q.ID = 0 }},
		{"refresh or reinstall", func(q, _ *model.InstalledApp) { q.IpaPath = "/data/ipa/25/app.ipa" }},
		{"preference disabled", func(_, i *model.InstalledApp) { i.Source.QuitBeforeUpdate = false }},
		{"different target", func(_, i *model.InstalledApp) { i.UDID = "other-tv" }},
		{"other platform", func(_, i *model.InstalledApp) { i.DeviceClass = "iPhone" }},
	}
	for _, tc := range tests {
		q, i := queued, installed
		tc.change(&q, &i)
		if shouldQuitForSourceUpdate(q, i) {
			t.Errorf("%s should not quit an app", tc.name)
		}
	}
}

func TestUpdateProcessBundleID(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("APPDATA", root)
	if err := os.MkdirAll(app.SideloadDataDir(), 0700); err != nil {
		t.Fatal(err)
	}
	accounts := []byte(`{"accounts":{"user":{"email":"user","team_id":"TEAM"}}}`)
	if err := os.WriteFile(filepath.Join(app.SideloadDataDir(), "accounts.json"), accounts, 0600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		app  model.InstalledApp
		want string
	}{
		{"Apple ID", model.InstalledApp{Account: "user", BundleIdentifier: "com.example.my_app"}, "com.example.myapp.TEAM"},
		{"explicit identifier", model.InstalledApp{CustomIdentifier: "com.example.TV.TEAM.TEAM"}, "com.example.TV.TEAM.TEAM"},
		{"external identity", model.InstalledApp{SigningMode: model.SigningModeExternalCertificate, SignedBundleIdentifier: "com.example.signed"}, "com.example.signed"},
		{"missing team", model.InstalledApp{BundleIdentifier: "com.example.store"}, ""},
		{"unknown external ID", model.InstalledApp{SigningMode: model.SigningModeExternalCertificate, BundleIdentifier: "com.example.store"}, ""},
	}
	for _, tc := range tests {
		got, err := updateProcessBundleID(tc.app)
		if got != tc.want || (err != nil) != (tc.want == "") {
			t.Errorf("%s: got %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
}
