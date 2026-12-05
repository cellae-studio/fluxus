package services

import "testing"

func TestAuthorFollowingMatchesUnicodeAndMailboxNamesAcrossFeeds(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B');INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key,author) VALUES(1,'a','First','','','','a','İpek ŞEN'),(2,'b','Second','','','','b','İpek Şen <writer@example.com>'),(2,'c','Other','','','','c','Other writer')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.FollowAuthor("İpek Şen"); err != nil {
		t.Fatal(err)
	}
	if err = s.FollowAuthor("İpek ŞEN"); err != nil {
		t.Fatal(err)
	}
	views, _ := s.ListFollowedAuthors()
	if len(views) != 1 {
		t.Fatal("duplicateauthorfollow")
	}
	items, err := s.LibraryView(0, nil, "all", views[0].Query, 0, true)
	if err != nil || len(items) != 2 {
		t.Fatalf("authorflow %+v %v", items, err)
	}
	authors, err := s.FindAuthors("şen")
	if err != nil || len(authors) != 1 || authors[0].Entries != 2 {
		t.Fatal(authors, err)
	}
	backup, _ := s.backupSnapshot()
	restored, err := restorePortable(portableBackup(backup))
	if err != nil || len(restored.Views) != 1 {
		t.Fatal("authornotportable", err)
	}
}
