package services

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestResearchLinksAndOverviewPortable(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Source');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','First','https://example.com/a','','','https://example.com/a'),(2,1,'b','Second','https://example.com/b','','','https://example.com/b')`)
	if err != nil {
		t.Fatal(err)
	}
	s.CreateCollection("Research")
	collections, _ := s.ListCollections(0)
	id := collections[0].ID
	s.SetArticleCollection(1, id, true)
	s.SetArticleCollection(2, id, true)
	s.AddArticleNote(1, "First quote", "First thought")
	s.AddArticleNote(2, "Second quote", "Second thought")
	first, _ := s.ListArticleNotes(1)
	second, _ := s.ListArticleNotes(2)
	if err = s.SaveResearchOverview(id, "Shared overview"); err != nil {
		t.Fatal(err)
	}
	if err = s.LinkResearchNotes(id, first[0].UID, second[0].UID, "Contrasts with"); err != nil {
		t.Fatal(err)
	}
	board, err := s.ResearchFile(id)
	if err != nil || len(board.Notes) != 2 || len(board.Links) != 1 || board.Overview != "Shared overview" {
		t.Fatal(board, err)
	}
	s.RenameCollection(id, "Renamed")
	board, _ = s.ResearchFile(id)
	if board.Overview != "Shared overview" {
		t.Fatal("rename lost overview")
	}
	backup, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(backup)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	portable := portableBackup(backup)
	data, _ = json.Marshal(portable)
	if _, err = readSyncDocument(data); err != nil {
		t.Fatal(err)
	}
	restored, err := restorePortable(portable)
	if err != nil || len(restored.Research) != 1 || len(restored.NoteLinks) != 1 {
		t.Fatalf("portable %v %+v", err, restored.NoteLinks)
	}
	for _, fixture := range []struct {
		kind, field string
		value       json.RawMessage
	}{
		{"research", "text", json.RawMessage(`123`)}, {"note-link", "label", json.RawMessage(`456`)},
		{"research", "text", json.RawMessage(`null`)}, {"note-link", "label", json.RawMessage(`null`)},
		{"research", "text", nil}, {"note-link", "label", nil},
	} {
		t.Run(fixture.kind+"_"+fixture.field+"_"+string(fixture.value), func(t *testing.T) {
			data, _ := json.Marshal(portable)
			var malformed syncDocument
			if err := json.Unmarshal(data, &malformed); err != nil {
				t.Fatal(err)
			}
			for key, record := range malformed.Records {
				if strings.HasPrefix(key, fixture.kind+":") {
					if fixture.value == nil {
						delete(record, fixture.field)
					} else {
						record[fixture.field] = fixture.value
					}
					break
				}
			}
			data, _ = json.Marshal(malformed)
			if _, err := readSyncDocument(data); err == nil {
				t.Fatal("malformed research string accepted")
			}
		})
	}
	t.Run("legacy note keys retain connections", func(t *testing.T) {
		data, _ := json.Marshal(portable)
		var legacy syncDocument
		if err := json.Unmarshal(data, &legacy); err != nil {
			t.Fatal(err)
		}
		replacements := map[string]string{}
		for key := range legacy.Records {
			if strings.HasPrefix(key, "note:") {
				replacements[key] = "note:legacy-" + textField(legacy.Records[key], "uid")
			}
		}
		for oldKey, newKey := range replacements {
			legacy.Records[newKey] = legacy.Records[oldKey]
			delete(legacy.Records, oldKey)
		}
		for key, record := range legacy.Records {
			if strings.HasPrefix(key, "note-link:") {
				for _, field := range []string{"_from", "_to"} {
					putField(record, field, replacements[textField(record, field)])
				}
			}
		}
		data, _ = json.Marshal(legacy)
		normalized, err := readSyncDocument(data)
		if err != nil {
			t.Fatal(err)
		}
		if err = validateSyncReferences(normalized); err != nil {
			t.Fatalf("normalized connection is orphaned: %v", err)
		}
		restored, err := restorePortable(normalized)
		if err != nil || len(restored.NoteLinks) != 1 || restored.NoteLinks[0].From != first[0].UID || restored.NoteLinks[0].To != second[0].UID || restored.NoteLinks[0].Label != "Contrasts with" {
			t.Fatalf("connection lost during note normalization: %+v %v", restored.NoteLinks, err)
		}
	})
	if err = s.DeleteArticleNote(first[0].ID); err != nil {
		t.Fatal(err)
	}
	board, _ = s.ResearchFile(id)
	if len(board.Links) != 0 {
		t.Fatal("danglinglink")
	}
}
