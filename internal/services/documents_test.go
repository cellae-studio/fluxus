package services

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestPDFImportsPreserveNotesAndPortableText(t *testing.T) {
	s := syncTestService(t)
	data := base64.StdEncoding.EncodeToString([]byte("%PDF-1.7\nfixture"))
	doc, err := s.ImportPDF("Paper.pdf", data, "Searchable nebula paper")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.AddArticleNote(doc.ArticleID, "nebula", "A research note"); err != nil {
		t.Fatal(err)
	}
	again, err := s.ImportPDF("Renamed.pdf", data, "Searchable nebula paper")
	if err != nil || again.ArticleID != doc.ArticleID {
		t.Fatal(again, err)
	}
	found, err := s.Library(0, nil, "all", "nebula", 0)
	if err != nil || len(found) != 1 {
		t.Fatal(found, err)
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	if _, err = parseBackup(string(raw)); err != nil {
		t.Fatal(err)
	}
	portable, err := restorePortable(portableBackup(b))
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreBackupRecords(s.db, portable); err != nil {
		t.Fatal(err)
	}
	docs, err := s.ListPDFDocuments()
	if err != nil || len(docs) != 1 || !docs[0].Available {
		t.Fatal(docs, err)
	}
	notes, err := s.ListArticleNotes(docs[0].ArticleID)
	if err != nil || len(notes) != 1 {
		t.Fatal(notes, err)
	}
	if got, err := s.ReadPDF(doc.Key); err != nil || got != data {
		t.Fatal(got, err)
	}
	for _, key := range []string{"../fluxus.db", "", doc.Key + "/.."} {
		if _, err = s.ReadPDF(key); err == nil {
			t.Fatal("path accepted")
		}
	}
	if _, err = s.ImportPDF("Invalid", base64.StdEncoding.EncodeToString([]byte("notPDF")), ""); err == nil {
		t.Fatal("invalid accepted")
	}
}
