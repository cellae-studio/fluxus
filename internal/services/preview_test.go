package services

import (
	"net/http"
	"strings"
	"testing"
)

func TestPreviewWithoutDatabaseOrSubscription(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Preview</title><item><title>Episode</title><link>https://example.com/post</link><enclosure url="/episode.mp3" type="audio/mpeg"/></item>` + strings.Repeat(`<item><title>Another</title></item>`, 8) + `</channel></rss>`}
	// No initialized DB: preview must remain entirely read-only.
	preview, err := (&DatabaseService{}).PreviewSource("https://example.com/rss")
	if err != nil || preview.Title != "Preview" || len(preview.Articles) != 5 {
		t.Fatalf("preview %+v %v", preview, err)
	}
	if preview.Articles[0].MediaType != "audio" || preview.Articles[0].MediaURL != "https://example.com/episode.mp3" {
		t.Fatalf("media %+v", preview.Articles[0])
	}
	for _, address := range []string{"file:///etc/passwd", "https://name:password@example.com/rss"} {
		if _, err = (&DatabaseService{}).PreviewSource(address); err == nil {
			t.Fatalf("unsafe address accepted: %s", address)
		}
	}
	http.DefaultTransport = feedTransport{`<html><title>Not a feed</title></html>`}
	if _, err = (&DatabaseService{}).PreviewSource("https://example.com"); err == nil {
		t.Fatal("HTML accepted")
	}
}
