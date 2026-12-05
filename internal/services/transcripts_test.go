package services

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTranscriptParsing(t *testing.T) {
	for _, raw := range []string{"WEBVTT\n\n00:01.500 --> 00:03.000\nHello world\n\n00:05.000 --> 00:08.000 align:start\nSecond cue", "1\n00:00:01,500 --> 00:00:03,000\nHello world"} {
		cues, err := parseTranscript(raw)
		if err != nil || len(cues) == 0 || cues[0].Start != 1.5 || !cues[0].Timed {
			t.Fatalf("%+v %v", cues, err)
		}
	}
	for _, raw := range []string{"00:70 --> 00:80\nbad", "00:03 --> 00:02\nbad", "00:01 -->\nbad", strings.Repeat("x", maxTranscriptBytes+1), "<html>error"} {
		if _, err := parseTranscript(raw); err == nil {
			t.Fatalf("accepted invalid transcript %q", raw[:min(len(raw), 30)])
		}
	}
	cues, err := parseTranscript("Untimed speech")
	if err != nil || cues[0].Timed {
		t.Fatal(cues, err)
	}
}
func TestTranscriptSearchBackupAndSync(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Audio');INSERT INTO articles(id,feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,1,'a','One','https://example.com/episode','','','https://example.com/episode'),(2,1,'b','Two','https://example.com/episode','','','https://example.com/episode')`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.SaveTranscript(1, "00:01 --> 00:05\nQuasar spokenword"); err != nil {
		t.Fatal(err)
	}
	for _, fts := range []bool{s.fts, false} {
		s.fts = fts
		items, err := s.Library(0, nil, "all", "spokenword", 0)
		if err != nil || len(items) != 2 {
			t.Fatalf("search %d %v", len(items), err)
		}
	}
	b, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(b)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
	b, err = restorePortable(portableBackup(b))
	if err != nil {
		t.Fatal(err)
	}
	if err = restoreBackupRecords(s.db, b); err != nil {
		t.Fatal(err)
	}
	cues, err := s.ArticleTranscript(b.Articles[0].ID)
	if err != nil || len(cues) != 1 || !strings.Contains(cues[0].Text, "spokenword") {
		t.Fatal(cues, err)
	}
}
