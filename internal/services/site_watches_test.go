package services

import (
	"encoding/json"
	"testing"
)

func TestWatchBaselineChangesAndPortableConfig(t *testing.T) {
	s := syncTestService(t)
	feed, err := s.CreateSiteWatch("Changelog", "https://example.com/changes#notes", "main", 15)
	if err != nil {
		t.Fatal(err)
	}
	for index, text := range []string{"First version", "First   version", "Second version", "First version"} {
		changed, err := s.SaveWatchSnapshot(feed.URL, text)
		if err != nil || changed != (index >= 2) {
			t.Fatal(index, changed, err)
		}
	}
	items, err := s.ListArticles(feed.ID)
	if err != nil || len(items) != 2 || items[0].CanonicalKey == items[1].CanonicalKey || items[0].URL != "" {
		t.Fatal(items, err)
	}
	if err = s.SetArticleRead(items[0].ID, true); err != nil {
		t.Fatal(err)
	}
	items, _ = s.ListArticles(feed.ID)
	if items[1].IsRead {
		t.Fatal("watch events shared reading state")
	}
	watches, err := s.ListSiteWatches()
	if err != nil || len(watches) != 1 || watches[0].Checked == "" {
		t.Fatal(watches, err)
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(b)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	b, err = restorePortable(portableBackup(b))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Feeds) != 1 || b.Feeds[0].WatchURL != "https://example.com/changes" || b.Feeds[0].WatchSelector != "main" || b.Feeds[0].WatchInterval != 15 {
		t.Fatal("lost configuration", b.Feeds)
	}
	second := syncTestService(t)
	if err = restoreBackupRecords(second.db, b); err != nil {
		t.Fatal(err)
	}
	watches, err = second.ListSiteWatches()
	if err != nil || len(watches) != 1 || watches[0].Checked != "" {
		t.Fatal(watches, err)
	}
	if _, err = second.AddFeed(feed.URL); err != nil {
		t.Fatal("manual feed refresh should not fetch virtual URL", err)
	}
	b.Feeds[0].WatchURL = "file:///private/test"
	data, _ = json.Marshal(b)
	if _, err = parseBackup(string(data)); err == nil {
		t.Fatal("invalid remote watch configuration accepted")
	}
}
func TestWatchValidation(t *testing.T) {
	s := syncTestService(t)
	for _, item := range []struct {
		url, selector string
		interval      int
	}{{"javascript:alert(1)", "main", 15}, {"https://user:secret@example.com", "main", 15}, {"https://example.com", "", 15}, {"https://example.com", "main", 1}} {
		if _, err := s.CreateSiteWatch("Bad", item.url, item.selector, item.interval); err == nil {
			t.Fatal("invalid watch accepted", item)
		}
	}
}
