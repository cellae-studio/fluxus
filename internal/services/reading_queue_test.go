package services

import (
	"context"
	"encoding/json"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/http"
	"path/filepath"
	"testing"
)

func TestDurableQueueOrderingCopiesAndBackup(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>a</guid><title>A</title><link>https://example.com/a</link></item><item><guid>b</guid><title>B</title><link>https://example.com/b</link></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "queue.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := s.ListArticles(f.ID)
	for _, a := range items {
		if err = s.EnqueueArticle(a.ID); err != nil {
			t.Fatal(err)
		}
	}
	s.EnqueueArticle(items[0].ID)
	queue, _ := s.ListReadingQueue()
	if len(queue) != 2 {
		t.Fatal("duplicates in queue")
	}
	if err = s.ReorderReadingQueue([]string{queue[1].CanonicalKey, queue[0].CanonicalKey}); err != nil {
		t.Fatal(err)
	}
	queue, _ = s.ListReadingQueue()
	if queue[0].ID != items[1].ID {
		t.Fatal("order lost")
	}
	if err = s.ReorderReadingQueue([]string{queue[0].CanonicalKey, queue[0].CanonicalKey}); err == nil {
		t.Fatal("duplicate reorder accepted")
	}
	s.SaveReadingPosition(queue[0].ID, .4)
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(snapshot)
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	queue, _ = s.ListReadingQueue()
	if len(queue) != 2 || queue[0].Progress != .4 {
		t.Fatal("queue or progress lost")
	}
	if _, err = s.AddFeed("https://example.com/copy"); err != nil {
		t.Fatal(err)
	}
	if err = s.BulkEditFeeds([]int64{f.ID}, "", true); err != nil {
		t.Fatal(err)
	}
	queue, _ = s.ListReadingQueue()
	if len(queue) != 2 {
		t.Fatal("queue lost surviving copies")
	}
	if err = s.RemoveQueuedArticle(queue[0].CanonicalKey); err != nil {
		t.Fatal(err)
	}
	queue, _ = s.ListReadingQueue()
	if len(queue) != 1 {
		t.Fatal("remove failed")
	}
	snapshot.ReadingQueue = []string{"missing"}
	bad, _ := json.Marshal(snapshot)
	if _, err = s.PreviewBackup(string(bad)); err == nil {
		t.Fatal("orphan queue accepted")
	}
}

func TestQueueFollowsStableGUIDURLChanges(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	for _, fixture := range []struct {
		name               string
		copy, targetQueued bool
	}{{"move", false, false}, {"retain copy", true, false}, {"existing target", false, true}, {"copy and target", true, true}} {
		t.Run(fixture.name, func(t *testing.T) {
			s := &DatabaseService{path: filepath.Join(t.TempDir(), "changed-url.db")}
			if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
				t.Fatal(err)
			}
			defer s.ServiceShutdown()
			tail := `<item><guid>b</guid><title>B</title><link>https://example.com/b</link></item>`
			if fixture.targetQueued {
				tail += `<item><guid>c</guid><title>C</title><link>https://example.com/new</link></item>`
			}
			feedXML := func(link string) string {
				return `<rss><channel><title>Feed</title><item><guid>a</guid><title>A</title><link>` + link + `</link></item>` + tail + `</channel></rss>`
			}
			http.DefaultTransport = feedTransport{feedXML("https://example.com/a")}
			feed, err := s.AddFeed("https://example.com/rss")
			if err != nil {
				t.Fatal(err)
			}
			items, err := s.ListArticles(feed.ID)
			if err != nil {
				t.Fatal(err)
			}
			byURL := map[string]Article{}
			for _, article := range items {
				byURL[article.URL] = article
			}
			for _, link := range []string{"https://example.com/a", "https://example.com/b", "https://example.com/new"} {
				if article, ok := byURL[link]; ok {
					if err = s.EnqueueArticle(article.ID); err != nil {
						t.Fatal(err)
					}
				}
			}
			if fixture.copy {
				if _, err = s.AddFeed("https://example.com/copy"); err != nil {
					t.Fatal(err)
				}
			}
			http.DefaultTransport = feedTransport{feedXML("https://example.com/new")}
			for i := 0; i < 2; i++ {
				if _, err = s.AddFeed(feed.URL); err != nil {
					t.Fatal(err)
				}
			}
			expected := []string{"https://example.com/new", "https://example.com/b"}
			if fixture.copy {
				expected = []string{"https://example.com/a", "https://example.com/b", "https://example.com/new"}
			} else if fixture.targetQueued {
				expected = []string{"https://example.com/b", "https://example.com/new"}
			}
			verify := func() {
				t.Helper()
				queue, err := s.ListReadingQueue()
				if err != nil || len(queue) != len(expected) {
					t.Fatalf("queue %+v %v", queue, err)
				}
				for i, article := range queue {
					if article.CanonicalKey != expected[i] {
						t.Fatalf("position %d: got %q want %q", i, article.CanonicalKey, expected[i])
					}
				}
			}
			verify()
			snapshot, err := s.backupSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.RestoreBackup(string(data), true); err != nil {
				t.Fatalf("self backup failed after URL change: %v", err)
			}
			verify()
		})
	}
}

