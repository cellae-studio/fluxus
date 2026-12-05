package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type OfflineStatus struct {
	UsedBytes  int64 `json:"usedBytes"`
	LimitBytes int64 `json:"limitBytes"`
	Files      int   `json:"files"`
}
type OfflineResult struct {
	Downloaded int      `json:"downloaded"`
	Cached     int      `json:"cached"`
	Warnings   []string `json:"warnings"`
}

func migrateOffline(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS offline_assets(url TEXT PRIMARY KEY,key TEXT NOT NULL UNIQUE,mime TEXT NOT NULL,size INTEGER NOT NULL,created_at TEXT NOT NULL,last_accessed TEXT NOT NULL DEFAULT '');CREATE TABLE IF NOT EXISTS local_settings(key TEXT PRIMARY KEY,value TEXT NOT NULL);`)
	if err != nil {
		return err
	}
	var exists int
	if err = db.QueryRowContext(ctx, "SELECT count(*) FROM pragma_table_info('offline_assets') WHERE name='last_accessed'").Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		_, err = db.ExecContext(ctx, "ALTER TABLE offline_assets ADD COLUMN last_accessed TEXT NOT NULL DEFAULT ''")
	}
	return err
}
func (s *DatabaseService) OfflineStatus() (OfflineStatus, error) {
	result := OfflineStatus{LimitBytes: 256 << 20}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	if err := s.db.QueryRow("SELECT COALESCE(SUM(size),0),count(*) FROM offline_assets").Scan(&result.UsedBytes, &result.Files); err != nil {
		return result, err
	}
	var limit int64
	err := s.db.QueryRow("SELECT CAST(value AS INTEGER) FROM local_settings WHERE key='offline_limit'").Scan(&limit)
	if err != nil && err != sql.ErrNoRows {
		return result, err
	}
	if limit >= 64<<20 && limit <= 4<<30 {
		result.LimitBytes = limit
	}
	return result, nil
}
func (s *DatabaseService) SetOfflineLimit(megabytes int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if megabytes < 64 || megabytes > 4096 {
		return errors.New("choose a storage limit between 64 and 4096 MB")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	status, err := s.OfflineStatus()
	if err != nil {
		return err
	}
	if status.UsedBytes > megabytes<<20 {
		return errors.New("remove downloads before lowering the storage limit")
	}
	_, err = s.db.Exec("INSERT INTO local_settings(key,value) VALUES('offline_limit',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", megabytes<<20)
	return err
}
func (s *DatabaseService) CachedAssetURLs(addresses []string) (map[string]string, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	if len(addresses) > 200 {
		return nil, errors.New("too many assets")
	}
	result := map[string]string{}
	for _, address := range addresses {
		var key string
		if err := s.db.QueryRow("SELECT key FROM offline_assets WHERE url=?", address).Scan(&key); err == sql.ErrNoRows {
			continue
		} else if err != nil {
			return nil, err
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(s.path), "offline", key+".bin")); err == nil {
			if err = s.touchOfflineAsset(key); err != nil {
				return nil, err
			}
			result[address] = "/_fluxus/offline/" + key
		}
	}
	return result, nil
}

var offlineKey = regexp.MustCompile(`^[a-f0-9]{64}$`)

//wails:ignore
func (s *DatabaseService) OfflineMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/_fluxus/offline/") {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(405)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, "/_fluxus/offline/")
		if !offlineKey.MatchString(key) || s.db == nil {
			http.NotFound(w, r)
			return
		}
		var kind string
		if err := s.db.QueryRow("SELECT mime FROM offline_assets WHERE key=?", key).Scan(&kind); err != nil || !allowedOfflineMIME(kind) {
			http.NotFound(w, r)
			return
		}
		file, err := os.Open(filepath.Join(filepath.Dir(s.path), "offline", key+".bin"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodGet {
			if err = s.touchOfflineAsset(key); err != nil {
				http.Error(w, "offline cache unavailable", http.StatusServiceUnavailable)
				return
			}
		}
		w.Header().Set("Content-Type", kind)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		w.Header().Set("Cache-Control", "private,max-age=3600")
		http.ServeContent(w, r, key, info.ModTime(), file)
	})
}
func allowedOfflineMIME(kind string) bool {
	switch kind {
	case "image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "audio/mpeg", "audio/mp4", "audio/ogg", "audio/wav", "audio/x-wav", "audio/flac", "audio/webm", "video/mp4", "video/webm":
		return true
	}
	return false
}
func (s *DatabaseService) CancelOfflineDownload() {
	s.offlineCancelMu.Lock()
	defer s.offlineCancelMu.Unlock()
	if s.offlineCancel != nil {
		s.offlineCancel()
	}
}
func (s *DatabaseService) DownloadArticleOffline(id int64, includeMedia bool) (OfflineResult, error) {
	result := OfflineResult{Warnings: []string{}}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	article, err := s.Article(id)
	if err != nil {
		return result, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	s.offlineCancelMu.Lock()
	s.offlineCancel = cancel
	s.offlineCancelMu.Unlock()
	defer func() { s.offlineCancelMu.Lock(); s.offlineCancel = nil; s.offlineCancelMu.Unlock() }()
	urls := []string{}
	seen := map[string]bool{}
	add := func(address string) {
		if address != "" && !seen[address] {
			seen[address] = true
			urls = append(urls, address)
		}
	}
	add(article.ImageURL)
	base, _ := url.Parse(article.URL)
	if base == nil {
		base = &url.URL{}
	}
	for _, tag := range imageTags.FindAllString(first(article.ContentMarkup, article.Summary), -1) {
		for _, attr := range attributes.FindAllStringSubmatch(tag, -1) {
			if strings.EqualFold(attr[1], "src") {
				add(mediaURL(base, html.UnescapeString(first(attr[2], attr[3], attr[4]))))
				break
			}
		}
		if len(urls) >= 32 {
			break
		}
	}
	if includeMedia && article.MediaURL != "" && (article.MediaType == "audio" || article.MediaType == "video") {
		add(article.MediaURL)
	}
	for _, address := range urls {
		if ctx.Err() != nil {
			return result, ctx.Err()
		}
		cached, err := s.cacheOfflineAsset(ctx, address)
		if err != nil {
			result.Warnings = append(result.Warnings, fmt.Sprintf("%s: %v", address, err))
			continue
		}
		if cached {
			result.Cached++
		} else {
			result.Downloaded++
		}
	}
	return result, nil
}
func (s *DatabaseService) cacheOfflineAsset(ctx context.Context, address string) (bool, error) {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return false, errors.New("invalid asset URL")
	}
	hash := sha256.Sum256([]byte(address))
	key := hex.EncodeToString(hash[:])
	dir := filepath.Join(filepath.Dir(s.path), "offline")
	target := filepath.Join(dir, key+".bin")
	var exists int
	if err = s.db.QueryRow("SELECT count(*) FROM offline_assets WHERE url=?", address).Scan(&exists); err != nil {
		return false, err
	}
	if exists > 0 {
		if _, err = os.Stat(target); err == nil {
			return true, s.touchOfflineAsset(key)
		}
	}
	status, err := s.OfflineStatus()
	if err != nil {
		return false, err
	}
	remaining := status.LimitBytes - status.UsedBytes
	if remaining <= 0 {
		return false, errors.New("offline storage is full")
	}
	maxSize := int64(200 << 20)
	if remaining < maxSize {
		maxSize = remaining
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("User-Agent", "Fluxus/0.2 Offline Reader")
	client := &http.Client{Timeout: 3 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || req.URL.User != nil || (req.URL.Scheme != "http" && req.URL.Scheme != "https") {
			return errors.New("invalid asset redirect")
		}
		return nil
	}}
	response, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return false, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	kind, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if !allowedOfflineMIME(kind) {
		return false, errors.New("unsupported media type")
	}
	if strings.HasPrefix(kind, "image/") && maxSize > 10<<20 {
		maxSize = 10 << 20
	}
	if response.ContentLength > maxSize {
		return false, errors.New("asset exceeds storage or file size limit")
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return false, err
	}
	file, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return false, err
	}
	temp := file.Name()
	defer os.Remove(temp)
	size, copyErr := io.Copy(file, io.LimitReader(response.Body, maxSize+1))
	closeErr := file.Close()
	if copyErr != nil {
		return false, copyErr
	}
	if closeErr != nil {
		return false, closeErr
	}
	if size == 0 || size > maxSize {
		return false, errors.New("asset is empty or exceeds limit")
	}
	if err = os.Rename(temp, target); err != nil {
		return false, err
	}
	_, err = s.db.Exec("INSERT INTO offline_assets(url,key,mime,size,created_at) VALUES(?,?,?,?,?) ON CONFLICT(url) DO UPDATE SET key=excluded.key,mime=excluded.mime,size=excluded.size,created_at=excluded.created_at", address, key, kind, size, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		os.Remove(target)
		return false, err
	}
	return false, nil
}
func (s *DatabaseService) ClearOfflineDownloads() error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	rows, err := s.db.Query("SELECT key FROM offline_assets")
	if err != nil {
		return err
	}
	keys := []string{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, key := range keys {
		if !offlineKey.MatchString(key) {
			return errors.New("invalid cached asset key")
		}
		if err = os.Remove(filepath.Join(filepath.Dir(s.path), "offline", key+".bin")); err != nil && !os.IsNotExist(err) {
			return err
		}
		if _, err = s.db.Exec("DELETE FROM offline_assets WHERE key=?", key); err != nil {
			return err
		}
	}
	return nil
}

func (s *DatabaseService) touchOfflineAsset(key string) error {
	now := time.Now().UTC()
	_, err := s.db.Exec("UPDATE offline_assets SET last_accessed=? WHERE key=? AND (last_accessed='' OR last_accessed<?)", now.Format(time.RFC3339), key, now.Add(-time.Hour).Format(time.RFC3339))
	return err
}
