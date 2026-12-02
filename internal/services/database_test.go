package services

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestDatabasePersistsAcrossServiceRestarts(t *testing.T) {
	directory := "data ?# %"
	if runtime.GOOS == "windows" {
		// Windows rejects '?' in file names; still exercise URI escaping of '#' and '%'.
		directory = "data # %"
	}
	path := filepath.Join(t.TempDir(), directory, "fluxus.db")
	s := &DatabaseService{path: path}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.ServiceShutdown() })
	if _, err := s.db.Exec("CREATE TABLE example (value TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO example (value) VALUES (?)", "fluxus ' test"); err != nil {
		t.Fatal(err)
	}
	info, err := s.Info()
	if err != nil || info.Path != path || info.Version == "" {
		t.Fatalf("Info() = %+v, %v", info, err)
	}
	var mode string
	var foreignKeys int
	if err := s.db.QueryRow("PRAGMA journal_mode").Scan(&mode); err != nil || mode != "wal" {
		t.Fatalf("journal_mode = %q, %v", mode, err)
	}
	if err := s.db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil || foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d, %v", foreignKeys, err)
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Info(); err == nil {
		t.Fatal("Info succeeded after database was closed")
	}
	reopened := &DatabaseService{path: path}
	if err := reopened.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.ServiceShutdown() })
	var value string
	if err := reopened.db.QueryRow("SELECT value FROM example").Scan(&value); err != nil || value != "fluxus ' test" {
		t.Fatalf("stored value = %q, %v", value, err)
	}
}

func TestDatabaseStartupRejectsInvalidDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &DatabaseService{path: filepath.Join(file, "fluxus.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err == nil {
		t.Fatal("startup succeeded with an invalid directory")
	}
	if err := s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestDatabaseInfoBeforeStartup(t *testing.T) {
	s := &DatabaseService{}
	if _, err := s.Info(); err == nil {
		t.Fatal("Info succeeded before startup")
	}
}
