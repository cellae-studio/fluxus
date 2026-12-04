package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestAutomationOnNewArticlesAndBackup(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>Go release</title><link>https://example.com/post</link></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "rules.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	if err := s.CreateCollection("Go"); err != nil {
		t.Fatal(err)
	}
	groups, _ := s.ListCollections(0)
	for _, action := range []string{"read", "save", "collection", "hide"} {
		if err := s.SaveAutomationRule(AutomationRule{Name: action, Keyword: "GO", Field: "title", Action: action, CollectionID: groups[0].ID, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	hidden, err := s.HiddenArticles()
	if err != nil || len(hidden) != 1 || !hidden[0].IsRead || !hidden[0].Saved {
		t.Fatalf("hidden %+v %v", hidden, err)
	}
	visible, _ := s.LibraryMedia(0, nil, "all", "", 0, true, "all")
	if len(visible) != 0 {
		t.Fatal("hidden article leaked")
	}
	stats, _ := s.Stats()
	if stats.TotalArticles != 0 {
		t.Fatal("hidden count leaked")
	}
	groups, _ = s.ListCollections(hidden[0].ID)
	if !groups[0].Selected {
		t.Fatal("collection rule failed")
	}
	if groups[0].Count != 0 {
		t.Fatal("hidden article included in collection count")
	}
	s.SetArticleRead(hidden[0].ID, false)
	s.AddFeed(f.URL)
	hidden, _ = s.HiddenArticles()
	if hidden[0].IsRead {
		t.Fatal("refresh reapplied rules to existing articles")
	}
	rules, _ := s.ListAutomationRules()
	count, err := s.PreviewAutomationRule(rules[0].ID)
	if err != nil || count != 1 {
		t.Fatal(count, err)
	}
	hidden, _ = s.HiddenArticles()
	if hidden[0].IsRead {
		t.Fatal("preview changed state")
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(snapshot)
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	rules, _ = s.ListAutomationRules()
	if len(rules) != 4 {
		t.Fatal("rules lost")
	}
	hidden, _ = s.HiddenArticles()
	if len(hidden) != 1 {
		t.Fatal("hidden state lost")
	}
	if err = s.RestoreHiddenArticle(hidden[0].ID); err != nil {
		t.Fatal(err)
	}
	visible, _ = s.LibraryMedia(0, nil, "all", "", 0, true, "all")
	if len(visible) != 1 {
		t.Fatal("restore failed")
	}
	if err = s.DeleteCollection(groups[0].ID); err != nil {
		t.Fatal(err)
	}
	rules, _ = s.ListAutomationRules()
	for _, rule := range rules {
		if rule.Action == "collection" && rule.Enabled {
			t.Fatal("deleted collection rule still enabled")
		}
	}
}

func TestAutomationHideClearsCanonicalNotifications(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>Go release</title><link>https://example.com/post</link></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "hidden-notifications.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	if err := s.SaveNotificationRule(NotificationRule{Name: "Go", Keyword: "Go", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, address := range []string{"https://example.com/feed-a", "https://example.com/feed-b"} {
		if _, err := s.AddFeed(address); err != nil {
			t.Fatal(err)
		}
	}
	var queued int
	if err := s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&queued); err != nil || queued != 2 {
		t.Fatalf("expected both physical copies queued: %d %v", queued, err)
	}
	// Only one feed matches this rule; its canonical copy must be cleared too.
	if err := s.SaveAutomationRule(AutomationRule{Name: "Hide Go", FeedURL: "https://example.com/feed-a", Keyword: "Go", Field: "title", Action: "hide", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	rules, err := s.ListAutomationRules()
	if err != nil || len(rules) != 1 {
		t.Fatalf("rules: %+v %v", rules, err)
	}
	if count, err := s.ApplyAutomationRule(rules[0].ID); err != nil || count != 1 {
		t.Fatalf("apply hide: %d %v", count, err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&queued); err != nil || queued != 0 {
		t.Fatalf("hidden copies still queued: %d %v", queued, err)
	}
	// An empty queue must return before authorization or a notification send.
	ready := s.notificationReady
	defer func() { s.notificationReady = ready }()
	s.notificationReady = true
	if count, err := s.FlushNotifications(); err != nil || count != 0 {
		t.Fatalf("hidden article notified: %d %v", count, err)
	}
}
