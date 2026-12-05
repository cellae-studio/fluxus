package updates

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"fluxus/internal/buildinfo"
	"github.com/wailsapp/wails/v3/pkg/updater"
)

type updateEngine interface {
	State() updater.State
	Check(context.Context) (*updater.Release, error)
	DownloadAndInstall(context.Context) error
	Restart(context.Context) error
}
type UpdateStatus struct {
	CurrentVersion   string `json:"currentVersion"`
	State            string `json:"state"`
	AvailableVersion string `json:"availableVersion"`
	Notes            string `json:"notes"`
	Size             int64  `json:"size"`
	PublishedAt      string `json:"publishedAt"`
	CheckedAt        string `json:"checkedAt"`
	Error            string `json:"error"`
	CanInstall       bool   `json:"canInstall"`
	InstallHint      string `json:"installHint"`
	ReleasesURL      string `json:"releasesUrl"`
}
type UpdateService struct {
	engine               updateEngine
	op                   sync.Mutex
	mu                   sync.RWMutex
	release              *updater.Release
	checkedAt, lastError string
	canInstall           bool
	hint                 string
	root                 context.Context
	shutdown             context.CancelFunc
	cancel               context.CancelFunc
	closed, restarting   bool
}

func New(engine *updater.Updater) (*UpdateService, error) {
	provider, err := newProvider(nil)
	if err != nil {
		return nil, err
	}
	if err = engine.Init(updater.Config{CurrentVersion: buildinfo.Version, Providers: []updater.Provider{provider}, Window: updater.WindowNone}); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	canInstall, hint := installSupport()
	return &UpdateService{engine: engine, root: ctx, shutdown: cancel, canInstall: canInstall, hint: hint}, nil
}
func installSupport() (bool, string) {
	if !productionBuild {
		return false, "Development builds can check releases. Install a packaged release to update in place."
	}
	if runtime.GOOS == "darwin" {
		executable, err := os.Executable()
		if err != nil || !strings.Contains(filepath.Clean(executable), ".app"+string(filepath.Separator)+"Contents"+string(filepath.Separator)+"MacOS"+string(filepath.Separator)) {
			return false, "Run the installed Fluxus.app bundle to update in place."
		}
	}
	if runtime.GOOS == "linux" && os.Getenv("APPIMAGE") != "" {
		return false, "This release channel distributes standalone Linux executables. Download the matching release manually."
	}
	return true, ""
}
func (s *UpdateService) Status() UpdateStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := UpdateStatus{CurrentVersion: buildinfo.Version, State: string(s.engine.State()), CheckedAt: s.checkedAt, Error: s.lastError, CanInstall: s.canInstall, InstallHint: s.hint, ReleasesURL: releasesURL}
	if s.release != nil {
		result.AvailableVersion = s.release.Version
		result.Notes = s.release.Notes
		result.Size = s.release.Artifact.Size
		result.PublishedAt = s.release.PublishedAt.Format(time.RFC3339)
	}
	return result
}
func (s *UpdateService) begin(duration time.Duration) (context.Context, func(), error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || s.restarting {
		return nil, nil, errors.New("updater is shutting down")
	}
	ctx, cancel := context.WithTimeout(s.root, duration)
	s.cancel = cancel
	s.lastError = ""
	return ctx, func() { cancel(); s.mu.Lock(); s.cancel = nil; s.mu.Unlock() }, nil
}
func (s *UpdateService) fail(err error) error {
	if err != nil {
		s.mu.Lock()
		if errors.Is(err, context.Canceled) {
			s.lastError = "Update cancelled."
		} else {
			s.lastError = err.Error()
		}
		s.mu.Unlock()
	}
	return err
}
func (s *UpdateService) CheckForUpdates() (UpdateStatus, error) {
	if !s.op.TryLock() {
		return s.Status(), errors.New("an update operation is already in progress")
	}
	defer s.op.Unlock()
	if s.engine.State() == updater.StateReady {
		return s.Status(), nil
	}
	ctx, done, err := s.begin(25 * time.Second)
	if err != nil {
		return s.Status(), err
	}
	defer done()
	s.mu.Lock()
	s.release = nil
	s.mu.Unlock()
	release, err := s.engine.Check(ctx)
	if err != nil {
		s.fail(err)
		return s.Status(), err
	}
	s.mu.Lock()
	s.release = release
	s.checkedAt = time.Now().UTC().Format(time.RFC3339)
	s.mu.Unlock()
	return s.Status(), nil
}
func (s *UpdateService) DownloadUpdate() error {
	if !s.op.TryLock() {
		return errors.New("an update operation is already in progress")
	}
	defer s.op.Unlock()
	s.mu.RLock()
	ready := s.release != nil
	allowed, hint := s.canInstall, s.hint
	s.mu.RUnlock()
	if !allowed {
		return errors.New(hint)
	}
	if !ready {
		return errors.New("check for an update first")
	}
	if s.engine.State() == updater.StateReady {
		return nil
	}
	ctx, done, err := s.begin(15 * time.Minute)
	if err != nil {
		return err
	}
	defer done()
	return s.fail(s.engine.DownloadAndInstall(ctx))
}
func (s *UpdateService) CancelUpdate() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.cancel != nil {
		s.cancel()
	}
}
func (s *UpdateService) RestartToUpdate() error {
	if !s.op.TryLock() {
		return errors.New("an update operation is already in progress")
	}
	defer s.op.Unlock()
	s.mu.Lock()
	if s.closed || s.restarting || !s.canInstall || s.engine.State() != updater.StateReady {
		s.mu.Unlock()
		return errors.New("no staged update is ready to restart")
	}
	s.restarting = true
	s.mu.Unlock()
	if err := s.engine.Restart(context.Background()); err != nil {
		s.mu.Lock()
		s.restarting = false
		s.mu.Unlock()
		return s.fail(err)
	}
	return nil
}
func (s *UpdateService) ServiceShutdown() error {
	s.mu.Lock()
	s.closed = true
	restarting := s.restarting
	s.shutdown()
	s.mu.Unlock()
	if !restarting {
		s.op.Lock()
		s.op.Unlock()
	}
	return nil
}
