package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestSubscriptionManagement(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>One</title><link>https://example.com/story</link></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "subscriptions.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeedWithCategory("https://example.com/feed", "News & Tech")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.UpdateFeedDetails(f.ID, "My <Feed>", "News & Tech"); err != nil {
		t.Fatal(err)
	}
	exported, err := s.ExportOPML()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := s.ParseOPML(exported)
	if err != nil || len(parsed) != 1 || parsed[0].Title != "My <Feed>" || parsed[0].Category != "News & Tech" {
		t.Fatalf("roundtrip %+v %v", parsed, err)
	}
	if _, err = s.ParseOPML(`<opml><body><outline xmlUrl="file:///private/data"/></body></opml>`); err == nil {
		t.Fatal("file accepted")
	}
	if _, err = s.ParseOPML(`<html/>`); err == nil {
		t.Fatal("nonOPML accepted")
	}
	if _, err = s.ParseOPML(strings.Repeat("x", (1<<20)+1)); err == nil {
		t.Fatal("large file accepted")
	}
	if err = s.BulkEditFeeds([]int64{f.ID}, "Moved", false); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed(f.URL); err != nil {
		t.Fatal(err)
	}
	feeds, err := s.ListFeeds()
	if err != nil || feeds[0].Title != "My <Feed>" || feeds[0].Category != "Moved" {
		t.Fatalf("rename refresh %+v %v", feeds, err)
	}
	a, err := s.ListArticles(f.ID)
	if err != nil || len(a) != 1 {
		t.Fatal(err)
	}
	page, err := s.FetchArticlePage(a[0].ID)
	if err != nil || page == "" {
		t.Fatalf("page %v", err)
	}
	if err = s.SaveArticleContent(a[0].ID, "A cached article for offline reading."); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed(f.URL); err != nil {
		t.Fatal(err)
	}
	a, err = s.ListArticles(f.ID)
	if err != nil || a[0].ContentText == "" {
		t.Fatalf("cache erased %+v %v", a, err)
	}
	if err = s.BulkEditFeeds([]int64{f.ID}, "", true); err != nil {
		t.Fatal(err)
	}
	a, err = s.ListArticles(0)
	if err != nil || len(a) != 0 {
		t.Fatalf("cascade %+v %v", a, err)
	}
}
