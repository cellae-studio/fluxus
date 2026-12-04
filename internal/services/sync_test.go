package services

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

type syncTransport struct {
	data        []byte
	revision    int
	conflict    bool
	unsafeWrite bool
}

func (t *syncTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "sync.example.com" {
		return feedTransport{`<rss><channel><title>Sources</title><item><guid>one</guid><title>Shared story</title><link>https://example.com/story</link></item></channel></rss>`}.RoundTrip(request)
	}
	status := 200
	header := http.Header{}
	body := string(t.data)
	etag := fmt.Sprintf("\"v%d\"", t.revision)
	if request.Method == "GET" {
		if len(t.data) == 0 {
			status = 404
		} else {
			header.Set("ETag", etag)
		}
	} else if request.Method == "PUT" {
		if t.conflict {
			status = 412
		} else if len(t.data) == 0 && request.Header.Get("If-None-Match") == "*" || len(t.data) > 0 && request.Header.Get("If-Match") == etag {
			data, err := io.ReadAll(request.Body)
			if err != nil {
				return nil, err
			}
			t.data = data
			t.revision++
			status = 201
		} else {
			t.unsafeWrite = true
			status = 412
		}
	} else {
		status = 405
	}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
}
func syncTestService(t *testing.T) *DatabaseService {
	t.Helper()
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "sync.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.ServiceShutdown() })
	return s
}
func TestWebDAVThreeWaySyncAndConditionalWrites(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	server := &syncTransport{}
	http.DefaultTransport = server
	first, second := syncTestService(t), syncTestService(t)
	feed, err := first.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	items, _ := first.ListArticles(feed.ID)
	id := items[0].ID
	first.SetArticleRead(id, true)
	first.SetArticleSaved(id, true)
	first.CreateCollection("Research")
	groups, _ := first.ListCollections(id)
	first.SetArticleCollection(id, groups[0].ID, true)
	first.AddArticleNote(id, "A quote", "A note")
	first.EnqueueArticle(id)
	options := SyncOptions{URL: "https://sync.example.com/fluxus.json"}
	if _, err = first.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = second.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	copies, _ := second.ListArticles(0)
	if len(copies) != 1 || !copies[0].Saved || !copies[0].IsRead {
		t.Fatalf("first merge %+v", copies)
	}
	notes, _ := second.ListArticleNotes(copies[0].ID)
	if len(notes) != 1 {
		t.Fatal("notes missing")
	}
	queue, _ := second.ListReadingQueue()
	if len(queue) != 1 {
		t.Fatal("queue missing")
	}
	second.SetArticleRead(copies[0].ID, false)
	second.SetArticleSaved(copies[0].ID, false)
	if _, err = second.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = first.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	copies, _ = first.ListArticles(0)
	if copies[0].IsRead || copies[0].Saved {
		t.Fatal("unread/unsave did not propagate")
	}
	// Independent field changes merge without losing progress or read state.
	first.SetArticleRead(copies[0].ID, true)
	other, _ := second.ListArticles(0)
	second.SaveReadingPosition(other[0].ID, .7)
	if _, err = second.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = first.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	copies, _ = first.ListArticles(0)
	if !copies[0].IsRead || copies[0].Progress != .7 {
		t.Fatalf("field merge %+v", copies[0])
	}
	notes, _ = first.ListArticleNotes(copies[0].ID)
	first.DeleteArticleNote(notes[0].ID)
	if _, err = first.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = second.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	other, _ = second.ListArticles(0)
	notes, _ = second.ListArticleNotes(other[0].ID)
	if len(notes) != 0 {
		t.Fatal("note deletion did not propagate")
	}
	before, _ := second.backupSnapshot()
	beforeData, _ := json.Marshal(portableBackup(before))
	server.conflict = true
	if _, err = second.SyncLibrary(options); err == nil {
		t.Fatal("conflicting server write accepted")
	}
	after, _ := second.backupSnapshot()
	afterData, _ := json.Marshal(portableBackup(after))
	if string(beforeData) != string(afterData) {
		t.Fatal("failed sync changed local library")
	}
	if server.unsafeWrite {
		t.Fatal("unconditional write attempted")
	}
	if _, err = first.SyncLibrary(SyncOptions{URL: "http://sync.example.com/file"}); err == nil {
		t.Fatal("insecure sync accepted")
	}
}
func TestSyncPortableCanonicalCopiesAndNotes(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = &syncTransport{}
	s := syncTestService(t)
	f, _ := s.AddFeed("https://example.com/a")
	s.AddFeed("https://example.com/b")
	items, _ := s.ListArticles(f.ID)
	s.SetArticleRead(items[0].ID, true)
	s.AddArticleNote(items[0].ID, "Quote", "Note")
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	doc := portableBackup(b)
	restored, err := restorePortable(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Articles) != 2 || len(restored.Notes) != 1 {
		t.Fatal("portable copies lost")
	}
	for _, article := range restored.Articles {
		if !article.IsRead {
			t.Fatal("canonical state diverged")
		}
	}
}

