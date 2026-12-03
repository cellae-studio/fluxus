package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotebookCollectionsNotesAndBackup(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Stories</title><item><guid>one</guid><link>https://example.com/story</link><title>One</title></item><item><guid>two</guid><link>https://example.com/another</link><title>Two</title></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "notebook.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	articles, _ := s.ListArticles(f.ID)
	id := articles[0].ID
	for _, name := range []string{"Work", "Research"} {
		if err = s.CreateCollection(name); err != nil {
			t.Fatal(err)
		}
	}
	groups, _ := s.ListCollections(id)
	first, second := groups[0].ID, groups[1].ID
	for _, c := range groups {
		if err = s.SetArticleCollection(id, c.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.AddArticleNote(id, "A selected quote", "My thought"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed("https://example.com/other"); err != nil {
		t.Fatal(err)
	}
	copies, _ := s.ListArticles(0)
	copyID := int64(0)
	for _, a := range copies {
		if a.CanonicalKey == articles[0].CanonicalKey && a.ID != id {
			copyID = a.ID
		}
	}
	notes, err := s.ListArticleNotes(copyID)
	if err != nil || len(notes) != 1 || notes[0].Quote != "A selected quote" {
		t.Fatalf("notes %+v %v", notes, err)
	}
	groups, _ = s.ListCollections(copyID)
	if !groups[0].Selected || groups[0].Count != 1 {
		t.Fatalf("membership %+v", groups)
	}
	if err = s.UpdateArticleNote(notes[0].ID, "Updated"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleCollection(copyID, first, true); err != nil {
		t.Fatal(err)
	}
	filtered, err := s.LibraryCollection(0, nil, "all", "", 0, true, "all", first)
	if err != nil || len(filtered) != 1 {
		t.Fatalf("filtered %+v %v", filtered, err)
	}
	if err = s.SaveView(SavedView{Name: "Research view", Mode: "all", Kind: "all", CollectionID: first}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(snapshot)
	info, err := s.PreviewBackup(string(data))
	if err != nil || info.Collections != 2 || info.Notes != 1 {
		t.Fatalf("backup %+v %v", info, err)
	}
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	notes, _ = s.ListArticleNotes(id)
	if len(notes) != 1 || notes[0].Text != "Updated" {
		t.Fatal("notes lost in restore")
	}
	if err = s.MarkCollectionRead(first); err != nil {
		t.Fatal(err)
	}
	filtered, _ = s.LibraryCollection(0, nil, "unread", "", 0, true, "all", first)
	if len(filtered) != 0 {
		t.Fatal("collection did not mark copies read")
	}
	if err = s.SetArticleCollection(id, second, false); err != nil {
		t.Fatal(err)
	}
	filtered, _ = s.LibraryCollection(0, nil, "all", "", 0, true, "all", second)
	if len(filtered) != 0 {
		t.Fatal("membership not removed")
	}
	if err = s.DeleteCollection(first); err != nil {
		t.Fatal(err)
	}
	views, _ := s.ListSavedViews()
	if views[0].CollectionID != 0 {
		t.Fatal("saved view references deleted collection")
	}
	notes, _ = s.ListArticleNotes(id)
	if len(notes) != 1 {
		t.Fatal("deleting collection removed notes")
	}
	if a, err := s.Article(id); err != nil || a.ID != id {
		t.Fatal("deleting collection removed article")
	}
	if err = s.DeleteArticleNote(notes[0].ID); err != nil {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(id, "", ""); err == nil {
		t.Fatal("empty note accepted")
	}
	if err = s.AddArticleNote(id, strings.Repeat("x", 2001), ""); err == nil {
		t.Fatal("oversized quote accepted")
	}
	if err = s.SetArticleCollection(999, second, true); err == nil {
		t.Fatal("missing article accepted")
	}
	snapshot.Notes[0].ArticleID = 99999
	bad, _ := json.Marshal(snapshot)
	if err = s.RestoreBackup(string(bad), true); err == nil {
		t.Fatal("invalid note backup accepted")
	}
	groups, _ = s.ListCollections(0)
	if len(groups) != 1 {
		t.Fatal("invalid restore changed library")
	}
}
func TestNotebookFilterBeforePagination(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	// The collection contains an older story beyond the first page of the library.
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>old</guid><title>Old</title></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "paging.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListArticles(f.ID)
	id := items[0].ID
	s.CreateCollection("Keep")
	groups, _ := s.ListCollections(0)
	s.SetArticleCollection(id, groups[0].ID, true)
	for i := 0; i < 105; i++ {
		if _, err = s.db.Exec("INSERT INTO articles(feed_id,identity,title,url,summary,published) VALUES(?,?,?,'','','')", f.ID, i, "New"); err != nil {
			t.Fatal(err)
		}
	}
	result, err := s.LibraryCollection(0, nil, "all", "", 0, true, "all", groups[0].ID)
	if err != nil || len(result) != 1 || result[0].ID != id {
		t.Fatalf("paging %+v %v", result, err)
	}
}
