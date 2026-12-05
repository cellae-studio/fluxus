package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "github.com/mattn/go-sqlite3"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// DatabaseService owns the application's SQLite connection pool.
// Add domain-specific queries here rather than exposing arbitrary SQL to the UI.
type DatabaseService struct {
	reminderCancel    context.CancelFunc
	reminderDone      chan struct{}
	browserMu         sync.Mutex
	browserServer     *http.Server
	syncMu            sync.Mutex
	syncCancelMu      sync.Mutex
	syncCancel        context.CancelFunc
	offlineMu         sync.Mutex
	offlineCancelMu   sync.Mutex
	offlineCancel     context.CancelFunc
	path              string
	db                *sql.DB
	fts               bool
	notifier          *notifications.NotificationService
	notificationMu    sync.Mutex
	notificationReady bool
	notificationErr   error
}

type DatabaseInfo struct {
	Path    string `json:"path"`
	Version string `json:"version"`
}

func (s *DatabaseService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	path := s.path
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("locate application data directory: %w", err)
		}
		path = filepath.Join(dir, "fluxus", "fluxus.db")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create database directory: %w", err)
	}

	// URI encoding keeps spaces, question marks and hashes in file names safe.
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath // Windows drive paths: file:///C:/...
	}
	uri := url.URL{Scheme: "file", Path: uriPath}
	query := url.Values{
		"_busy_timeout": {"5000"},
		"_foreign_keys": {"on"},
		"_journal_mode": {"WAL"},
	}
	uri.RawQuery = query.Encode()
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return fmt.Errorf("open SQLite database: %w", err)
	}
	// Serialize application queries to avoid competing SQLite writers.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return fmt.Errorf("connect to SQLite database: %w", err)
	}
	if err := s.initFeeds(ctx, db); err != nil {
		_ = db.Close()
		return fmt.Errorf("initialize feeds: %w", err)
	}
	s.path, s.db = path, db
	s.notificationReady = false
	if s.notifier != nil {
		s.notificationErr = s.notifier.ServiceStartup(ctx, options)
		s.notificationReady = s.notificationErr == nil
	}
	s.startReminderLoop()
	return nil
}

func (s *DatabaseService) ServiceShutdown() error {
	bridgeErr := s.DisableBrowserConnection()
	s.CancelSync()
	s.CancelOfflineDownload()
	if s.reminderCancel != nil {
		s.reminderCancel()
		<-s.reminderDone
		s.reminderCancel = nil
		s.reminderDone = nil
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	var notificationErr error
	if s.notificationReady {
		notificationErr = s.notifier.ServiceShutdown()
		s.notificationReady = false
	}
	if s.db == nil {
		return nil
	}
	return errors.Join(s.db.Close(), notificationErr, bridgeErr)
}

// Info confirms that SQLite is connected and reports its version and file path.
func (s *DatabaseService) Info() (DatabaseInfo, error) {
	if s.db == nil {
		return DatabaseInfo{}, errors.New("database is not initialized")
	}
	info := DatabaseInfo{Path: s.path}
	if err := s.db.QueryRow("SELECT sqlite_version()").Scan(&info.Version); err != nil {
		return DatabaseInfo{}, fmt.Errorf("read SQLite version: %w", err)
	}
	return info, nil
}
