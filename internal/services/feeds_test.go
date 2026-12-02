package services

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestFeedImport(t *testing.T) {
	for _, format := range []struct{ name, body string }{
		{"RSS", `<rss version="2.0"><channel><title>Example</title><item><guid>one</guid><title>News</title><link>/news</link><description>Hello</description></item></channel></rss>`},
		{"AtomContent", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Releases</title><entry><id>v1</id><title>v1.0</title><link href="/news"/><content type="html">Hello</content></entry></feed>`},
		{"Atom", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Example</title><entry><id>one</id><title>News</title><link href="/news"/><summary>Hello</summary></entry></feed>`},
	} {
		t.Run(format.name, func(t *testing.T) {
			oldTransport := http.DefaultTransport
			http.DefaultTransport = feedTransport{format.body}
			defer func() { http.DefaultTransport = oldTransport }()
			serverURL := "https://example.com/feed"

			s := &DatabaseService{path: filepath.Join(t.TempDir(), "feeds.db")}
			if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
				t.Fatal(err)
			}
			defer s.ServiceShutdown()
			for i := 0; i < 2; i++ {
				if _, err := s.AddFeed(serverURL); err != nil {
					t.Fatal(err)
				}
			}
			feeds, err := s.ListFeeds()
			if err != nil || len(feeds) != 1 {
				t.Fatalf("feeds: %v %v", feeds, err)
			}
			articles, err := s.ListArticles(feeds[0].ID)
			if err != nil || len(articles) != 1 {
				t.Fatalf("articles: %v %v", articles, err)
			}
			stats, err := s.Stats()
			if err != nil || stats.TotalArticles != 1 || len(stats.FeedCounts) != 1 || stats.FeedCounts[0].Count != 1 {
				t.Fatalf("stats: %+v %v", stats, err)
			}
			if articles[0].URL != "https://example.com/news" || articles[0].Summary != "Hello" {
				t.Fatalf("article: %+v", articles[0])
			}
			if _, err := s.AddFeed("file:///tmp/feed.xml"); err == nil {
				t.Fatal("invalid scheme accepted")
			}
			if err := s.ServiceShutdown(); err != nil {
				t.Fatal(err)
			}
			if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
				t.Fatal(err)
			}
			articles, err = s.ListArticles(0)
			if err != nil || len(articles) != 1 {
				t.Fatalf("persistence: %v %v", articles, err)
			}
		})
	}
}

type feedTransport struct{ body string }

func (f feedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(f.body)), Header: make(http.Header), Request: req}, nil
}
