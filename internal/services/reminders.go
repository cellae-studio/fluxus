package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"strings"
	"time"
)

const reminderTimeFormat = "2006-01-02T15:04:05.000000000Z"

type ArticleReminder struct {
	CanonicalKey string `json:"canonicalKey"`
	DueAt        string `json:"dueAt"`
}
type ReminderItem struct {
	deliveryKey  string
	ArticleID    int64  `json:"articleId"`
	CanonicalKey string `json:"canonicalKey"`
	Title        string `json:"title"`
	FeedID       int64  `json:"feedId"`
	DueAt        string `json:"dueAt"`
}

func migrateReminders(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS article_reminders(canonical_key TEXT PRIMARY KEY,due_at TEXT NOT NULL)")
	return err
}
func (s *DatabaseService) SetArticleReminder(id int64, due string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	date, err := time.Parse(time.RFC3339Nano, due)
	if err != nil || !date.After(time.Now()) || date.After(time.Now().AddDate(5, 0, 0)) {
		return errors.New("choose a future reminder date within five years")
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var key string
	if err = tx.QueryRow("SELECT canonical_key FROM articles WHERE id=?", id).Scan(&key); err != nil {
		return err
	}
	if key == "" {
		return errors.New("article has no reminder identity")
	}
	var count int
	var existing bool
	if err = tx.QueryRow("SELECT count(*),EXISTS(SELECT 1 FROM article_reminders WHERE canonical_key=?) FROM article_reminders", key).Scan(&count, &existing); err != nil {
		return err
	}
	if count >= 500 && !existing {
		return errors.New("at most 500 reading reminders can be active")
	}
	if _, err = tx.Exec("INSERT INTO article_reminders(canonical_key,due_at) VALUES(?,?) ON CONFLICT(canonical_key) DO UPDATE SET due_at=excluded.due_at", key, date.UTC().Format(reminderTimeFormat)); err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE articles SET saved=1 WHERE canonical_key=?", key); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *DatabaseService) DeleteArticleReminder(key string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	_, err := s.db.Exec("DELETE FROM article_reminders WHERE canonical_key=?", key)
	return err
}
func (s *DatabaseService) ListArticleReminders(dueOnly bool) ([]ReminderItem, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query(`SELECT a.id,a.canonical_key,a.title,a.feed_id,r.due_at,a.url,f.url,a.identity FROM article_reminders r JOIN articles a ON a.id=(SELECT MAX(id) FROM articles copy WHERE copy.canonical_key=r.canonical_key) JOIN feeds f ON f.id=a.feed_id WHERE (?=0 OR r.due_at<=?) ORDER BY r.due_at,r.canonical_key LIMIT 500`, dueOnly, time.Now().UTC().Format(reminderTimeFormat))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ReminderItem{}
	for rows.Next() {
		var item ReminderItem
		var address, feedURL, identity string
		if err = rows.Scan(&item.ArticleID, &item.CanonicalKey, &item.Title, &item.FeedID, &item.DueAt, &address, &feedURL, &identity); err != nil {
			return nil, err
		}
		item.deliveryKey = revisionKey(address, feedURL, identity)
		result = append(result, item)
	}
	return result, rows.Err()
}
func reminderAlertKey(item ReminderItem) string {
	logical := item.deliveryKey
	if logical == "" {
		logical = item.CanonicalKey
	}
	hash := sha256.Sum256([]byte(logical + "\x00" + item.DueAt))
	return "reminder-alert:" + hex.EncodeToString(hash[:])
}
func (s *DatabaseService) FlushReadingReminders() (int, error) {
	if s.db == nil {
		return 0, errors.New("database is not initialized")
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	if quiet, err := s.notificationsQuiet(); err != nil || quiet {
		return 0, err
	}
	if !s.notificationReady {
		return 0, nil
	}
	allowed, err := s.notifier.CheckNotificationAuthorization()
	if err != nil || !allowed {
		return 0, err
	}
	items, err := s.ListArticleReminders(true)
	if err != nil {
		return 0, err
	}
	pending := []ReminderItem{}
	for _, item := range items {
		var exists int
		if err = s.db.QueryRow("SELECT count(*) FROM local_settings WHERE key=?", reminderAlertKey(item)).Scan(&exists); err != nil {
			return 0, err
		}
		if exists == 0 {
			pending = append(pending, item)
			if len(pending) == 20 {
				break
			}
		}
	}
	if len(pending) == 0 {
		return 0, nil
	}
	titles := []string{}
	for _, item := range pending {
		if len(titles) < 3 {
			titles = append(titles, item.Title)
		}
	}
	if err = s.notifier.SendNotification(notifications.NotificationOptions{ID: fmt.Sprintf("fluxus-reminder-%d", time.Now().UnixNano()), Title: fmt.Sprintf("Fluxus · %d reading reminders", len(pending)), Body: strings.Join(titles, "\n")}); err != nil {
		return 0, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	for _, item := range pending {
		if _, err = tx.Exec("INSERT OR REPLACE INTO local_settings(key,value) VALUES(?,'sent')", reminderAlertKey(item)); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Exec("DELETE FROM local_settings WHERE key LIKE 'reminder-alert:%' AND rowid NOT IN (SELECT rowid FROM local_settings WHERE key LIKE 'reminder-alert:%' ORDER BY rowid DESC LIMIT 10000)"); err != nil {
		return 0, err
	}
	return len(pending), tx.Commit()
}
func reminderSnapshot(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]ArticleReminder, error) {
	rows, err := tx.Query("SELECT canonical_key,due_at FROM article_reminders r WHERE EXISTS(SELECT 1 FROM articles a WHERE a.canonical_key=r.canonical_key) ORDER BY due_at,canonical_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ArticleReminder{}
	for rows.Next() {
		var item ArticleReminder
		if err = rows.Scan(&item.CanonicalKey, &item.DueAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func reconcileReminderKey(ctx context.Context, tx *sql.Tx, oldKey, newKey string) error {
	if oldKey == newKey {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO article_reminders(canonical_key,due_at) SELECT ?,due_at FROM article_reminders WHERE canonical_key=? AND ((SELECT count(*) FROM article_reminders)<500 OR NOT EXISTS(SELECT 1 FROM articles WHERE canonical_key=?))", newKey, oldKey, oldKey); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM article_reminders WHERE canonical_key=? AND NOT EXISTS(SELECT 1 FROM articles WHERE canonical_key=?)", oldKey, oldKey)
	return err
}

func (s *DatabaseService) startReminderLoop() {
	if !s.notificationReady {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.reminderCancel = cancel
	s.reminderDone = make(chan struct{})
	go func() {
		defer close(s.reminderDone)
		timer := time.NewTicker(30 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				_, _ = s.FlushReadingReminders()
				_, _ = s.FlushNotifications()
			}
		}
	}()
}
