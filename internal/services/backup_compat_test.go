package services

import (
	"context"
	"github.com/wailsapp/wails/v3/pkg/application"
	"path/filepath"
	"testing"
)

func TestRestoreBackupBeforeRichContentAndNotebook(t *testing.T) {
	s := &DatabaseService{path: filepath.Join(t.TempDir(), "old-backup.db")}
	if err := s.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	defer s.ServiceShutdown()
	// This v1 file predates media metadata, rich markup, and notebook fields.
	const legacy = `{"version":1,"createdAt":"2026-01-01T00:00:00Z","feeds":[{"id":1,"url":"https://example.com/feed","title":"Feed"}],"articles":[{"id":1,"feedId":1,"identity":"one","url":"https://example.com/story","title":"Story","contentText":"Cached text","isRead":true,"saved":true}],"views":[{"id":1,"name":"Unread","mode":"unread","deduplicate":true}],"rules":[]}`
	if err := s.RestoreBackup(legacy, true); err != nil {
		t.Fatal(err)
	}
	article, err := s.Article(1)
	if err != nil || article.ContentText != "Cached text" || article.ContentMarkup != "" || !article.Saved || !article.IsRead || article.MediaType != "article" {
		t.Fatalf("legacy article %+v %v", article, err)
	}
	collections, err := s.ListCollections(1)
	if err != nil || len(collections) != 0 {
		t.Fatalf("legacy collections %+v %v", collections, err)
	}
	views, err := s.ListSavedViews()
	if err != nil || len(views) != 1 || views[0].Kind != "all" || views[0].CollectionID != 0 {
		t.Fatalf("legacy view %+v %v", views, err)
	}
}
