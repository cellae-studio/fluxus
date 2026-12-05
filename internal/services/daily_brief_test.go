package services

import (
	"fmt"
	"testing"
	"time"
)

func TestDailyBriefIsStableBoundedAndTopicScoped(t *testing.T) {
	s := syncTestService(t)
	_, err := s.db.Exec(`INSERT INTO feeds(id,url,title) VALUES(1,'https://example.com/a','A'),(2,'https://example.com/b','B')`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 12; i++ {
		feed := 1
		if i < 4 {
			feed = 2
		}
		_, err = s.db.Exec("INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key) VALUES(?,?,?,?,'',?,?)", feed, fmt.Sprint(i), "Svelte update", fmt.Sprintf("https://example.com/%d", i), time.Now().Format(time.RFC3339), fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
	}
	s.FollowTopic("Frontend", "Svelte")
	topics, _ := s.ListTopics()
	ids := []int64{topics[0].ID}
	first, err := s.DailyBrief(ids, 5, false)
	if err != nil || len(first) != 5 {
		t.Fatalf("brief %v %+v", err, first)
	}
	differentSource := false
	for _, item := range first {
		if item.FeedID == 2 {
			differentSource = true
		}
	}
	if !differentSource {
		t.Fatal("source diversity missing")
	}
	s.SetArticleRead(first[0].ID, true)
	same, err := s.DailyBrief(ids, 5, false)
	if err != nil || same[0].ID != first[0].ID {
		t.Fatal("today's selection changed after reading")
	}
	regenerated, err := s.DailyBrief(ids, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range regenerated {
		if item.ID == first[0].ID {
			t.Fatal("read item regenerated")
		}
	}
	if _, err = s.DailyBrief([]int64{999}, 5, false); err == nil {
		t.Fatal("unknown topic accepted")
	}
	s.db.Exec("UPDATE local_settings SET value=replace(value,?,?) WHERE key='daily_brief'", time.Now().Format("2006-01-02"), "2000-01-01")
	next, err := s.DailyBrief(ids, 5, false)
	if err != nil || len(next) != 5 {
		t.Fatal("next day not rebuilt", err)
	}
}
