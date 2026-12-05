package services

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const topicPrefix = "Topic · "

func topicSearchTerms(query string) ([]string, error) {
	if !strings.HasPrefix(query, "topic:") {
		return []string{query}, nil
	}
	terms := []string{}
	seen := map[string]bool{}
	for _, value := range strings.Split(strings.TrimPrefix(query, "topic:"), ",") {
		value = strings.TrimSpace(value)
		if value == "" || utf8.RuneCountInString(value) > 60 {
			return nil, errors.New("use 1–8 topic keywords, up to 60 characters each")
		}
		key := strings.ToLower(value)
		if !seen[key] {
			terms = append(terms, value)
			seen[key] = true
		}
	}
	if len(terms) == 0 || len(terms) > 8 {
		return nil, errors.New("use 1–8 topic keywords")
	}
	return terms, nil
}
func (s *DatabaseService) FollowTopic(name, keywords string) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return errors.New("topic name must be 1–60 characters")
	}
	terms, err := topicSearchTerms("topic:" + keywords)
	if err != nil {
		return err
	}
	return s.SaveView(SavedView{Name: topicPrefix + name, Query: "topic:" + strings.Join(terms, ","), Mode: "all", Kind: "all", Deduplicate: true})
}
func (s *DatabaseService) ListTopics() ([]SavedView, error) {
	views, err := s.ListSavedViews()
	if err != nil {
		return nil, err
	}
	topics := []SavedView{}
	for _, view := range views {
		if strings.HasPrefix(view.Name, topicPrefix) && strings.HasPrefix(view.Query, "topic:") {
			topics = append(topics, view)
		}
	}
	return topics, nil
}
