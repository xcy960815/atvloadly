package manager

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bitxeno/atvloadly/internal/log"
	"github.com/bitxeno/atvloadly/internal/model"
)

var postInstallRestarts = installRestarts{
	devices: make(map[string]*deviceInstalls),
	restart: func(udid string) error { return RestartAppleTV(context.Background(), udid) },
}

type deviceInstalls struct {
	active     int
	requested  bool
	restarting chan struct{}
}

type installRestarts struct {
	mu      sync.Mutex
	devices map[string]*deviceInstalls
	restart func(string) error
}

// BeginDeviceInstall reserves the device immediately, including queued work.
// If ready is non-nil, wait for it before starting I/O on the device.
// Call finish once, including when the reservation is cancelled.
func BeginDeviceInstall(udid string) (ready <-chan struct{}, finish func(bool)) {
	return postInstallRestarts.begin(udid)
}

func (r *installRestarts) begin(udid string) (<-chan struct{}, func(bool)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state := r.devices[udid]
	if state == nil {
		state = &deviceInstalls{}
		r.devices[udid] = state
	}
	state.active++
	return state.restarting, func(request bool) { r.finish(udid, state, request) }
}

func (r *installRestarts) finish(udid string, state *deviceInstalls, request bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state.active--
	state.requested = state.requested || request
	if state.active > 0 || state.restarting != nil {
		return
	}
	if !state.requested {
		delete(r.devices, udid)
		return
	}
	state.requested = false
	state.restarting = make(chan struct{})
	go func() {
		if err := r.restart(udid); err != nil {
			log.Err(err).Msgf("Post-install Apple TV restart failed for %s", udid)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		close(state.restarting)
		state.restarting = nil
		if state.active == 0 {
			delete(r.devices, udid)
		}
	}()
}

// RestartAppleTV restarts udid and returns once it is reachable again.
func RestartAppleTV(ctx context.Context, udid string) error {
	dev, ok := GetDeviceByUDID(udid)
	if !ok {
		return fmt.Errorf("device is no longer connected")
	}
	if dev.DeviceClass != string(model.DeviceClassAppleTV) {
		return nil
	}

	restartCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	if _, err := runAppleTVAction(restartCtx, dev, "restart", ""); err != nil {
		return err
	}
	log.Infof("Requested Apple TV restart for %s", udid)
	recoveryCtx, stop := context.WithTimeout(ctx, 3*time.Minute)
	defer stop()
	// The request was acknowledged before tvOS shut down. An AFC response
	// from the old session does not establish that a new install can start.
	err := waitForRestart(recoveryCtx, 2*time.Second, func() bool {
		return checkAfcServiceStatus(recoveryCtx, udid) == nil
	})
	if err != nil {
		return fmt.Errorf("restart acknowledged, device reconnect unconfirmed: %w", err)
	}
	log.Infof("Apple TV %s is reachable after restarting", udid)
	return nil
}

func waitForRestart(ctx context.Context, interval time.Duration, reachable func() bool) error {
	offline := false
	for ctx.Err() == nil {
		if !reachable() {
			offline = true
		} else if offline {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
	return ctx.Err()
}
