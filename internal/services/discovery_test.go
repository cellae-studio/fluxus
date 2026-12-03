package services

import (
	"net/http"
	"testing"
)

func TestDiscovery(t *testing.T) {
	s := &DatabaseService{}
	if _, err := s.DiscoverSources("r/golang"); err == nil {
		t.Fatal("retired Reddit provider accepted")
	}
	cases := []struct{ input, want string }{{"https://www.youtube.com/channel/UCabcdefghijklmnopqrstuv", "https://www.youtube.com/feeds/videos.xml?channel_id=UCabcdefghijklmnopqrstuv"}, {"https://medium.com/@example", "https://medium.com/feed/@example"}}
	for _, tc := range cases {
		got, err := s.DiscoverSources(tc.input)
		if err != nil || len(got) != 1 || got[0].URL != tc.want {
			t.Fatalf("provider %s: %+v %v", tc.input, got, err)
		}
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<html><head><link href='/feed?a=1&amp;b=2' type='application/rss+xml' rel='alternate' title='Main'><link rel="alternate" type="application/atom+xml" href="https://example.org/atom"/><link rel='alternate' type='application/rss+xml' href='javascript:alert(1)'></head></html>`}
	found, err := s.DiscoverSources("https://example.com/blog")
	if err != nil || len(found) != 2 || found[0].URL != "https://example.com/feed?a=1&b=2" {
		t.Fatalf("links %+v %v", found, err)
	}
	http.DefaultTransport = feedTransport{`<rss><channel><title>Direct</title></channel></rss>`}
	found, err = s.DiscoverSources("https://example.com/feed")
	if err != nil || len(found) != 1 || found[0].URL != "https://example.com/feed" {
		t.Fatalf("direct %+v %v", found, err)
	}
	if _, err = s.DiscoverSources("file:///secret"); err == nil {
		t.Fatal("file accepted")
	}
}
