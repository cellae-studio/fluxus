package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestRichContentCacheBackupAndCopies(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Stories</title><item><guid>one</guid><link>https://example.com/story</link><title>One</title></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "rich.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	articles, _ := s.ListArticles(f.ID)
	id := articles[0].ID
	markup := `<p>Hello <strong>world</strong></p><pre><code>go test</code></pre>`
	if err = s.SaveArticleRichContent(id, "Hello world go test", markup); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed("https://example.com/other"); err != nil {
		t.Fatal(err)
	}
	all, _ := s.ListArticles(0)
	for _, a := range all {
		if a.ContentMarkup != markup {
			t.Fatal("new copy lost cached markup")
		}
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(snapshot)
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	a, err := s.Article(id)
	if err != nil || a.ContentMarkup != markup || a.ContentText != "Hello world go test" {
		t.Fatalf("cache %+v %v", a, err)
	}
	if err = s.SaveArticleRichContent(999, "text", markup); err == nil {
		t.Fatal("missing article accepted")
	}
}
