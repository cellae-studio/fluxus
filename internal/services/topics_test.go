package services

import "testing"

func TestTopicsAcrossFeedsAndPortableViews(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/one','A'),(2,'https://example.com/two','B');INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,'a','Svelte framework','','','','a'),(2,'b','Go compiler','','','','b'),(2,'c','Other news','','','','c')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.FollowTopic("Development", "Svelte, Go"); err != nil {
		t.Fatal(err)
	}
	topics, err := s.ListTopics()
	if err != nil || len(topics) != 1 {
		t.Fatal(err)
	}
	for _, fts := range []bool{s.fts, false} {
		s.fts = fts
		items, err := s.LibraryView(0, nil, "all", topics[0].Query, 0, true)
		if err != nil || len(items) != 2 {
			t.Fatalf("topicsearch %v %+v", err, items)
		}
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restorePortable(portableBackup(b))
	if err != nil || len(restored.Views) != 1 || restored.Views[0].Query != topics[0].Query {
		t.Fatalf("portabletopic %v %+v", err, restored.Views)
	}
	if err = s.FollowTopic("bad", "one,,two"); err == nil {
		t.Fatal("emptykeywordaccepted")
	}
}
