package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"path/filepath"
	"testing"
)

func TestFullLibrarySearch(t *testing.T) {
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "search.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/feed','Feed');INSERT INTO articles(feed_id,identity,title,url,summary,published) VALUES(1,'old','Old story','https://example.com/old','uniquepear','')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.Exec(`WITH RECURSIVE n(x) AS (VALUES(1) UNION ALL SELECT x+1 FROM n WHERE x<501) INSERT INTO articles(feed_id,identity,title,url,summary,published) SELECT 1,CAST(x AS TEXT),'New','','','' FROM n`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Library(0, nil, "all", "uniquepear", 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("full search %+v %v", got, err)
	}
	if err = s.SaveArticleContent(got[0].ID, "Cached uniqueorchard full text"); err != nil {
		t.Fatal(err)
	}
	got, err = s.Library(0, nil, "all", "uniqueorchard", 0)
	if err != nil || len(got) != 1 {
		t.Fatalf("content index %+v %v", got, err)
	}
	for _, query := range []string{`"`, `hello OR *`, `%`, `x' OR 1=1 --`} {
		if _, err = s.Library(0, nil, "all", query, 0); err != nil {
			t.Fatalf("literal query %q: %v", query, err)
		}
	}
	if s.fts {
		var available int
		if err = s.db.QueryRow("SELECT count(*) FROM articles_search WHERE articles_search MATCH 'uniqueorchard'").Scan(&available); err != nil || available != 1 {
			t.Fatalf("FTS5 %d %v", available, err)
		}
	}
	if err = s.BulkEditFeeds([]int64{1}, "", true); err != nil {
		t.Fatal(err)
	}
	got, err = s.Library(0, nil, "all", "uniqueorchard", 0)
	if err != nil || len(got) != 0 {
		t.Fatalf("cascade search %+v %v", got, err)
	}
}

func TestUnifiedSearchIncludesCanonicalNotesAndUpdates(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Source');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'one','A','https://example.com/a','','','same'),(2,1,'two','B','https://example.com/a','','','same')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(1, "remarkablequartz", "thoughtfulplanet"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"remarkablequartz", "thoughtfulplanet"} {
		items, err := s.LibraryView(0, nil, "all", q, 0, true)
		if err != nil || len(items) != 1 {
			t.Fatalf("notes search %q: %v %+v", q, err, items)
		}
	}
	notes, _ := s.ListArticleNotes(1)
	if err = s.UpdateArticleNote(notes[0].ID, "changednebula"); err != nil {
		t.Fatal(err)
	}
	old, _ := s.Library(0, nil, "all", "thoughtfulplanet", 0)
	if len(old) != 0 {
		t.Fatal("stale note index")
	}
	current, err := s.Library(0, nil, "all", "changednebula", 0)
	if err != nil || len(current) != 2 {
		t.Fatalf("updated notes %v %+v", err, current)
	}
	s.DeleteArticleNote(notes[0].ID)
	current, err = s.Library(0, nil, "all", "changednebula", 0)
	if err != nil || len(current) != 0 {
		t.Fatal("deleted note remains indexed")
	}
}

func TestUnifiedNoteSearchKeepsEmptyCanonicalArticlesSeparate(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Source');
 INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES
 (1,1,'owner','First unrelated article','https://example.com/first','','',''),
 (2,1,'other','Second unrelated article','https://example.com/second','','','')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(1, "exclusivequartz", "exclusivenebula"); err != nil {
		t.Fatal(err)
	}
	available := s.fts
	defer func() { s.fts = available }()
	for _, mode := range []struct {
		name string
		fts  bool
	}{{"fts", true}, {"fallback", false}} {
		t.Run(mode.name, func(t *testing.T) {
			if mode.fts && !available {
				t.Skip("FTS5 unavailable in this build")
			}
			s.fts = mode.fts
			for _, query := range []string{"exclusivequartz", "exclusivenebula"} {
				for _, deduplicate := range []bool{false, true} {
					items, err := s.LibraryView(0, nil, "all", query, 0, deduplicate)
					if err != nil || len(items) != 1 || items[0].ID != 1 {
						t.Fatalf("query %q, deduplicate %v: got %+v %v; want only note owner", query, deduplicate, items, err)
					}
				}
			}
		})
	}
}
