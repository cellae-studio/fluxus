package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func agedAsset(t *testing.T, s *DatabaseService, address string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(address))
	key := hex.EncodeToString(sum[:])
	directory := filepath.Join(filepath.Dir(s.path), "offline")
	if err := os.MkdirAll(directory, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(directory, key+".bin")
	if err := os.WriteFile(target, []byte("image"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO offline_assets(url,key,mime,size,created_at) VALUES(?,?,'image/png',5,?)", address, key, time.Now().UTC().AddDate(0, 0, -100).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	return target
}
func TestCleanupPreservesSavedProtectedSharedAndRecentlyUsedMedia(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(10,'https://example.com/rss','Feed');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key,image_url,media_url,saved,content_markup) VALUES(11,10,'a','Unsaved','https://example.com/a','','','https://example.com/a','https://example.com/shared.png','',0,''),(12,10,'b','Saved','https://example.com/b','<img src="/inline.png?x=1&amp;y=2">','','https://example.com/b','https://example.com/shared.png','',1,''),(13,10,'c','Protected','https://example.com/c','','','https://example.com/c','','https://example.com/podcast.mp3',0,''),(14,10,'d','Disposable','https://example.com/d','','','https://example.com/d','https://example.com/discard.png','',0,''),(15,10,'e','Recent','https://example.com/e','','','https://example.com/e','https://example.com/recent.png','',0,'')`)
	if err != nil {
		t.Fatal(err)
	}
	shared := agedAsset(t, s, "https://example.com/shared.png")
	inline := agedAsset(t, s, "https://example.com/inline.png?x=1&y=2")
	pinned := agedAsset(t, s, "https://example.com/podcast.mp3")
	discard := agedAsset(t, s, "https://example.com/discard.png")
	recent := agedAsset(t, s, "https://example.com/recent.png")
	if err = s.SetOfflineArticleProtected(13, true); err != nil {
		t.Fatal(err)
	}
	if got, err := s.OfflineArticleProtected(13); err != nil || !got {
		t.Fatal(got, err)
	}
	if _, err = s.CachedAssetURLs([]string{"https://example.com/recent.png"}); err != nil {
		t.Fatal(err)
	}
	pdfDirectory := filepath.Join(filepath.Dir(s.path), "pdf")
	if err = os.MkdirAll(pdfDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	pdf := filepath.Join(pdfDirectory, "untouched.pdf")
	if err = os.WriteFile(pdf, []byte("%PDF-1.7"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(12, "Saved passage", "Keep this"); err != nil {
		t.Fatal(err)
	}
	preview, err := s.PreviewOfflineCleanup(30)
	if err != nil || preview.Files != 1 || preview.ProtectedFiles != 3 || preview.Bytes != 5 {
		t.Fatal(preview, err)
	}
	result, err := s.CleanupOfflineStorage(30)
	if err != nil || result.Removed != 1 || result.Bytes != 5 {
		t.Fatal(result, err)
	}
	if _, err = os.Stat(discard); !os.IsNotExist(err) {
		t.Fatal("old disposable file remains", err)
	}
	for _, path := range []string{shared, inline, pinned, recent, pdf} {
		if _, err = os.Stat(path); err != nil {
			t.Fatal("protected/recent/PDF removed", path, err)
		}
	}
	notes, err := s.ListArticleNotes(12)
	if err != nil || len(notes) != 1 {
		t.Fatal(notes, err)
	}
	if err = s.SetOfflineArticleProtected(13, false); err != nil {
		t.Fatal(err)
	}
	result, err = s.CleanupOfflineStorage(30)
	if err != nil || result.Removed != 1 {
		t.Fatal(result, err)
	}
}
func TestOfflineProtectionSurvivesArticleIDRemapping(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(10,'https://example.com/rss','Feed');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key,image_url) VALUES(99,10,'local','Local','','','','feed:10:local','https://example.com/kept.png')`)
	if err != nil {
		t.Fatal(err)
	}
	agedAsset(t, s, "https://example.com/kept.png")
	if err = s.SetOfflineArticleProtected(99, true); err != nil {
		t.Fatal(err)
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	b, err = restorePortable(portableBackup(b))
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreBackupRecords(s.db, b); err != nil {
		t.Fatal(err)
	}
	if b.Articles[0].ID == 99 {
		t.Fatal("fixture IDs did not change")
	}
	preview, err := s.PreviewOfflineCleanup(30)
	if err != nil || preview.Files != 0 || preview.ProtectedFiles != 1 {
		t.Fatal(preview, err)
	}
}
func TestAutomaticCleanupPolicyAndCooldown(t *testing.T) {
	s := syncTestService(t)
	agedAsset(t, s, "https://example.com/old.png")
	result, err := s.RunAutomaticOfflineCleanup()
	if err != nil || result.Removed != 0 {
		t.Fatal(result, err)
	}
	if err = s.SetOfflineCleanupPolicy(true, 7); err != nil {
		t.Fatal(err)
	}
	result, err = s.RunAutomaticOfflineCleanup()
	if err != nil || result.Removed != 1 {
		t.Fatal(result, err)
	}
	agedAsset(t, s, "https://example.com/another.png")
	result, err = s.RunAutomaticOfflineCleanup()
	if err != nil || result.Removed != 0 {
		t.Fatal("cooldown ignored", result, err)
	}
	if err = s.SetOfflineCleanupPolicy(true, 0); err == nil {
		t.Fatal("invalid age accepted")
	}
}
func TestOfflineAccessMigration(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE offline_assets(url TEXT PRIMARY KEY,key TEXT NOT NULL UNIQUE,mime TEXT NOT NULL,size INTEGER NOT NULL,created_at TEXT NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err = migrateOffline(context.Background(), db); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = db.Exec("INSERT INTO offline_assets(url,key,mime,size,created_at,last_accessed) VALUES('u','k','image/png',1,'old','new')"); err != nil {
		t.Fatal(err)
	}
}

func TestRequestingAnExistingDownloadRefreshesItsAge(t *testing.T) {
	s := syncTestService(t)
	address := "https://example.com/old-download.png"
	agedAsset(t, s, address)
	cached, err := s.cacheOfflineAsset(context.Background(), address)
	if err != nil || !cached {
		t.Fatal(cached, err)
	}
	preview, err := s.PreviewOfflineCleanup(30)
	if err != nil || preview.Files != 0 {
		t.Fatal("requested download remained eligible", preview, err)
	}
}