func TestQueueAtCapacityAllowsExistingStory(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = feedTransport{`<rss><channel><title>Feed</title><item><guid>a</guid><title>A</title><link>https://example.com/a</link></item><item><guid>b</guid><title>B</title><link>https://example.com/b</link></item></channel></rss>`}
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "capacity.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.ListArticles(f.ID)
	if err != nil || len(items) != 2 {
		t.Fatalf("articles %+v %v", items, err)
	}
	if err = s.EnqueueArticle(items[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec(`WITH RECURSIVE positions(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM positions WHERE n<4999) INSERT INTO reading_queue(canonical_key,position) SELECT 'filler:'||n,n FROM positions`); err != nil {
		t.Fatal(err)
	}
	if err = s.EnqueueArticle(items[0].ID); err != nil {
		t.Fatalf("existing queued article rejected at capacity: %v", err)
	}
	if err = s.EnqueueArticle(items[1].ID); err == nil {
		t.Fatal("new story accepted beyond capacity")
	}
}

func TestFullQueueURLChangeKeepsValidOrderAndBackup(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	for _, keepCopy := range []bool{false, true} {
		name := "replace key"
		if keepCopy {
			name = "retain surviving copy"
		}
		t.Run(name, func(t *testing.T) {
			s := &DatabaseService{path: filepath.Join(t.TempDir(), "full-refresh.db")}
			if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
				t.Fatal(err)
			}
			defer s.ServiceShutdown()
			xml := func(link string) string {
				return `<rss><channel><title>Feed</title><item><guid>a</guid><title>A</title><link>` + link + `</link></item></channel></rss>`
			}
			http.DefaultTransport = feedTransport{xml("https://example.com/old")}
			f, err := s.AddFeed("https://example.com/rss")
			if err != nil {
				t.Fatal(err)
			}
			items, err := s.ListArticles(f.ID)
			if err != nil || len(items) != 1 {
				t.Fatalf("articles %+v %v", items, err)
			}
			if err = s.EnqueueArticle(items[0].ID); err != nil {
				t.Fatal(err)
			}
			if keepCopy {
				if _, err = s.AddFeed("https://example.com/copy"); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.db.Exec(`WITH RECURSIVE positions(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM positions WHERE n<4999)
 INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key) SELECT ?,'filler:'||n,'Filler '||n,'https://example.com/filler/'||n,'','','https://example.com/filler/'||n FROM positions`, f.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`INSERT INTO reading_queue(canonical_key,position) SELECT canonical_key,CAST(substr(identity,8) AS INTEGER) FROM articles WHERE feed_id=? AND identity LIKE 'filler:%'`, f.ID); err != nil {
				t.Fatal(err)
			}
			http.DefaultTransport = feedTransport{xml("https://example.com/new")}
			if _, err = s.AddFeed(f.URL); err != nil {
				t.Fatal(err)
			}
			keys, err := queueKeys(s.db)
			if err != nil || len(keys) != 5000 {
				t.Fatalf("queue size %d: %v", len(keys), err)
			}
			want := "https://example.com/new"
			if keepCopy {
				want = "https://example.com/old"
			}
			if keys[0] != want {
				t.Fatalf("first key %q, want %q", keys[0], want)
			}
			for left, right := 0, len(keys)-1; left < right; left, right = left+1, right-1 {
				keys[left], keys[right] = keys[right], keys[left]
			}
			if err = s.ReorderReadingQueue(keys); err != nil {
				t.Fatalf("full queue reorder: %v", err)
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
				t.Fatalf("self backup after full queue URL change: %v", err)
			}
			restored, err := queueKeys(s.db)
			if err != nil || len(restored) != len(keys) {
				t.Fatalf("restored queue size %d: %v", len(restored), err)
			}
			for i, key := range keys {
				if restored[i] != key {
					t.Fatalf("restored queue order differs at %d", i)
				}
			}
		})
	}
}
