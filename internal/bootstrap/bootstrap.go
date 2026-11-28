// Package bootstrap initializes the atvloadly web service.
package bootstrap

import (
	"path/filepath"

	"github.com/bitxeno/atvloadly/internal/app"
	"github.com/bitxeno/atvloadly/internal/log"
	"github.com/bitxeno/atvloadly/internal/manager"
	"github.com/bitxeno/atvloadly/internal/secret"
	"github.com/bitxeno/atvloadly/internal/service"
	"github.com/bitxeno/atvloadly/internal/signing"
	"github.com/bitxeno/atvloadly/internal/task"
	"github.com/bitxeno/atvloadly/web"
)

// Options configures a service run. Zero fields fall back to the same
// defaults the server command uses.
type Options struct {
	// ConfigFile is the yaml file to load; empty means the default location.
	ConfigFile string
	// Debug turns on debug logging and sql logging.
	Debug bool
	// Trace turns on trace logging and sql logging; implies Debug.
	Trace bool
	// Port overrides conf.Server.Port; zero keeps the configured port.
	// A negative value binds a random free port on loopback.
	Port int
	// Zeroconf overrides conf.Zeroconf (mDNS device discovery) when set; nil
	// keeps the value from the config file or ZEROCONF_ENABLED.
	Zeroconf *bool
}

// Run initializes the service and serves the web app until the server stops.
func Run(opts Options) error {
	conf, err := app.InitConfig(opts.ConfigFile, opts.Debug)
	if err != nil {
		return err
	}
	// The command-line flag has the highest precedence over the config file
	// and ZEROCONF_ENABLED, both of which InitConfig already applied.
	if opts.Zeroconf != nil {
		conf.Zeroconf = *opts.Zeroconf
	}
	settings, err := app.InitSettings(conf, opts.Debug)
	if err != nil {
		return err
	}

	if opts.Trace {
		conf.Log.Level = "trace"
		conf.Db.Debug = true
	} else if opts.Debug {
		conf.Log.Level = "debug"
		conf.Db.Debug = true
	}
	if err := app.InitLogger(conf); err != nil {
		return err
	}

	app.InitLanguage(settings.App.Language)

	if err := app.InitDb(conf); err != nil {
		return err
	}
	initSigning(conf)
	initSecrets(conf)
	// Staged uploads and downloads abandoned by the install page; the task
	// scheduler repeats this every hour.
	if _, err := service.RemoveStaleTempFiles(); err != nil {
		log.Err(err).Msg("Failed to remove stale staged files")
	}

	// start jobs
	_ = task.ScheduleRefreshApps()
	manager.StartDeviceManager()
	defer manager.StopDeviceManager()
	// The scheduler repeats the release check with the update check interval.
	if app.Settings.Update.CheckInterval > 0 {
		go task.CheckRelease()
	}

	addr, port := conf.Server.ListenAddr, conf.Server.Port
	if opts.Port > 0 {
		port = opts.Port
	}
	if opts.Port < 0 {
		addr, port = "127.0.0.1", 0
	}
	return web.Run(addr, port)
}

// initSigning configures the external certificate signing mode and removes
// the signing workspaces left behind by a previous crash. Failures are logged
// and do not prevent the server from starting.
func initSigning(conf *app.Configuration) {
	signing.Configure(conf.Signing.KeyFile, filepath.Join(conf.Server.DataDir, "signing-work"))
	removed, err := signing.RecoverWorkspaces()
	if err != nil {
		log.Err(err).Msg("Failed to recover signing workspaces")
		return
	}
	if removed > 0 {
		log.Infof("Removed %d stale signing workspace(s)", removed)
	}
}

// initSecrets configures the dedicated secret store. A stored GitHub token
// that cannot be opened only disables authenticated GitHub calls.
func initSecrets(conf *app.Configuration) {
	secret.Configure(conf.Secret.KeyFile)
	if err := app.CheckGitHubToken(); err != nil {
		log.Warnf("Stored GitHub token cannot be unlocked: %v", err)
	}
}
