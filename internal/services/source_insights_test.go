package services

import "testing"

func TestSourceInsightsUsageAndSharedURLs(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B'),(3,'https://example.com/c','Empty');INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key,is_read,saved,last_opened,progress) VALUES(1,'a','A','','','','same',1,1,'2026-12-05T12:00:00Z',0.8),(1,'b','B','','','','unique',0,0,'',0),(2,'c','C','','','','same',0,0,'',0)`)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := s.SourceInsights()
	if err != nil || len(rows) != 3 {
		t.Fatal(rows, err)
	}
	if rows[0].Total != 2 || rows[0].Read != 1 || rows[0].Opened != 1 || rows[0].SharedLinks != 1 || rows[0].AverageProgress != .8 || rows[2].Total != 0 {
		t.Fatalf("insights %+v", rows)
	}
}
