package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestMediaImportAndBackup(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	fixtures := []struct{ name, xml, kind, media, image, author string }{
		{"atomEnclosure", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Podcast</title><icon>/icon.png</icon><entry><id>episode-one</id><title>Episode</title><author><name>Host</name></author><link rel="alternate" href="/episode"/><link rel="enclosure" href="/episode.mp3" type="audio/mpeg"/></entry></feed>`, "audio", "https://example.com/episode.mp3", "", "Host"},
		{"unsafeAtomEnclosure", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Podcast</title><icon>/icon.png</icon><entry><id>episode-one</id><title>Episode</title><link rel="enclosure" href="file:///private/episode.mp3" type="audio/mpeg"/></entry></feed>`, "article", "", "", ""},
		{"podcast", `<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Podcast</title><image><url>/icon.png</url></image><item><guid>one</guid><title>Episode</title><author>Host</author><enclosure url="/episode.mp3" type="audio/mpeg"/><itunes:duration>12:34</itunes:duration></item></channel></rss>`, "audio", "https://example.com/episode.mp3", "", "Host"},
		{"mediaAtom", `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/"><title>Videos</title><icon>/icon.png</icon><entry><id>one</id><title>Video</title><author><name>Ada</name></author><link href="/story"/><content type="html">A summary</content><media:group><media:content url="/video.mp4" type="video/mp4"/><media:thumbnail url="/cover.jpg"/></media:group></entry></feed>`, "video", "https://example.com/video.mp4", "https://example.com/cover.jpg", "Ada"},
		{"photo", `<rss xmlns:media="http://search.yahoo.com/mrss/"><channel><title>Images</title><image><url>/icon.png</url></image><item><guid>one</guid><title>Photo</title><media:content url="/photo.jpg" type="image/jpeg"/></item></channel></rss>`, "image", "", "https://example.com/photo.jpg", ""},
		{"unsafe", `<rss><channel><title>Text</title><image><url>/icon.png</url></image><item><guid>one</guid><title>Text</title><description><![CDATA[<img src="javascript:alert(1)">Text]]></description><enclosure url="file:///private/data" type="audio/mpeg"/></item></channel></rss>`, "article", "", "", ""},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			http.DefaultTransport = feedTransport{fixture.xml}
			s := &DatabaseService{path: filepath.Join(t.TempDir(), "media.db")}
			if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
				t.Fatal(err)
			}
			defer s.ServiceShutdown()
			f, err := s.AddFeed("https://example.com/feed")
			if err != nil {
				t.Fatal(err)
			}
			articles, err := s.ListArticles(f.ID)
			if err != nil || len(articles) != 1 {
				t.Fatalf("articles %+v %v", articles, err)
			}
			a := articles[0]
			if a.MediaType != fixture.kind || a.MediaURL != fixture.media || a.ImageURL != fixture.image || a.Author != fixture.author {
				t.Fatalf("metadata %+v", a)
			}
			if fixture.name == "podcast" && a.Duration != "12:34" {
				t.Fatal("duration missing")
			}
			if fixture.name == "mediaAtom" && a.Summary != "A summary" {
				t.Fatalf("Atom content lost: %q", a.Summary)
			}
			feeds, err := s.ListFeeds()
			if err != nil || feeds[0].IconURL != "https://example.com/icon.png" {
				t.Fatalf("icon %+v %v", feeds, err)
			}
			snapshot, err := s.backupSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.RestoreBackup(string(data), true); err != nil {
				t.Fatal(err)
			}
			restored, err := s.Article(a.ID)
			if err != nil || restored.MediaType != a.MediaType || restored.MediaURL != a.MediaURL || restored.ImageURL != a.ImageURL || restored.Author != a.Author {
				t.Fatalf("backup metadata %+v %v", restored, err)
			}
		})
	}
}
