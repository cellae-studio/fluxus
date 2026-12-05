package services

import (
	"math"
	"testing"
)

func TestSpeechStateResumesOnlyMatchingText(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','A');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','Story','https://example.com/story','','','story')`)
	if err != nil {
		t.Fatal(err)
	}
	state, err := s.SpeechState(1, "A long article for listening")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SaveSpeechState(1, state.Hash, 10, 1.5); err != nil {
		t.Fatal(err)
	}
	same, _ := s.SpeechState(1, "A long article for listening")
	if same.Offset != 10 || same.Rate != 1.5 {
		t.Fatal("position lost")
	}
	changed, _ := s.SpeechState(1, "Changed source content")
	if changed.Offset != 0 {
		t.Fatal("oldoffsetappliedtochangedtext")
	}
	if err = s.SaveSpeechState(1, state.Hash, 1, math.NaN()); err == nil {
		t.Fatal("invalidrateaccepted")
	}
}
