package services

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestReadingRemindersSaveDueAndPortable(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','Story','https://example.com/story','','','https://example.com/story'),(2,2,'b','Copy','https://example.com/story','','','https://example.com/story')`)
	if err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	if err = s.SetArticleReminder(1, future); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListArticleReminders(false)
	if err != nil || len(items) != 1 || items[0].ArticleID != 2 {
		t.Fatal(items, err)
	}
	copies, _ := s.ListArticles(0)
	for _, copy := range copies {
		if !copy.Saved {
			t.Fatal("reminderdidnotsavecanonicalcopy")
		}
	}
	if err = s.SetArticleReminder(1, time.Now().Add(-time.Hour).Format(time.RFC3339)); err == nil {
		t.Fatal("pastreminderaccepted")
	}
	if _, err = s.db.Exec("UPDATE article_reminders SET due_at=?", time.Now().Add(-time.Minute).UTC().Format(reminderTimeFormat)); err != nil {
		t.Fatal(err)
	}
	due, err := s.ListArticleReminders(true)
	if err != nil || len(due) != 1 {
		t.Fatal("overduemissing", err)
	}
	backup, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(backup)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	doc := portableBackup(backup)
	data, _ = json.Marshal(doc)
	if _, err = readSyncDocument(data); err != nil {
		t.Fatal(err)
	}
	restored, err := restorePortable(doc)
	if err != nil || len(restored.Reminders) != 1 {
		t.Fatal(restored.Reminders, err)
	}
	for key, record := range doc.Records {
		if strings.HasPrefix(key, "reminder:") {
			record["dueAt"] = json.RawMessage(`123`)
			break
		}
	}
	data, _ = json.Marshal(doc)
	if _, err = readSyncDocument(data); err == nil {
		t.Fatal("malformedremotereminderaccepted")
	}
	if err = s.DeleteArticleReminder(items[0].CanonicalKey); err != nil {
		t.Fatal(err)
	}
	empty, _ := s.ListArticleReminders(false)
	if len(empty) != 0 {
		t.Fatal("remindernotdeleted")
	}
}

func TestSyncRejectsDuplicateCanonicalReminderWithoutMutation(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','Story','https://example.com/story','','','https://example.com/story'),(2,2,'b','Copy','https://example.com/story','','','https://example.com/story')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetArticleReminder(1, time.Now().Add(time.Hour).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	before, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	localBefore, _ := json.Marshal(portableBackup(before))
	doc := portableBackup(before)
	var duplicate syncRecord
	for key, record := range doc.Records {
		if strings.HasPrefix(key, "reminder:") {
			duplicate = syncRecord{}
			for field, value := range record {
				duplicate[field] = value
			}
			break
		}
	}
	if duplicate == nil {
		t.Fatal("reminder fixture missing")
	}
	for key := range doc.Records {
		if strings.HasPrefix(key, "article:") && key != textField(duplicate, "_article") {
			putField(duplicate, "_article", key)
			break
		}
	}
	putField(duplicate, "dueAt", time.Now().Add(2*time.Hour).UTC().Format(reminderTimeFormat))
	doc.Records["reminder:noncanonical-duplicate"] = duplicate
	malformed, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = readSyncDocument(malformed); err == nil {
		t.Fatal("duplicate canonical reminder silently overwritten")
	}
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	server := &syncTransport{data: malformed, revision: 7}
	http.DefaultTransport = server
	if _, err = s.SyncLibrary(SyncOptions{URL: "https://sync.example.com/duplicate-reminders.json"}); err == nil {
		t.Fatal("sync accepted duplicate canonical reminder")
	}
	after, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	localAfter, _ := json.Marshal(portableBackup(after))
	if string(localBefore) != string(localAfter) || string(server.data) != string(malformed) || server.revision != 7 {
		t.Fatal("malformed remote mutated local or remote library")
	}
}
