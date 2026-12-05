package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type OfflineCleanupPolicy struct {
	Enabled bool `json:"enabled"`
	Days    int  `json:"days"`
}
type OfflineCleanupPreview struct {
	Files          int   `json:"files"`
	Bytes          int64 `json:"bytes"`
	ProtectedFiles int   `json:"protectedFiles"`
}
type OfflineCleanupResult struct {
	Removed  int      `json:"removed"`
	Bytes    int64    `json:"bytes"`
	Warnings []string `json:"warnings"`
}

func validCleanupDays(days int) bool { return days == 7 || days == 30 || days == 90 || days == 180 }
func (s *DatabaseService) OfflineCleanupPolicy() (OfflineCleanupPolicy, error) {
	result := OfflineCleanupPolicy{Days: 30}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	var raw string
	err := s.db.QueryRow("SELECT value FROM local_settings WHERE key='offline_cleanup_policy'").Scan(&raw)
	if err == sql.ErrNoRows {
		return result, nil
	}
	if err != nil {
		return result, err
	}
	if err = json.Unmarshal([]byte(raw), &result); err != nil {
		return result, err
	}
	if !validCleanupDays(result.Days) {
		return result, errors.New("invalid offline cleanup policy")
	}
	return result, nil
}
func (s *DatabaseService) SetOfflineCleanupPolicy(enabled bool, days int) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if !validCleanupDays(days) {
		return errors.New("choose 7, 30, 90 or 180 days")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	raw, err := json.Marshal(OfflineCleanupPolicy{Enabled: enabled, Days: days})
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT INTO local_settings(key,value) VALUES('offline_cleanup_policy',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", string(raw))
	return err
}
func offlineLogicalKey(address, feed, identity string) string {
	if address != "" {
		return canonicalArticleKey(address, 1, "")
	}
	return feed + "\x00" + identity
}
func offlineProtectionKey(logical string) string {
	sum := sha256.Sum256([]byte(logical))
	return "offline-protect:" + hex.EncodeToString(sum[:])
}
func (s *DatabaseService) offlineLogicalArticle(id int64) (string, error) {
	if s.db == nil {
		return "", errors.New("database is not initialized")
	}
	var address, feed, identity string
	err := s.db.QueryRow("SELECT a.url,f.url,a.identity FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE a.id=?", id).Scan(&address, &feed, &identity)
	return offlineLogicalKey(address, feed, identity), err
}
func (s *DatabaseService) OfflineArticleProtected(id int64) (bool, error) {
	key, err := s.offlineLogicalArticle(id)
	if err != nil {
		return false, err
	}
	var count int
	err = s.db.QueryRow("SELECT count(*) FROM local_settings WHERE key=?", offlineProtectionKey(key)).Scan(&count)
	return count > 0, err
}
func (s *DatabaseService) SetOfflineArticleProtected(id int64, protected bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	key, err := s.offlineLogicalArticle(id)
	if err != nil {
		return err
	}
	if protected {
		_, err = s.db.Exec("INSERT OR REPLACE INTO local_settings(key,value) VALUES(?,?)", offlineProtectionKey(key), key)
	} else {
		_, err = s.db.Exec("DELETE FROM local_settings WHERE key=?", offlineProtectionKey(key))
	}
	return err
}

type cleanupAsset struct {
	URL, Key string
	Size     int64
}

func cleanupCandidates(tx *sql.Tx, days int) ([]cleanupAsset, int, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -days).Format(time.RFC3339)
	rows, err := tx.Query("SELECT url,key,size FROM offline_assets WHERE CASE WHEN last_accessed='' THEN created_at ELSE last_accessed END < ? ORDER BY created_at", cutoff)
	if err != nil {
		return nil, 0, err
	}
	candidates := []cleanupAsset{}
	wanted := map[string]bool{}
	for rows.Next() {
		var asset cleanupAsset
		if err = rows.Scan(&asset.URL, &asset.Key, &asset.Size); err != nil {
			rows.Close()
			return nil, 0, err
		}
		candidates = append(candidates, asset)
		wanted[asset.URL] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 0, err
	}
	pins := map[string]bool{}
	rows, err = tx.Query("SELECT value FROM local_settings WHERE key LIKE 'offline-protect:%'")
	if err != nil {
		return nil, 0, err
	}
	for rows.Next() {
		var logical string
		if err = rows.Scan(&logical); err != nil {
			rows.Close()
			return nil, 0, err
		}
		pins[logical] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 0, err
	}
	protected := map[string]bool{}
	rows, err = tx.Query(`SELECT a.url,f.url,a.identity,a.saved,a.image_url,a.media_url,a.content_markup,a.summary,EXISTS(SELECT 1 FROM articles copy WHERE copy.canonical_key!='' AND copy.canonical_key=a.canonical_key AND copy.saved=1) FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE a.saved=1 OR EXISTS(SELECT 1 FROM articles copy WHERE copy.canonical_key!='' AND copy.canonical_key=a.canonical_key AND copy.saved=1) OR ?`, len(pins) > 0)
	if err != nil {
		return nil, 0, err
	}
	for rows.Next() {
		var address, feed, identity, image, media, markup, summary string
		var saved, shared bool
		if err = rows.Scan(&address, &feed, &identity, &saved, &image, &media, &markup, &summary, &shared); err != nil {
			rows.Close()
			return nil, 0, err
		}
		if !saved && !shared && !pins[offlineLogicalKey(address, feed, identity)] {
			continue
		}
		add := func(value string) {
			if wanted[value] {
				protected[value] = true
			}
		}
		add(image)
		add(media)
		base, _ := url.Parse(address)
		if base == nil {
			base = &url.URL{}
		}
		for _, content := range []string{markup, summary} {
			for _, tag := range imageTags.FindAllString(content, -1) {
				for _, attr := range attributes.FindAllStringSubmatch(tag, -1) {
					if strings.EqualFold(attr[1], "src") {
						add(mediaURL(base, html.UnescapeString(first(attr[2], attr[3], attr[4]))))
						break
					}
				}
			}
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, 0, err
	}
	result := []cleanupAsset{}
	kept := 0
	for _, asset := range candidates {
		if protected[asset.URL] {
			kept++
		} else {
			result = append(result, asset)
		}
	}
	return result, kept, nil
}
func (s *DatabaseService) PreviewOfflineCleanup(days int) (OfflineCleanupPreview, error) {
	result := OfflineCleanupPreview{}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	if !validCleanupDays(days) {
		return result, errors.New("invalid cleanup age")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	items, kept, err := cleanupCandidates(tx, days)
	if err != nil {
		return result, err
	}
	result.Files = len(items)
	result.ProtectedFiles = kept
	for _, item := range items {
		result.Bytes += item.Size
	}
	return result, nil
}
func (s *DatabaseService) CleanupOfflineStorage(days int) (OfflineCleanupResult, error) {
	return s.cleanupOfflineStorage(days, false)
}
func (s *DatabaseService) cleanupOfflineStorage(days int, automatic bool) (OfflineCleanupResult, error) {
	result := OfflineCleanupResult{Warnings: []string{}}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	if !automatic && !validCleanupDays(days) {
		return result, errors.New("invalid cleanup age")
	}
	s.offlineMu.Lock()
	defer s.offlineMu.Unlock()
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	if automatic {
		policy, err := s.OfflineCleanupPolicy()
		if err != nil || !policy.Enabled {
			return result, err
		}
		days = policy.Days
		var previous string
		err = s.db.QueryRow("SELECT value FROM local_settings WHERE key='offline_cleanup_last'").Scan(&previous)
		if err != nil && err != sql.ErrNoRows {
			return result, err
		}
		if at, err := time.Parse(time.RFC3339, previous); err == nil && time.Since(at) < time.Hour {
			return result, nil
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	items, _, err := cleanupCandidates(tx, days)
	if err != nil {
		return result, err
	}
	for index, item := range items {
		if index >= 500 {
			result.Warnings = append(result.Warnings, "More eligible files remain; run cleanup again to continue.")
			break
		}
		if !offlineKey.MatchString(item.Key) {
			return result, errors.New("invalid cached asset key")
		}
		err = os.Remove(filepath.Join(filepath.Dir(s.path), "offline", item.Key+".bin"))
		if err != nil && !os.IsNotExist(err) {
			result.Warnings = append(result.Warnings, err.Error())
			continue
		}
		if _, err = tx.Exec("DELETE FROM offline_assets WHERE key=?", item.Key); err != nil {
			return result, err
		}
		result.Removed++
		result.Bytes += item.Size
	}
	if automatic {
		if _, err = tx.Exec("INSERT INTO local_settings(key,value) VALUES('offline_cleanup_last',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", time.Now().UTC().Format(time.RFC3339)); err != nil {
			return result, err
		}
	}
	return result, tx.Commit()
}
func (s *DatabaseService) RunAutomaticOfflineCleanup() (OfflineCleanupResult, error) {
	return s.cleanupOfflineStorage(0, true)
}
