package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestDeletingFeedsPreservesNotebookOnSurvivingCopies(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Copies</title><item><guid>one</guid><link>https://example.com/story</link><title>Story</title></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "delete.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	var feeds []Feed
	var ids []int64
	for _, url := range []string{"https://example.com/a", "https://example.com/b", "https://example.com/c", "https://example.com/d"} {
		f, err := s.AddFeed(url)
		if err != nil {
			t.Fatal(err)
		}
		feeds = append(feeds, f)
		articles, _ := s.ListArticles(f.ID)
		ids = append(ids, articles[0].ID)
	}
	if err := s.CreateCollection("Research"); err != nil {
		t.Fatal(err)
	}
	groups, _ := s.ListCollections(0)
	collection := groups[0].ID
	if err := s.SetArticleCollection(ids[0], collection, true); err != nil {
		t.Fatal(err)
	}
	if err := s.AddArticleNote(ids[0], "Quote A", "Note A"); err != nil {
		t.Fatal(err)
	}
	// Existing membership on the destination must not cause a primary-key collision.
	if _, err := s.db.Exec("INSERT INTO collection_articles(collection_id,article_id) VALUES(?,?)", collection, ids[1]); err != nil {
		t.Fatal(err)
	}
	if err := s.BulkEditFeeds([]int64{feeds[0].ID}, "", true); err != nil {
		t.Fatal(err)
	}
	notes, _ := s.ListArticleNotes(ids[1])
	if len(notes) != 1 || notes[0].ArticleID != ids[1] {
		t.Fatalf("single deletion lost note: %+v", notes)
	}
	groups, _ = s.ListCollections(ids[1])
	if !groups[0].Selected || groups[0].Count != 1 {
		t.Fatalf("single deletion lost grouping: %+v", groups)
	}
	if err := s.AddArticleNote(ids[2], "Quote C", "Note C"); err != nil {
		t.Fatal(err)
	}
	// B and C are both removed: transferring to another doomed copy would lose data.
	if err := s.BulkEditFeeds([]int64{feeds[1].ID, feeds[2].ID}, "", true); err != nil {
		t.Fatal(err)
	}
	notes, _ = s.ListArticleNotes(ids[3])
	if len(notes) != 2 {
		t.Fatalf("bulk deletion lost notes: %+v", notes)
	}
	for _, n := range notes {
		if n.ArticleID != ids[3] {
			t.Fatal("note belongs to removed article")
		}
	}
	groups, _ = s.ListCollections(ids[3])
	if !groups[0].Selected || groups[0].Count != 1 {
		t.Fatalf("bulk deletion lost grouping: %+v", groups)
	}
	if err := s.BulkEditFeeds([]int64{feeds[3].ID}, "", true); err != nil {
		t.Fatal(err)
	}
	notes, _ = s.ListArticleNotes(ids[3])
	if len(notes) != 0 {
		t.Fatal("orphan notes after final copy removal")
	}
}