func TestSyncConcurrentNoteEditsAndDeletion(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	for _, scenario := range []string{"concurrent edits", "local edit remote delete", "local delete remote edit"} {
		t.Run(scenario, func(t *testing.T) {
			server := &syncTransport{}
			http.DefaultTransport = server
			local, remote := syncTestService(t), syncTestService(t)
			feed, err := local.AddFeed("https://example.com/rss")
			if err != nil {
				t.Fatal(err)
			}
			articles, err := local.ListArticles(feed.ID)
			if err != nil || len(articles) != 1 {
				t.Fatal(err)
			}
			if err = local.AddArticleNote(articles[0].ID, "Quote", "Original"); err != nil {
				t.Fatal(err)
			}
			options := SyncOptions{URL: "https://sync.example.com/notes.json"}
			for _, s := range []*DatabaseService{local, remote} {
				if _, err = s.SyncLibrary(options); err != nil {
					t.Fatal(err)
				}
			}
			notes := func(s *DatabaseService) []ArticleNote {
				t.Helper()
				items, err := s.ListArticles(0)
				if err != nil || len(items) != 1 {
					t.Fatalf("articles: %+v %v", items, err)
				}
				notes, err := s.ListArticleNotes(items[0].ID)
				if err != nil {
					t.Fatal(err)
				}
				return notes
			}
			localNote, remoteNote := notes(local)[0], notes(remote)[0]
			if localNote.UID == "" || localNote.UID != remoteNote.UID {
				t.Fatal("note identity changed on initial sync")
			}
			want := "Local edit"
			if scenario == "local delete remote edit" {
				err = local.DeleteArticleNote(localNote.ID)
				want = "Remote edit"
			} else {
				err = local.UpdateArticleNote(localNote.ID, "Local edit")
			}
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "local edit remote delete" {
				err = remote.DeleteArticleNote(remoteNote.ID)
			} else {
				err = remote.UpdateArticleNote(remoteNote.ID, "Remote edit")
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = remote.SyncLibrary(options); err != nil {
				t.Fatal(err)
			}
			result, err := local.SyncLibrary(options)
			if err != nil {
				t.Fatal(err)
			}
			merged := notes(local)
			if len(merged) != 1 || merged[0].Text != want || merged[0].UID != localNote.UID || result.Conflicts == 0 {
				t.Fatalf("merged notes %+v result %+v", merged, result)
			}
			if _, err = remote.SyncLibrary(options); err != nil {
				t.Fatal(err)
			}
			merged = notes(remote)
			if len(merged) != 1 || merged[0].Text != want || merged[0].UID != localNote.UID {
				t.Fatalf("did not converge: %+v", merged)
			}
		})
	}
}

func TestSyncNoteIdentitySurvivesCanonicalRepresentative(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = &syncTransport{}
	s := syncTestService(t)
	f, err := s.AddFeed("https://example.com/first")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddFeed("https://example.com/second"); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListArticles(f.ID)
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(items[0].ID, "Quote", "Original"); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	before := portableBackup(snapshot)
	var noteKey, representative string
	for key, record := range before.Records {
		if strings.HasPrefix(key, "note:") {
			noteKey = key
			representative = textField(record, "_article")
		}
	}
	feedURL := textField(before.Records[representative], "_feed")
	feeds, err := s.ListFeeds()
	if err != nil {
		t.Fatal(err)
	}
	for _, feed := range feeds {
		if feed.URL == feedURL {
			if err = s.BulkEditFeeds([]int64{feed.ID}, "", true); err != nil {
				t.Fatal(err)
			}
		}
	}
	items, err = s.ListArticles(0)
	if err != nil || len(items) != 1 {
		t.Fatalf("survivor: %+v %v", items, err)
	}
	notes, err := s.ListArticleNotes(items[0].ID)
	if err != nil || len(notes) != 1 {
		t.Fatalf("notes: %+v %v", notes, err)
	}
	if err = s.UpdateArticleNote(notes[0].ID, "Edited after transfer"); err != nil {
		t.Fatal(err)
	}
	snapshot, err = s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	after := portableBackup(snapshot)
	if after.Records[noteKey] == nil || textField(after.Records[noteKey], "text") != "Edited after transfer" || textField(after.Records[noteKey], "_article") == representative {
		t.Fatal("note key changed with content or canonical representative")
	}
	// A legacy backup with no UID remains readable, then keeps the assigned UID.
	for i := range snapshot.Notes {
		snapshot.Notes[i].UID = ""
	}
	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.RestoreBackup(string(data), true); err != nil {
		t.Fatal(err)
	}
	restored, err := s.backupSnapshot()
	if err != nil || len(restored.Notes) != 1 || !validNoteUID(restored.Notes[0].UID) {
		t.Fatalf("legacy notes %+v %v", restored.Notes, err)
	}
	uid := restored.Notes[0].UID
	if err = s.UpdateArticleNote(restored.Notes[0].ID, "Next edit"); err != nil {
		t.Fatal(err)
	}
	restored, err = s.backupSnapshot()
	if err != nil || restored.Notes[0].UID != uid {
		t.Fatal("legacy identity changed after edit", err)
	}
}

func TestSyncRejectsOrphanRemoteReferencesWithoutMutation(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	server := &syncTransport{}
	http.DefaultTransport = server
	s := syncTestService(t)
	f, err := s.AddFeed("https://example.com/rss")
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.ListArticles(f.ID)
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(items[0].ID, "Quote", "Note"); err != nil {
		t.Fatal(err)
	}
	if err = s.CreateCollection("Research"); err != nil {
		t.Fatal(err)
	}
	groups, err := s.ListCollections(0)
	if err != nil || len(groups) != 1 {
		t.Fatal(err)
	}
	if err = s.SetArticleCollection(items[0].ID, groups[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if err = s.EnqueueArticle(items[0].ID); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveView(SavedView{Name: "View", FeedID: f.ID, CollectionID: groups[0].ID, Mode: "all", Kind: "all"}); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveNotificationRule(NotificationRule{Name: "Alert", FeedID: f.ID, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err = s.SaveAutomationRule(AutomationRule{Name: "Group", Keyword: "story", Field: "title", Action: "collection", CollectionID: groups[0].ID, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	snapshot, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	original := portableBackup(snapshot)
	var article string
	for key := range original.Records {
		if strings.HasPrefix(key, "article:") {
			article = key
		}
	}
	original.Records[syncKey("hidden", article)] = recordOf(map[string]string{"_article": article})
	for _, fixture := range []struct{ kind, field, value string }{{"article", "_feed", "https://missing.example/rss"}, {"article", "_state", "state:missing"}, {"note", "_article", "article:missing"}, {"membership", "_article", "article:missing"}, {"membership", "_collection", "collection:missing"}, {"hidden", "_article", "article:missing"}, {"view", "_feed", "https://missing.example/rss"}, {"view", "_collection", "collection:missing"}, {"notification", "_feed", "https://missing.example/rss"}, {"automation", "_collection", "collection:missing"}, {"queue", "items", "article:missing"}} {
		t.Run(fixture.kind+fixture.field, func(t *testing.T) {
			data, _ := json.Marshal(original)
			var broken syncDocument
			if err := json.Unmarshal(data, &broken); err != nil {
				t.Fatal(err)
			}
			for key, record := range broken.Records {
				if strings.HasPrefix(key, fixture.kind+":") {
					if fixture.field == "items" {
						putField(record, fixture.field, []string{fixture.value})
					} else {
						putField(record, fixture.field, fixture.value)
					}
					break
				}
			}
			server.data, _ = json.Marshal(broken)
			server.revision = 7
			remoteBefore := string(server.data)
			before, err := s.backupSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			localBefore, _ := json.Marshal(portableBackup(before))
			if _, err = s.SyncLibrary(SyncOptions{URL: "https://sync.example.com/broken.json"}); err == nil {
				t.Fatal("orphan remote reference accepted")
			}
			after, err := s.backupSnapshot()
			if err != nil {
				t.Fatal(err)
			}
			localAfter, _ := json.Marshal(portableBackup(after))
			if string(server.data) != remoteBefore || server.revision != 7 || string(localBefore) != string(localAfter) {
				t.Fatal("malformed remote changed local or remote library")
			}
		})
	}
	// References left dangling by a legitimate merged deletion are still pruned.
	local := syncDocument{Version: 1, Records: map[string]syncRecord{"queue:default": recordOf(map[string]any{"items": []string{}})}}
	remoteData, _ := json.Marshal(original)
	var remote syncDocument
	json.Unmarshal(remoteData, &remote)
	for key, record := range remote.Records {
		if strings.HasPrefix(key, "note:") {
			putField(record, "text", "Concurrent edit")
		}
	}
	merged, _ := mergeSync(original, local, remote)
	candidate, err := restorePortable(merged)
	if err != nil || len(candidate.Articles) != 0 || len(candidate.Notes) != 0 || len(candidate.ReadingQueue) != 0 {
		t.Fatalf("merged deletion pruning failed %+v %v", candidate, err)
	}
}

func TestStrongSyncETagGrammar(t *testing.T) {
	for _, tag := range []string{`"v1"`, `""`, `"a,b"`, `"back\slash"`, "\"\x80\""} {
		if !strongSyncETag(tag) {
			t.Fatalf("valid ETag rejected: %q", tag)
		}
	}
	for _, tag := range []string{"", `W/"v1"`, `"v1", "v2"`, "\"line\nbreak\"", "\"space here\"", "\"\x7f\"", `"`} {
		if strongSyncETag(tag) {
			t.Fatalf("invalid ETag accepted: %q", tag)
		}
	}
}

func TestSyncRepresentativeDeletionDoesNotResurrectMembershipOrHidden(t *testing.T) {
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	server := &syncTransport{}
	http.DefaultTransport = server
	local, remote := syncTestService(t), syncTestService(t)
	first, err := local.AddFeed("https://example.com/first")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = local.AddFeed("https://example.com/second"); err != nil {
		t.Fatal(err)
	}
	if _, err = local.db.Exec("UPDATE articles SET url=?", "https://www.example.com/story?utm_source=feed"); err != nil {
		t.Fatal(err)
	}
	items, err := local.ListArticles(first.ID)
	if err != nil || len(items) != 1 {
		t.Fatal(err)
	}
	if err = local.CreateCollection("Research"); err != nil {
		t.Fatal(err)
	}
	groups, err := local.ListCollections(0)
	if err != nil || len(groups) != 1 {
		t.Fatal(err)
	}
	if err = local.SetArticleCollection(items[0].ID, groups[0].ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = local.db.Exec("INSERT INTO article_visibility(canonical_key,hidden) VALUES(?,1)", items[0].CanonicalKey); err != nil {
		t.Fatal(err)
	}
	options := SyncOptions{URL: "https://sync.example.com/representative.json"}
	for _, s := range []*DatabaseService{local, remote} {
		if _, err = s.SyncLibrary(options); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := local.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	baseline := portableBackup(snapshot)
	var representative string
	for key, record := range baseline.Records {
		if strings.HasPrefix(key, "membership:") {
			representative = textField(record, "_article")
		}
		if strings.HasPrefix(key, "hidden:") && textField(record, "_canonical") != "https://example.com/story" {
			t.Fatal("hidden payload did not normalize its canonical URL")
		}
	}
	address := textField(baseline.Records[representative], "_feed")
	for _, feed := range snapshot.Feeds {
		if feed.URL == address {
			if err = local.BulkEditFeeds([]int64{feed.ID}, "", true); err != nil {
				t.Fatal(err)
			}
		}
	}
	snapshot, err = remote.backupSnapshot()
	if err != nil || len(snapshot.Articles) != 2 || len(snapshot.Collections) != 1 {
		t.Fatalf("remote backup %+v %v", snapshot, err)
	}
	if err = remote.SetArticleCollection(snapshot.Articles[0].ID, snapshot.Collections[0].ID, false); err != nil {
		t.Fatal(err)
	}
	if err = remote.RestoreHiddenArticle(snapshot.Articles[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err = remote.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = local.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	if _, err = remote.SyncLibrary(options); err != nil {
		t.Fatal(err)
	}
	for _, s := range []*DatabaseService{local, remote} {
		snapshot, err = s.backupSnapshot()
		if err != nil {
			t.Fatal(err)
		}
		if len(snapshot.Articles) != 1 || len(snapshot.CollectionArticles) != 0 || len(snapshot.Hidden) != 0 {
			t.Fatalf("removed membership/hidden state resurrected: %+v", snapshot)
		}
		groups, err = s.ListCollections(snapshot.Articles[0].ID)
		if err != nil || len(groups) != 1 || groups[0].Selected || groups[0].Count != 0 {
			t.Fatalf("collection state %+v %v", groups, err)
		}
	}
}
