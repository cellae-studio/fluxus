package services

import (
	"fmt"
	"testing"
)

func TestArticleVersionsAreBoundedAndSharedByURL(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','A');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','Story','https://example.com/story','','','https://example.com/story')`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 7; i++ {
		if err = s.SaveArticleRichContent(1, fmt.Sprintf("Version %d content", i), "<p>content</p>"); err != nil {
			t.Fatal(err)
		}
	}
	versions, err := s.ArticleVersions(1)
	if err != nil || len(versions) != 5 || versions[0].Text != "Version 6 content" {
		t.Fatalf("versions %+v %v", versions, err)
	}
	if err = s.SaveArticleRichContent(1, "Version 6 content", "<p>content</p>"); err != nil {
		t.Fatal(err)
	}
	again, _ := s.ArticleVersions(1)
	if len(again) != 5 || again[0].Hash != versions[0].Hash {
		t.Fatal("unchangedsnapshot duplicated")
	}
	if err = s.SaveArticleRichContent(1, "Version 3 content", "<p>reverted</p>"); err != nil {
		t.Fatal(err)
	}
	again, _ = s.ArticleVersions(1)
	if again[0].Text != "Version 3 content" {
		t.Fatal("revertedversionnotlatest")
	}
}
