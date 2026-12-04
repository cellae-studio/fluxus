package services

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"testing"
)

func TestPodcastProgressCanonicalBackupAndSync(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key,media_type,media_url) VALUES(1,1,'one','Episode','https://example.com/episode','','','https://example.com/episode','audio','https://example.com/audio.mp3'),(2,2,'two','Episode copy','https://example.com/episode','','','https://example.com/episode','audio','https://example.com/audio.mp3')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SavePodcastPosition(1, 42, 120, 1.5); err != nil {
		t.Fatal(err)
	}
	p, err := s.PodcastPosition(2)
	if err != nil || p.Position != 42 || p.Speed != 1.5 {
		t.Fatalf("shared progress %+v %v", p, err)
	}
	for _, values := range [][3]float64{{math.NaN(), 120, 1}, {1, math.Inf(1), 1}, {5, 120, 10}, {121, 120, 1}, {-1, 120, 1}} {
		if err = s.SavePodcastPosition(1, values[0], values[1], values[2]); err == nil {
			t.Fatalf("invalid position accepted %+v", values)
		}
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(b)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	restored, err := restorePortable(portableBackup(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Podcasts) != 1 || restored.Podcasts[0].Position != 42 || restored.Podcasts[0].Speed != 1.5 {
		t.Fatalf("sync progress lost %+v", restored.Podcasts)
	}
	if err = restoreBackupRecords(s.db, restored); err != nil {
		t.Fatal(err)
	}
	p, err = s.PodcastPosition(restored.Articles[0].ID)
	if err != nil || p.Position != 42 {
		t.Fatalf("restore progress %+v %v", p, err)
	}
}

func TestPodcastProgressSynchronizesBetweenDevices(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = &syncTransport{}
	first, second := syncTestService(t), syncTestService(t)
	_, err := first.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Audio');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key,media_type,media_url) VALUES(1,1,'one','Episode','https://example.com/episode','','','https://example.com/episode','audio','https://example.com/audio.mp3')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = first.SavePodcastPosition(1, 20, 120, 1.25); err != nil {
		t.Fatal(err)
	}
	options := SyncOptions{URL: "https://sync.example.com/podcast.json"}
	for _, service := range []*DatabaseService{first, second} {
		if _, err = service.SyncLibrary(options); err != nil {
			t.Fatal(err)
		}
	}
	articles, _ := second.ListArticles(0)
	p, err := second.PodcastPosition(articles[0].ID)
	if err != nil || p.Position != 20 || p.Speed != 1.25 {
		t.Fatalf("initial playback sync %+v %v", p, err)
	}
	if err = second.SavePodcastPosition(articles[0].ID, 60, 120, 1.5); err != nil {
		t.Fatal(err)
	}
	for _, service := range []*DatabaseService{second, first} {
		if _, err = service.SyncLibrary(options); err != nil {
			t.Fatal(err)
		}
	}
	articles, _ = first.ListArticles(0)
	p, err = first.PodcastPosition(articles[0].ID)
	if err != nil || p.Position != 60 || p.Speed != 1.5 {
		t.Fatalf("updated playback sync %+v %v", p, err)
	}
	tx, err := first.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	newKey := "https://example.com/renamed"
	if _, err = tx.Exec("UPDATE articles SET url=?,canonical_key=? WHERE id=?", newKey, newKey, articles[0].ID); err != nil {
		t.Fatal(err)
	}
	if err = reconcilePodcastKey(context.Background(), tx, p.CanonicalKey, newKey); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	p, err = first.PodcastPosition(articles[0].ID)
	if err != nil || p.Position != 60 {
		t.Fatalf("GUID URL change lost progress %+v %v", p, err)
	}
}

func TestPodcastBackupExcludesProgressAfterFeedLosesAudio(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Podcast</title><item><guid>episode</guid><title>Episode</title><link>https://example.com/episode</link><enclosure url="https://example.com/audio.mp3" type="audio/mpeg"/></item></channel></rss>`}
	s := syncTestService(t)
	feed, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	episodes, err := s.ListArticles(feed.ID)
	if err != nil || len(episodes) != 1 {
		t.Fatalf("episodes %+v %v", episodes, err)
	}
	if err = s.SavePodcastPosition(episodes[0].ID, 42, 120, 1.5); err != nil {
		t.Fatal(err)
	}
	http.DefaultTransport = feedTransport{`<rss><channel><title>Podcast</title><item><guid>episode</guid><title>Episode transcript</title><link>https://example.com/episode</link></item></channel></rss>`}
	if _, err = s.AddFeed(feed.URL); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Podcasts) != 0 {
		t.Fatalf("obsolete audio position exported: %+v", snapshot.Podcasts)
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatalf("own backup rejected after enclosure removal: %v", err)
	}
	server := &syncTransport{}
	http.DefaultTransport = server
	if _, err = s.SyncLibrary(SyncOptions{URL: "https://sync.example.com/removed-audio.json"}); err != nil {
		t.Fatalf("sync failed after enclosure removal: %v", err)
	}
	document, err := readSyncDocument(server.data)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restorePortable(document)
	if err != nil || len(restored.Podcasts) != 0 {
		t.Fatalf("obsolete playback state synced: %+v %v", restored.Podcasts, err)
	}
}
