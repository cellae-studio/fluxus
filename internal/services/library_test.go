package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestArticleStateSurvivesRefresh(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>One</title></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "library.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/feed")
	if err != nil {
		t.Fatal(err)
	}
	articles, err := s.Library(f.ID, nil, "unread", "", 0)
	if err != nil || len(articles) != 1 {
		t.Fatalf("unread %v %v", articles, err)
	}
	matched, searchErr := s.Library(0, nil, "all", "One", 0)
	if searchErr != nil || len(matched) != 1 {
		t.Fatalf("search %+v %v", matched, searchErr)
	}
	matched, searchErr = s.Library(0, nil, "all", "%", 0)
	if searchErr != nil || len(matched) != 0 {
		t.Fatalf("literal wildcard %+v %v", matched, searchErr)
	}
	id := articles[0].ID
	if err = s.SetArticleRead(id, true); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleSaved(id, true); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed(f.URL); err != nil {
		t.Fatal(err)
	}
	articles, err = s.Library(0, nil, "saved", "", 0)
	if err != nil || len(articles) != 1 || !articles[0].IsRead {
		t.Fatalf("state %+v %v", articles, err)
	}
	articles, err = s.Library(0, nil, "unread", "", 0)
	if err != nil || len(articles) != 0 {
		t.Fatalf("unread after read %+v %v", articles, err)
	}
	feeds, err := s.ListFeeds()
	if err != nil || feeds[0].LastChecked == "" {
		t.Fatalf("status %+v %v", feeds, err)
	}
	if err = s.SetArticleRead(id, false); err != nil {
		t.Fatal(err)
	}
	if err = s.MarkFeedRead(f.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleSaved(id, false); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleRead(999, true); err == nil {
		t.Fatal("missing article accepted")
	}
}
