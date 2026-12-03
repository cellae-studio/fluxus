package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

type failingTransport struct{}

func (failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("offline")
}
func TestWorkspaceStatesAndBackup(t *testing.T) {
	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "workspace.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	if err := s.SaveNotificationRule(NotificationRule{Name: "Go", Keyword: "Go", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>Go release</title><link>https://www.example.com/story?id=1&amp;utm_source=rss#top</link></item></channel></rss>`}
	f, err := s.AddFeedWithCategory("https://example.com/feed-a", "Go")
	if err != nil {
		t.Fatal(err)
	}
	var queueCount int
	if err = s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&queueCount); err != nil || queueCount != 1 {
		t.Fatalf("notification %d %v", queueCount, err)
	}
	if _, err = s.AddFeed(f.URL); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&queueCount); err != nil || queueCount != 1 {
		t.Fatalf("repeat notification %d %v", queueCount, err)
	}
	http.DefaultTransport = feedTransport{`<rss><channel><title>Other</title><item><guid>two</guid><title>Go release copy</title><link>http://example.com/story?id=1</link></item></channel></rss>`}
	if _, err = s.AddFeed("https://example.com/feed-b"); err != nil {
		t.Fatal(err)
	}
	all, err := s.LibraryView(0, nil, "all", "", 0, false)
	if err != nil || len(all) != 2 {
		t.Fatalf("all %+v %v", all, err)
	}
	dedup, err := s.LibraryView(0, nil, "all", "", 0, true)
	if err != nil || len(dedup) != 1 {
		t.Fatalf("dedupe %+v %v", dedup, err)
	}
	inFeed, err := s.LibraryView(f.ID, nil, "all", "", 0, true)
	if err != nil || len(inFeed) != 1 {
		t.Fatalf("scoped dedupe %+v %v", inFeed, err)
	}
	opened, err := s.OpenArticle(inFeed[0].ID)
	if err != nil || opened.LastOpened == "" || !opened.IsRead {
		t.Fatalf("history %+v %v", opened, err)
	}
	history, err := s.LibraryView(0, nil, "history", "", 0, true)
	if err != nil || len(history) != 1 {
		t.Fatalf("history query %+v %v", history, err)
	}
	unread, err := s.LibraryView(0, nil, "unread", "", 0, false)
	if err != nil || len(unread) != 0 {
		t.Fatalf("canonical read %+v %v", unread, err)
	}
	if err = s.SaveReadingPosition(opened.ID, .73); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleSaved(opened.ID, true); err != nil {
		t.Fatal(err)
	}
	category := "Go"
	if err = s.SaveView(SavedView{Name: "Go releases", FeedID: f.ID, Category: &category, Mode: "saved", Query: "Go", Deduplicate: true}); err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = failingTransport{}
	if _, err = s.AddFeed(f.URL); err == nil {
		t.Fatal("offline fetch succeeded")
	}
	feeds, err := s.ListFeeds()
	if err != nil {
		t.Fatal(err)
	}
	for _, feed := range feeds {
		if feed.ID == f.ID {
			retry, e := time.Parse(time.RFC3339, feed.NextRetry)
			if e != nil || feed.ErrorCount != 1 || feed.LastError == "" || !retry.After(time.Now()) {
				t.Fatalf("backoff %+v %v", feed, e)
			}
		}
	}
	if err = s.SetFeedPaused(f.ID, true); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	info, err := s.PreviewBackup(string(data))
	if err != nil || info.Feeds != 2 || info.Articles != 2 || info.Views != 1 || info.Rules != 1 {
		t.Fatalf("preview %+v %v", info, err)
	}
	if err = s.RestoreBackup(string(data), false); err == nil {
		t.Fatal("restore without confirmation")
	}
	invalid := snapshot
	invalid.Version = 999
	bad, _ := json.Marshal(invalid)
	if err = s.RestoreBackup(string(bad), true); err == nil {
		t.Fatal("bad version restored")
	}
	invalid = snapshot
	invalid.Articles = append([]backupArticle(nil), snapshot.Articles...)
	invalid.Articles[0].URL = "javascript:alert(1)"
	bad, _ = json.Marshal(invalid)
	if err = s.RestoreBackup(string(bad), true); err == nil {
		t.Fatal("unsafe URL restored")
	}
	if err = s.BulkEditFeeds([]int64{f.ID}, "", true); err != nil {
		t.Fatal(err)
	}
	views, err := s.ListSavedViews()
	if err != nil || len(views) != 0 {
		t.Fatalf("dangling views %+v %v", views, err)
	}
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	restored, err := s.Article(opened.ID)
	if err != nil || restored.Progress != .73 || !restored.Saved || !restored.IsRead {
		t.Fatalf("restored %+v %v", restored, err)
	}
	views, err = s.ListSavedViews()
	if err != nil || len(views) != 1 {
		t.Fatalf("restored views %+v %v", views, err)
	}
	matches, err := s.LibraryView(0, nil, "all", "Go", 0, true)
	if err != nil || len(matches) != 1 {
		t.Fatalf("restored FTS %+v %v", matches, err)
	}
	rules, err := s.ListNotificationRules()
	if err != nil || len(rules) != 1 {
		t.Fatal(err)
	}
	if err = s.SaveNotificationRule(NotificationRule{Name: rules[0].Name, Keyword: "Go", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRow("SELECT count(*) FROM notification_queue").Scan(&queueCount); err != nil || queueCount != 0 {
		t.Fatalf("paused queue %d %v", queueCount, err)
	}
}
func TestCanonicalIdentity(t *testing.T) {
	if canonicalArticleKey("https://example.com/article?id=1", 1, "a") == canonicalArticleKey("https://example.com/article?id=2", 1, "b") {
		t.Fatal("content ID removed")
	}
	if canonicalArticleKey("", 1, "a") == canonicalArticleKey("", 2, "a") {
		t.Fatal("empty links merged")
	}
}

func TestCanonicalEscapedPath(t *testing.T) {
	for _, paths := range [][2]string{{"/a%2Fb", "/a/b"}, {"/a%2F", "/a"}, {"/a%2F/", "/a/"}} {
		if canonicalArticleKey("https://example.com"+paths[0], 1, "a") == canonicalArticleKey("https://example.com"+paths[1], 1, "b") {
			t.Fatalf("merged distinct escaped paths %q and %q", paths[0], paths[1])
		}
	}
	if canonicalArticleKey("https://example.com/a%2Fb/", 1, "a") != canonicalArticleKey("https://example.com/a%2Fb", 1, "b") {
		t.Fatal("literal trailing slash was not normalized")
	}
}

func TestLateCanonicalCopyAndBulkRead(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "copies.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>one</guid><title>Story</title><link>https://example.com/story</link></item></channel></rss>`}
	f, err := s.AddFeedWithCategory("https://example.com/feed-a", "A")
	if err != nil {
		t.Fatal(err)
	}
	articles, err := s.ListArticles(f.ID)
	if err != nil || len(articles) != 1 {
		t.Fatalf("articles %v %v", articles, err)
	}
	opened, err := s.OpenArticle(articles[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{s.SetArticleSaved(opened.ID, true), s.SaveReadingPosition(opened.ID, .65), s.SaveArticleContent(opened.ID, "Cached story")} {
		if err != nil {
			t.Fatal(err)
		}
	}
	second, err := s.AddFeed("https://example.com/feed-b")
	if err != nil {
		t.Fatal(err)
	}
	copies, err := s.ListArticles(second.ID)
	if err != nil || len(copies) != 1 {
		t.Fatalf("copies %v %v", copies, err)
	}
	copy := copies[0]
	if !copy.IsRead || !copy.Saved || copy.Progress != .65 || copy.ContentText != "Cached story" || copy.LastOpened != opened.LastOpened {
		t.Fatalf("late copy lost shared state: %+v", copy)
	}
	// Empty keys represent unrelated legacy records and must never share state.
	for _, feed := range []int64{f.ID, second.ID} {
		if _, err = s.db.Exec("INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key) VALUES(?,?,?,'','','','')", feed, "empty", "Unrelated"); err != nil {
			t.Fatal(err)
		}
	}
	for _, mark := range []struct {
		name string
		run  func() error
	}{{"feed", func() error { return s.MarkFeedRead(f.ID) }}, {"category", func() error { category := "A"; return s.MarkLibraryRead(0, &category) }}} {
		t.Run(mark.name, func(t *testing.T) {
			if _, err := s.db.Exec("UPDATE articles SET is_read=0"); err != nil {
				t.Fatal(err)
			}
			if err := mark.run(); err != nil {
				t.Fatal(err)
			}
			got, err := s.Article(copy.ID)
			if err != nil || !got.IsRead {
				t.Fatalf("copy not marked: %+v %v", got, err)
			}
			var read bool
			if err = s.db.QueryRow("SELECT is_read FROM articles WHERE feed_id=? AND canonical_key=''", second.ID).Scan(&read); err != nil || read {
				t.Fatalf("unrelated empty key marked: %v %v", read, err)
			}
		})
	}
}

func TestLegacyCopiesKeepReadAndSavedOnMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TABLE feeds(id INTEGER PRIMARY KEY,url TEXT NOT NULL UNIQUE,title TEXT NOT NULL);
 INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B');
 CREATE TABLE articles(id INTEGER PRIMARY KEY,feed_id INTEGER NOT NULL REFERENCES feeds(id),identity TEXT NOT NULL,title TEXT NOT NULL,url TEXT NOT NULL,summary TEXT NOT NULL,published TEXT NOT NULL,is_read INTEGER NOT NULL DEFAULT 0,saved INTEGER NOT NULL DEFAULT 0,UNIQUE(feed_id,identity));
 INSERT INTO articles(feed_id,identity,title,url,summary,published,is_read,saved) VALUES(1,'a','A','https://example.com/story','','',1,1),(2,'b','B','https://example.com/story','','',0,0);`)
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()
	s := &DatabaseService{path: path}
	if err = s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	articles, err := s.LibraryView(0, nil, "all", "", 0, true)
	if err != nil || len(articles) != 1 || !articles[0].IsRead || !articles[0].Saved {
		t.Fatalf("legacy state lost: %+v %v", articles, err)
	}
}
