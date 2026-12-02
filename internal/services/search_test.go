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
