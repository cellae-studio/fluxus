package services

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBrowserBridgeAuthenticationOriginAndSavedLinks(t *testing.T) {
	s := syncTestService(t)
	token := strings.Repeat("a", 64)
	handler := s.browserHandler(token)
	request := func(origin, auth, host, body string) int {
		r := httptest.NewRequest("POST", "http://127.0.0.1:9246/v1/save", strings.NewReader(body))
		r.Host = host
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", auth)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	payload := `{"url":"https://example.com/story?utm_source=browser","title":"A page"}`
	for _, test := range []struct {
		origin, auth, host string
		want               int
	}{{"chrome-extension://abc", "", "127.0.0.1:9246", 401}, {"https://evil.example", "Bearer " + token, "127.0.0.1:9246", 403}, {"chrome-extension://abc", "Bearer " + token, "evil.example:9246", 403}, {"chrome-extension://abc", "Bearer " + token, "127.0.0.1:9246", 200}} {
		if got := request(test.origin, test.auth, test.host, payload); got != test.want {
			t.Fatalf("status %d want%d", got, test.want)
		}
	}
	if got := request("", "Bearer "+token, "127.0.0.1:9246", `{"url":"javascript:alert(1)"}`); got != 400 {
		t.Fatal("unsafeURLaccepted")
	}
	if err := s.SaveReadingLink("https://example.com/story", "New title"); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListArticles(0)
	if err != nil || len(items) != 1 || !items[0].Saved {
		t.Fatalf("savedlink %+v %v", items, err)
	}
	feeds, _ := s.ListFeeds()
	if len(feeds) != 1 || !feeds[0].Paused {
		t.Fatal("bookmarksource notpaused")
	}
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = rejectNetworkTransport{}
	if _, err = s.AddFeed(savedPagesURL); err != nil {
		t.Fatal("savedpagesrefresh mustnotfetch", err)
	}
	backup, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(backup)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), token) {
		t.Fatal("token inbackup")
	}
}

type rejectNetworkTransport struct{}

func (rejectNetworkTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("unexpected network request")
}
