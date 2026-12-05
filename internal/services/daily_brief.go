package services

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"
)

type dailyBriefCache struct {
	Date   string   `json:"date"`
	Config string   `json:"config"`
	Keys   []string `json:"keys"`
}

func (s *DatabaseService) DailyBrief(topicIDs []int64, limit int, regenerate bool) ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	if limit < 1 || limit > 50 || len(topicIDs) == 0 || len(topicIDs) > 20 {
		return nil, errors.New("choose 1–20 topics and 1–50 articles")
	}
	topics, err := s.ListTopics()
	if err != nil {
		return nil, err
	}
	available := map[int64]SavedView{}
	for _, topic := range topics {
		available[topic.ID] = topic
	}
	selected := []SavedView{}
	specs := []string{}
	seenTopics := map[int64]bool{}
	for _, id := range topicIDs {
		topic, ok := available[id]
		if !ok || seenTopics[id] {
			return nil, errors.New("topic selection changed; reload the topics")
		}
		seenTopics[id] = true
		selected = append(selected, topic)
		specs = append(specs, topic.Name+"\x00"+topic.Query)
	}
	sort.Strings(specs)
	configData, _ := json.Marshal(struct {
		Topics []string
		Limit  int
	}{specs, limit})
	hash := sha256.Sum256(configData)
	config := hex.EncodeToString(hash[:])
	date := time.Now().Format("2006-01-02")
	if !regenerate {
		var data string
		err = s.db.QueryRow("SELECT value FROM local_settings WHERE key='daily_brief'").Scan(&data)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		var cache dailyBriefCache
		if err == nil && json.Unmarshal([]byte(data), &cache) == nil && cache.Date == date && cache.Config == config && len(cache.Keys) <= 50 {
			return s.dailyBriefArticles(cache.Keys)
		}
	}
	candidates := []Article{}
	seen := map[string]bool{}
	cutoff := time.Now().Add(-7 * 24 * time.Hour)
	for _, topic := range selected {
		items, err := s.LibraryView(0, nil, "unread", topic.Query, 0, true)
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			published := publicationTime(item.Published)
			if item.CanonicalKey == "" || seen[item.CanonicalKey] || (!published.IsZero() && published.Before(cutoff)) {
				continue
			}
			seen[item.CanonicalKey] = true
			candidates = append(candidates, item)
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID > candidates[j].ID })
	keys := []string{}
	chosen := map[string]bool{}
	counts := map[int64]int{}
	for _, item := range candidates {
		if counts[item.FeedID] >= 2 {
			continue
		}
		keys = append(keys, item.CanonicalKey)
		chosen[item.CanonicalKey] = true
		counts[item.FeedID]++
		if len(keys) == limit {
			break
		}
	}
	if len(keys) < limit {
		for _, item := range candidates {
			if chosen[item.CanonicalKey] {
				continue
			}
			keys = append(keys, item.CanonicalKey)
			if len(keys) == limit {
				break
			}
		}
	}
	data, err := json.Marshal(dailyBriefCache{Date: date, Config: config, Keys: keys})
	if err != nil {
		return nil, err
	}
	if _, err = s.db.Exec("INSERT INTO local_settings(key,value) VALUES('daily_brief',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", string(data)); err != nil {
		return nil, err
	}
	return s.dailyBriefArticles(keys)
}
func (s *DatabaseService) dailyBriefArticles(keys []string) ([]Article, error) {
	result := []Article{}
	seen := map[string]bool{}
	for _, key := range keys {
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a WHERE a.canonical_key=? AND "+visibleArticle+" ORDER BY a.id DESC LIMIT 1", key)
		if err != nil {
			return nil, err
		}
		items, err := readArticles(rows)
		if err != nil {
			return nil, fmt.Errorf("read daily selection: %w", err)
		}
		result = append(result, items...)
	}
	return result, nil
}
