package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type LibraryAuthor struct {
	Name    string `json:"name"`
	Entries int    `json:"entries"`
}

func normalizeAuthor(value string) string {
	value = strings.TrimSpace(value)
	if address, err := mail.ParseAddress(value); err == nil && address.Name != "" {
		value = address.Name
	}
	return strings.ToLower(strings.Join(strings.Fields(value), " "))
}
func (s *DatabaseService) FindAuthors(query string) ([]LibraryAuthor, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	if len(query) > 500 {
		return nil, errors.New("author search is too long")
	}
	rows, err := s.db.Query("SELECT author,count(*) FROM articles WHERE trim(author)!='' AND length(CAST(author AS BLOB))<=480 GROUP BY author ORDER BY count(*) DESC,author")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []LibraryAuthor{}
	positions := map[string]int{}
	needle := normalizeAuthor(query)
	for rows.Next() {
		var name string
		var count int
		if err = rows.Scan(&name, &count); err != nil {
			return nil, err
		}
		key := normalizeAuthor(name)
		if key == "" || !strings.Contains(key, needle) {
			continue
		}
		if i, ok := positions[key]; ok {
			result[i].Entries += count
		} else if len(result) < 100 {
			positions[key] = len(result)
			result = append(result, LibraryAuthor{Name: strings.TrimSpace(name), Entries: count})
		}
	}
	return result, rows.Err()
}
func (s *DatabaseService) ListFollowedAuthors() ([]SavedView, error) {
	views, err := s.ListSavedViews()
	if err != nil {
		return nil, err
	}
	result := []SavedView{}
	for _, view := range views {
		if strings.HasPrefix(view.Name, "Author · ") && strings.HasPrefix(view.Query, "author:") {
			result = append(result, view)
		}
	}
	return result, nil
}
func (s *DatabaseService) FollowAuthor(name string) error {
	name = strings.TrimSpace(name)
	if normalizeAuthor(name) == "" || utf8.RuneCountInString(name) > 160 || len(name) > 480 {
		return errors.New("author name must be 1–160 characters and fit within 480 bytes")
	}
	views, err := s.ListFollowedAuthors()
	if err != nil {
		return err
	}
	for _, view := range views {
		if normalizeAuthor(strings.TrimPrefix(view.Query, "author:")) == normalizeAuthor(name) {
			return nil
		}
	}
	title := name
	if utf8.RuneCountInString(title) > 60 {
		hash := sha256.Sum256([]byte(normalizeAuthor(name)))
		title = string([]rune(title)[:45]) + "… " + hex.EncodeToString(hash[:5])
	}
	return s.SaveView(SavedView{Name: "Author · " + title, Query: "author:" + name, Mode: "all", Kind: "all", Deduplicate: true})
}
func (s *DatabaseService) authorValues(name string) ([]string, error) {
	if normalizeAuthor(name) == "" {
		return nil, errors.New("enter an author name")
	}
	rows, err := s.db.Query("SELECT DISTINCT author FROM articles WHERE trim(author)!='' AND length(CAST(author AS BLOB))<=4096")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var value string
		if err = rows.Scan(&value); err != nil {
			return nil, err
		}
		if normalizeAuthor(value) == normalizeAuthor(name) {
			result = append(result, value)
			if len(result) > 1000 {
				return nil, errors.New("author has too many metadata variants")
			}
		}
	}
	return result, rows.Err()
}
