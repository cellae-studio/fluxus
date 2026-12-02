package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestResolveFeedAddress(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"wailsapp/wails", "https://github.com/wailsapp/wails/releases.atom"},
		{"github.com/WailsApp/Wails", "https://github.com/wailsapp/wails/releases.atom"},
		{"https://github.com/wailsapp/wails.git/", "https://github.com/wailsapp/wails/releases.atom"},
		{"https://github.com/wailsapp/wails/releases", "https://github.com/wailsapp/wails/releases.atom"},
		{"https://github.com/wailsapp/wails/commits/main.atom", "https://github.com/wailsapp/wails/commits/main.atom"},
		{"https://go.dev/blog/feed.atom", "https://go.dev/blog/feed.atom"},
		{"https://github.com.evil.test/a/b", "https://github.com.evil.test/a/b"},
	} {
		got, err := resolveFeedAddress(tc.input)
		if err != nil || got != tc.want {
			t.Errorf("%q => %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
	for _, input := range []string{"https://github.com/wailsapp", "https://github.com/a/b/issues", "https://github.com/a/.."} {
		if _, err := resolveFeedAddress(input); err == nil {
			t.Errorf("expected rejection: %s", input)
		}
	}
}

func TestGitHubImportStoresResolvedURL(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<feed xmlns="http://www.w3.org/2005/Atom"><title>Releases</title></feed>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "github.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	for _, input := range []string{"wailsapp/wails", "https://github.com/wailsapp/wails/releases.atom"} {
		feed, err := s.AddFeed(input)
		if err != nil {
			t.Fatal(err)
		}
		if feed.URL != "https://github.com/wailsapp/wails/releases.atom" {
			t.Fatalf("stored URL: %s", feed.URL)
		}
	}
	feeds, err := s.ListFeeds()
	if err != nil || len(feeds) != 1 {
		t.Fatalf("duplicate feed: %+v, %v", feeds, err)
	}
}

func TestGitHubTrackingOptions(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<feed xmlns="http://www.w3.org/2005/Atom"><title>Repo</title></feed>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "github-options.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	for _, tc := range []struct{ kind, branch, suffix string }{{"releases", "", "/releases.atom"}, {"tags", "", "/tags.atom"}, {"commits", "main", "/commits/main.atom"}} {
		feed, err := s.AddGitHubRepository("wailsapp/wails", tc.kind, tc.branch, "Projects")
		if err != nil || feed.URL != "https://github.com/wailsapp/wails"+tc.suffix || feed.Category != "Projects" {
			t.Fatalf("tracking %+v %v", feed, err)
		}
	}
	if _, err := s.AddGitHubRepository("https://example.com/a/b", "tags", "", ""); err == nil {
		t.Fatal("non GitHub accepted")
	}
	if _, err := s.AddGitHubRepository("wailsapp/wails", "commits", "../secret", ""); err == nil {
		t.Fatal("invalid branch accepted")
	}
	if _, err := s.AddGitHubRepository("wailsapp/wails", "other", "", ""); err == nil {
		t.Fatal("invalid kind accepted")
	}
}
