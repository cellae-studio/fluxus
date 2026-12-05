package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type NotificationRule struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	FeedID  int64  `json:"feedId"`
	Keyword string `json:"keyword"`
	Enabled bool   `json:"enabled"`
}

func NewDatabaseService(notifier *notifications.NotificationService) *DatabaseService {
	return &DatabaseService{notifier: notifier}
}
func (s *DatabaseService) ListNotificationRules() ([]NotificationRule, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT id,name,feed_id,keyword,enabled FROM notification_rules ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []NotificationRule{}
	for rows.Next() {
		var r NotificationRule
		if err = rows.Scan(&r.ID, &r.Name, &r.FeedID, &r.Keyword, &r.Enabled); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}
func (s *DatabaseService) SaveNotificationRule(rule NotificationRule) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	rule.Name = strings.TrimSpace(rule.Name)
	rule.Keyword = strings.TrimSpace(rule.Keyword)
	if rule.Name == "" || utf8.RuneCountInString(rule.Name) > 80 || utf8.RuneCountInString(rule.Keyword) > 200 || rule.FeedID < 0 {
		return errors.New("invalid notification rule")
	}
	if rule.FeedID > 0 {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM feeds WHERE id=?", rule.FeedID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return errors.New("feed not found")
		}
	}
	_, err := s.db.Exec("INSERT INTO notification_rules(name,feed_id,keyword,enabled) VALUES(?,?,?,?) ON CONFLICT(name) DO UPDATE SET feed_id=excluded.feed_id,keyword=excluded.keyword,enabled=excluded.enabled", rule.Name, rule.FeedID, rule.Keyword, rule.Enabled)
	if err == nil && !rule.Enabled {
		_, err = s.db.Exec("DELETE FROM notification_queue WHERE rule_name=?", rule.Name)
	}
	return err
}
func (s *DatabaseService) DeleteNotificationRule(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("DELETE FROM notification_queue WHERE rule_name=(SELECT name FROM notification_rules WHERE id=?)", id); err != nil {
		return err
	}
	result, err := tx.Exec("DELETE FROM notification_rules WHERE id=?", id)
	if err = changed(result, err); err != nil {
		return err
	}
	return tx.Commit()
}
func queueArticleNotifications(ctx context.Context, tx *sql.Tx, id, feedID int64, title, summary string) error {
	rows, err := tx.QueryContext(ctx, "SELECT name,keyword FROM notification_rules WHERE enabled=1 AND (feed_id=0 OR feed_id=?)", feedID)
	if err != nil {
		return err
	}
	names := []string{}
	text := strings.ToLower(title + " " + summary)
	for rows.Next() {
		var name, keyword string
		if err = rows.Scan(&name, &keyword); err != nil {
			rows.Close()
			return err
		}
		if keyword == "" || strings.Contains(text, strings.ToLower(keyword)) {
			names = append(names, name)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		if _, err = tx.ExecContext(ctx, "INSERT INTO notification_queue(article_id,rule_name,created_at) VALUES(?,?,?)", id, name, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	return nil
}
func (s *DatabaseService) RequestNotificationPermission() (bool, error) {
	if !s.notificationReady {
		return false, fmt.Errorf("notifications are unavailable in this environment; run the packaged app: %v", s.notificationErr)
	}
	return s.notifier.RequestNotificationAuthorization()
}
func (s *DatabaseService) FlushNotifications() (int, error) {
	if s.db == nil {
		return 0, errors.New("database is not initialized")
	}
	if !s.notificationReady {
		return 0, nil
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	if quiet, err := s.notificationsQuiet(); err != nil || quiet {
		return 0, err
	}
	rows, err := s.db.Query("SELECT q.id,a.title FROM notification_queue q JOIN articles a ON a.id=q.article_id ORDER BY q.id LIMIT 50")
	if err != nil {
		return 0, err
	}
	count := 0
	var last int64
	titles := []string{}
	for rows.Next() {
		var title string
		if err = rows.Scan(&last, &title); err != nil {
			rows.Close()
			return 0, err
		}
		count++
		if len(titles) < 3 {
			titles = append(titles, title)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil || count == 0 {
		return 0, err
	}
	allowed, err := s.notifier.CheckNotificationAuthorization()
	if err != nil || !allowed {
		return 0, err
	}
	title := fmt.Sprintf("Fluxus · %d matching new articles", count)
	if count == 1 {
		title = "Fluxus · 1 matching new article"
	}
	if err = s.notifier.SendNotification(notifications.NotificationOptions{ID: fmt.Sprintf("fluxus-%d", time.Now().UnixNano()), Title: title, Body: strings.Join(titles, "\n")}); err != nil {
		return 0, err
	}
	_, err = s.db.Exec("DELETE FROM notification_queue WHERE id<=?", last)
	return count, err
}
func (s *DatabaseService) SetFeedPaused(id int64, paused bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("UPDATE feeds SET paused=? WHERE id=?", paused, id)
	return changed(result, err)
}
