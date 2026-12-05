package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// FetchArticlePage returns markup for inert, allowlisted content extraction in the WebView.
// Scripts or remote markup are never mounted into the application document.
func (s *DatabaseService) FetchArticlePage(id int64) (string, error) {
	if s.db == nil {
		return "", errors.New("database is not initialized")
	}
	var address string
	if err := s.db.QueryRow("SELECT url FROM articles WHERE id=?", id).Scan(&address); err != nil {
		return "", err
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", errors.New("article does not have a valid web URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Fluxus/0.1 Reader")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return "", fmt.Errorf("page returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (5<<20)+1))
	if err != nil {
		return "", err
	}
	if len(body) > 5<<20 {
		return "", errors.New("page exceeds the 5 MB limit")
	}
	return string(body), nil
}
func (s *DatabaseService) SaveArticleContent(id int64, text string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 1<<20 {
		return errors.New("article text is empty or too long")
	}
	result, err := s.db.Exec("UPDATE articles SET content_text=? WHERE id=?", text, id)
	return changed(result, err)
}

// Markup is stored as inert cache data and sanitized into a typed tree on every render.
func (s *DatabaseService) SaveArticleRichContent(id int64, text, markup string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 1<<20 || len(markup) > 2<<20 {
		return errors.New("article content is empty or too long")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var title, oldText, address, identity, feedURL string
	if err = tx.QueryRow("SELECT a.title,a.content_text,a.url,a.identity,f.url FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE a.id=?", id).Scan(&title, &oldText, &address, &identity, &feedURL); err != nil {
		return err
	}
	if err = recordArticleVersions(tx, revisionKey(address, feedURL, identity), title, oldText, text); err != nil {
		return err
	}
	result, err := tx.Exec("UPDATE articles SET content_text=?,content_markup=? WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", text, markup, id, id)
	if err = changed(result, err); err != nil {
		return err
	}
	return tx.Commit()
}
