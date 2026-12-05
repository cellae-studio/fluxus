package services

import (
	"errors"
	"sort"
	"time"
)

type TimelineDay struct {
	Date     string    `json:"date"`
	Articles []Article `json:"articles"`
}

func (s *DatabaseService) TopicTimeline(topicID int64) ([]TimelineDay, error) {
	topics, err := s.ListTopics()
	if err != nil {
		return nil, err
	}
	var query string
	for _, topic := range topics {
		if topic.ID == topicID {
			query = topic.Query
			break
		}
	}
	if query == "" {
		return nil, errors.New("topic not found")
	}
	items := []Article{}
	seen := map[int64]bool{}
	for offset := 0; offset < 1000; offset += 100 {
		page, err := s.LibraryView(0, nil, "all", query, offset, true)
		if err != nil {
			return nil, err
		}
		for _, item := range page {
			if !seen[item.ID] {
				items = append(items, item)
				seen[item.ID] = true
			}
		}
		if len(page) < 100 {
			break
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := publicationTime(items[i].Published), publicationTime(items[j].Published)
		if a.IsZero() != b.IsZero() {
			return !a.IsZero()
		}
		if a.Equal(b) {
			return items[i].ID < items[j].ID
		}
		return a.Before(b)
	})
	result := []TimelineDay{}
	for _, item := range items {
		date := "Undated"
		if published := publicationTime(item.Published); !published.IsZero() {
			date = published.In(time.Local).Format("2006-01-02")
		}
		if len(result) == 0 || result[len(result)-1].Date != date {
			result = append(result, TimelineDay{Date: date, Articles: []Article{}})
		}
		last := len(result) - 1
		result[last].Articles = append(result[last].Articles, item)
	}
	return result, nil
}
