package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarkdownFilenameAndDatabaseProtection(t *testing.T) {
	for _, name := range []string{"../escape", "CON", "x/y\\z", "\x00", ""} {
		got := markdownFilename(name)
		if strings.ContainsAny(got, "/\\\x00") || !strings.HasSuffix(got, ".md") {
			t.Fatalf("unsafe name %q", got)
		}
	}
	dir := t.TempDir()
	database := filepath.Join(dir, "fluxus.db")
	if err := os.WriteFile(database, []byte("db"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias.md")
	if err := os.Link(database, alias); err != nil {
		t.Fatal(err)
	}
	if !protectedExportPath(alias, database) || !protectedExportPath(database+"-wal", database) || protectedExportPath(filepath.Join(dir, "notes.md"), database) {
		t.Fatal("database protection incorrect")
	}
}
func TestNotebookMarkdownIncludesAllNotesAndEscapesHTML(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/feed','Feed');INSERT INTO articles(id,feed_id,identity,title,url,canonical_key,summary,published) VALUES(1,1,'one','<script>Title</script>','https://example.com/one','one','',''),(2,1,'two','Other','https://example.com/two','two','','');INSERT INTO article_notes(article_id,quote,text,created_at) VALUES(1,'Quote'||char(10)||'Second line','<b>note</b>','2026-01-01T00:00:00Z'),(2,'','Another note','2026-01-01T00:00:01Z')`)
	if err != nil {
		t.Fatal(err)
	}
	text, err := s.NotebookMarkdown()
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"&lt;script&gt;Title", "&lt;b&gt;note", "> Quote\n> Second line", "Another note"} {
		if !strings.Contains(text, part) {
			t.Fatalf("missing %q in %s", part, text)
		}
	}
}
