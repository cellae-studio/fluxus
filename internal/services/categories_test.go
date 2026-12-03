package services

import (
	"context"
	"database/sql"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestCategoryMigrationAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = old.Exec(`CREATE TABLE feeds(id INTEGER PRIMARY KEY,url TEXT NOT NULL UNIQUE,title TEXT NOT NULL);INSERT INTO feeds(url,title) VALUES('https://example.com/feed','Old')`)
	if err != nil {
		t.Fatal(err)
	}
	old.Close()
	s := &DatabaseService{path: path}
	if err = s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	feeds, err := s.ListFeeds()
	if err != nil || len(feeds) != 1 || feeds[0].Category != "" {
		t.Fatalf("migration: %+v %v", feeds, err)
	}
	id := feeds[0].ID
	if err = s.SetFeedCategory(id, "  Technology  "); err != nil {
		t.Fatal(err)
	}
	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>New</title><item><guid>one</guid><title>One</title></item></channel></rss>`}
	refreshed, err := s.AddFeed("https://example.com/feed")
	if err != nil || refreshed.Category != "Technology" {
		t.Fatalf("refresh resets category: %+v %v", refreshed, err)
	}
	got, err := s.ListCategoryArticles("Technology")
	if err != nil || len(got) != 1 {
		t.Fatalf("filter: %+v %v", got, err)
	}
	got, err = s.ListCategoryArticles("")
	if err != nil || len(got) != 0 {
		t.Fatalf("uncategorized: %+v %v", got, err)
	}
	// A category article must remain available even if 501 newer unrelated
	// articles push it outside the unfiltered list window.
	_, err = s.db.Exec(`INSERT INTO feeds(url,title) VALUES('https://example.com/unrelated','Unrelated')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(`WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<501)
 INSERT INTO articles(feed_id,identity,title,url,summary,published)
 SELECT (SELECT id FROM feeds WHERE url='https://example.com/unrelated'),CAST(x AS TEXT),'Other','','','' FROM n`)
	if err != nil {
		t.Fatal(err)
	}
	got, err = s.ListCategoryArticles("Technology")
	if err != nil || len(got) != 1 || got[0].FeedID != id {
		t.Fatalf("category limit: %+v %v", got, err)
	}
	// Remove the unrelated fixture so persistence assertions below stay focused.
	if _, err = s.db.Exec("DELETE FROM feeds WHERE url='https://example.com/unrelated'"); err != nil {
		t.Fatal(err)
	}

	if err = s.SetFeedCategory(id, strings.Repeat("é", 81)); err == nil {
		t.Fatal("long category accepted")
	}
	if err = s.SetFeedCategory(999, "Missing"); err == nil {
		t.Fatal("missing feed accepted")
	}
	if err = s.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if err = s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	feeds, err = s.ListFeeds()
	if err != nil || feeds[0].Category != "Technology" {
		t.Fatalf("persistence: %+v %v", feeds, err)
	}
	added, err := s.AddFeedWithCategory("https://example.com/other", "Go")
	if err != nil || added.Category != "Go" {
		t.Fatalf("categorized add: %+v %v", added, err)
	}
	if err = s.SetFeedCategory(id, ""); err != nil {
		t.Fatal(err)
	}
	got, err = s.ListCategoryArticles("")
	if err != nil || len(got) != 1 {
		t.Fatalf("remove category: %+v %v", got, err)
	}
}
