package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

type offlineTransport struct{}

func (offlineTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	kind, body := "image/png", "PNG bytes for cache"
	if strings.HasSuffix(r.URL.Path, ".mp3") {
		kind, body = "audio/mpeg", "audio bytes for cache"
	}
	if strings.HasSuffix(r.URL.Path, ".html") {
		kind, body = "text/html", "<script>alert(1)</script>"
	}
	if strings.HasSuffix(r.URL.Path, ".rss") {
		kind, body = "application/rss+xml", `<rss><channel><title>Offline</title><item><guid>one</guid><title>Episode</title><link>https://example.com/story</link><description><![CDATA[<p>Story</p><img src="https://example.com/cover.png">]]></description><enclosure url="https://example.com/episode.mp3" type="audio/mpeg"/></item></channel></rss>`
	}
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: r, ContentLength: int64(len(body))}, nil
}
func TestOfflineDownloadsMiddlewareAndLimits(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = offlineTransport{}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "offline.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/feed.rss")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListArticles(f.ID)
	result, err := s.DownloadArticleOffline(items[0].ID, true)
	if err != nil || result.Downloaded != 2 || len(result.Warnings) != 0 {
		t.Fatalf("download %+v %v", result, err)
	}
	status, _ := s.OfflineStatus()
	if status.Files != 2 || status.UsedBytes == 0 {
		t.Fatal(status)
	}
	cached, err := s.CachedAssetURLs([]string{"https://example.com/cover.png", "https://example.com/episode.mp3"})
	if err != nil || len(cached) != 2 {
		t.Fatal(cached, err)
	}
	middleware := s.OfflineMiddleware(http.NotFoundHandler())
	request := httptest.NewRequest("GET", cached["https://example.com/episode.mp3"], nil)
	request.Header.Set("Range", "bytes=0-4")
	response := httptest.NewRecorder()
	middleware.ServeHTTP(response, request)
	if response.Code != 206 || response.Header().Get("X-Content-Type-Options") != "nosniff" || response.Body.String() != "audio" {
		t.Fatalf("range %d %s", response.Code, response.Body.String())
	}
	result, err = s.DownloadArticleOffline(items[0].ID, true)
	if err != nil || result.Cached != 2 {
		t.Fatal(result, err)
	}
	if _, err = s.cacheOfflineAsset(context.Background(), "https://example.com/unsafe.html"); err == nil {
		t.Fatal("executable content cached")
	}
	if err = s.SetOfflineLimit(1); err == nil {
		t.Fatal("invalid limit accepted")
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(snapshot)
	if strings.Contains(string(data), "offline_assets") {
		t.Fatal("device paths leaked into backup")
	}
	if err = s.ClearOfflineDownloads(); err != nil {
		t.Fatal(err)
	}
	status, _ = s.OfflineStatus()
	if status.Files != 0 || status.UsedBytes != 0 {
		t.Fatal("clear failed")
	}
	response = httptest.NewRecorder()
	middleware.ServeHTTP(response, httptest.NewRequest("GET", "/_fluxus/offline/../../offline.db", nil))
	if response.Code != 404 {
		t.Fatal("traversal accepted")
	}
}
