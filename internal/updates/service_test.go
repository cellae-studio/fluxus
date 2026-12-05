package updates

import (
	"context"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"sync"
	"testing"
)

type fakeEngine struct {
	mu       sync.Mutex
	state    updater.State
	check    func(context.Context) (*updater.Release, error)
	download func(context.Context) error
	restart  func(context.Context) error
}

func (f *fakeEngine) State() updater.State    { f.mu.Lock(); defer f.mu.Unlock(); return f.state }
func (f *fakeEngine) set(state updater.State) { f.mu.Lock(); f.state = state; f.mu.Unlock() }
func (f *fakeEngine) Check(ctx context.Context) (*updater.Release, error) {
	f.set(updater.StateChecking)
	return f.check(ctx)
}
func (f *fakeEngine) DownloadAndInstall(ctx context.Context) error {
	f.set(updater.StateDownloading)
	return f.download(ctx)
}
func (f *fakeEngine) Restart(ctx context.Context) error { return f.restart(ctx) }
func testService(t *testing.T, engine *fakeEngine) *UpdateService {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	service := &UpdateService{engine: engine, root: ctx, shutdown: cancel, canInstall: true}
	t.Cleanup(func() { service.ServiceShutdown() })
	return service
}
func TestUpdateLifecycleAndFailedRestartCanRetry(t *testing.T) {
	engine := &fakeEngine{}
	engine.check = func(context.Context) (*updater.Release, error) {
		engine.set(updater.StateAvailable)
		return &updater.Release{Version: "0.3.0", Notes: "New release"}, nil
	}
	engine.download = func(context.Context) error { engine.set(updater.StateReady); return nil }
	calls := 0
	engine.restart = func(context.Context) error {
		calls++
		if calls == 1 {
			return errors.New("helper failed")
		}
		return nil
	}
	service := testService(t, engine)
	if err := service.DownloadUpdate(); err == nil {
		t.Fatal("download allowed before check")
	}
	status, err := service.CheckForUpdates()
	if err != nil || status.AvailableVersion != "0.3.0" || status.CheckedAt == "" {
		t.Fatal(status, err)
	}
	if err = service.DownloadUpdate(); err != nil {
		t.Fatal(err)
	}
	if err = service.RestartToUpdate(); err == nil {
		t.Fatal("helper error swallowed")
	}
	if err = service.RestartToUpdate(); err != nil {
		t.Fatal(err)
	}
	if err = service.RestartToUpdate(); err == nil {
		t.Fatal("duplicate restart allowed")
	}
}
func TestUpdateCancellationSerializesAndRecovers(t *testing.T) {
	started := make(chan struct{})
	engine := &fakeEngine{}
	engine.check = func(ctx context.Context) (*updater.Release, error) {
		close(started)
		<-ctx.Done()
		engine.set(updater.StateError)
		return nil, ctx.Err()
	}
	service := testService(t, engine)
	done := make(chan error, 1)
	go func() { _, err := service.CheckForUpdates(); done <- err }()
	<-started
	if err := service.DownloadUpdate(); err == nil {
		t.Fatal("concurrent update allowed")
	}
	service.CancelUpdate()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if service.Status().Error != "Update cancelled." {
		t.Fatal(service.Status())
	}
	engine.check = func(context.Context) (*updater.Release, error) { engine.set(updater.StateUpToDate); return nil, nil }
	status, err := service.CheckForUpdates()
	if err != nil || status.Error != "" || status.AvailableVersion != "" {
		t.Fatal(status, err)
	}
}
func TestDevelopmentBuildCannotDownloadOrRestart(t *testing.T) {
	engine := &fakeEngine{state: updater.StateReady}
	service := testService(t, engine)
	service.canInstall = false
	service.hint = "Install a packaged release"
	service.release = &updater.Release{Version: "0.3.0"}
	if err := service.DownloadUpdate(); err == nil {
		t.Fatal("download allowed")
	}
	if err := service.RestartToUpdate(); err == nil {
		t.Fatal("restart allowed")
	}
}
