package services

import "testing"

func TestTopicTimelineChronologicalAndScoped(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/rss','Source');INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key) VALUES(1,'a','Svelte latest','','','2026-12-04T12:00:00Z','a'),(1,'b','Svelte earlier','','','2026-12-01T12:00:00Z','b'),(1,'c','Svelte unknown','','','','c'),(1,'d','Other','','','2026-12-02T12:00:00Z','d')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.FollowTopic("Frontend", "Svelte"); err != nil {
		t.Fatal(err)
	}
	topics, _ := s.ListTopics()
	days, err := s.TopicTimeline(topics[0].ID)
	if err != nil || len(days) != 3 || days[0].Articles[0].Title != "Svelte earlier" || days[2].Date != "Undated" {
		t.Fatalf("timeline %+v %v", days, err)
	}
	if _, err = s.TopicTimeline(999); err == nil {
		t.Fatal("unknown topic accepted")
	}
}
