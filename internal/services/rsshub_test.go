package services

import "testing"

func TestRSSHubURL(t *testing.T) {
	s := &DatabaseService{}
	got, err := s.RSSHubURL("https://hub.example.com/rss/", "/telegram/channel/name?limit=20")
	if err != nil || got != "https://hub.example.com/rss/telegram/channel/name?limit=20" {
		t.Fatal(got, err)
	}
	for _, fixture := range []struct{ instance, route, want string }{
		{"https://hub.example.com/rss%2Fprivate/", "/route/name", "https://hub.example.com/rss%2Fprivate/route/name"},
		{"https://hub.example.com/rss/", "/route/a%2Fb?target=a%2Fb&filter=x%26y", "https://hub.example.com/rss/route/a%2Fb?target=a%2Fb&filter=x%26y"},
		{"https://hub.example.com/rss%2F/", "/route/a%2Fb?limit=20", "https://hub.example.com/rss%2F/route/a%2Fb?limit=20"},
	} {
		got, err := s.RSSHubURL(fixture.instance, fixture.route)
		if err != nil || got != fixture.want {
			t.Fatalf("escaped path: got %q %v, want %q", got, err, fixture.want)
		}
	}
	for _, route := range []string{"https://evil.example/feed", "//evil.example/feed", "/../private", "/%2e%2e/private", "/a%2F..%2Fprivate", "/a\\b", "/"} {
		if _, err = s.RSSHubURL("https://hub.example.com", route); err == nil {
			t.Fatal("unsafe route accepted", route)
		}
	}
	for _, base := range []string{"file:///tmp", "https://user:password@example.com", "https://hub.example.com?key=secret"} {
		if _, err = s.RSSHubURL(base, "/telegram/channel/name"); err == nil {
			t.Fatal("unsafe instance accepted")
		}
	}
}
