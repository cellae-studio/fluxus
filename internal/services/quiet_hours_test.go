package services

import (
	"testing"
	"time"
)

func TestQuietHoursBoundaries(t *testing.T) {
	for _, item := range []struct {
		start, end, at string
		want           bool
	}{{"22:00", "08:00", "21:59", false}, {"22:00", "08:00", "22:00", true}, {"22:00", "08:00", "00:01", true}, {"22:00", "08:00", "07:59", true}, {"22:00", "08:00", "08:00", false}, {"09:00", "17:00", "12:00", true}, {"09:00", "17:00", "17:00", false}} {
		at, _ := time.Parse("15:04", item.at)
		if got := quietAt(QuietHours{Enabled: true, Start: item.start, End: item.end}, at); got != item.want {
			t.Fatalf("%+v got %v", item, got)
		}
	}
}
func TestQuietHoursLocalPolicy(t *testing.T) {
	s := syncTestService(t)
	if err := s.SetNotificationQuietHours(true, "22:00", "08:00"); err != nil {
		t.Fatal(err)
	}
	policy, err := s.NotificationQuietHours()
	if err != nil || !policy.Enabled || policy.Start != "22:00" {
		t.Fatal(policy, err)
	}
	for _, values := range [][2]string{{"25:00", "08:00"}, {"8:00", "09:00"}, {"08:00", "08:00"}} {
		if err = s.SetNotificationQuietHours(true, values[0], values[1]); err == nil {
			t.Fatal("invalid schedule accepted")
		}
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreBackupRecords(s.db, b); err != nil {
		t.Fatal(err)
	}
	policy, err = s.NotificationQuietHours()
	if err != nil || !policy.Enabled {
		t.Fatal("local preference lost", err)
	}
}

func TestQuietHoursPreservePendingNotifications(t *testing.T) {
	s := syncTestService(t)
	now := time.Now()
	start := now.Add(-time.Minute).Format("15:04")
	end := now.Add(time.Minute).Format("15:04")
	if err := s.SetNotificationQuietHours(true, start, end); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Feed');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','Pending','https://example.com/a','','','https://example.com/a');INSERT INTO notification_queue(article_id,rule_name,created_at) VALUES(1,'test','now')`)
	if err != nil {
		t.Fatal(err)
	}
	s.notificationReady = true
	defer func() { s.notificationReady = false }() // nil notifier must never be called during quiet hours.
	if count, err := s.FlushNotifications(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	if count, err := s.FlushReadingReminders(); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	var pending int
	if err = s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&pending); err != nil || pending != 1 {
		t.Fatal(pending, err)
	}
}
