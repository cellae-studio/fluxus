package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const siteWatchPrefix = "https://fluxus.invalid/watch/"

type SiteWatch struct {
	Feed    Feed   `json:"feed"`
	Checked string `json:"checked"`
	Error   string `json:"error"`
}
type WatchPage struct {
	Source   string `json:"source"`
	Selector string `json:"selector"`
	HTML     string `json:"html"`
}
type watchState struct {
	Hash    string `json:"hash"`
	Checked string `json:"checked"`
	Error   string `json:"error"`
}

func watchSource(address, selector string) string {
	sum := sha256.Sum256([]byte(address + "\x00" + selector))
	return siteWatchPrefix + hex.EncodeToString(sum[:])
}
func validWatchInterval(value int) bool {
	return value == 0 || value == 15 || value == 30 || value == 60 || value == 360 || value == 1440
}
func validWatchFeed(feed Feed) bool {
	if feed.WatchURL == "" {
		return feed.WatchSelector == "" && feed.WatchInterval == 0 && !strings.HasPrefix(feed.URL, siteWatchPrefix)
	}
	u, err := url.Parse(feed.WatchURL)
	return err == nil && len(feed.WatchURL) <= 2000 && u.Host != "" && u.User == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Fragment == "" && feed.URL == watchSource(feed.WatchURL, feed.WatchSelector) && strings.TrimSpace(feed.WatchSelector) != "" && len(feed.WatchSelector) <= 500 && utf8.ValidString(feed.WatchSelector) && validWatchInterval(feed.WatchInterval)
}
func (s *DatabaseService) CreateSiteWatch(title, address, selector string, interval int) (Feed, error) {
	if s.db == nil {
		return Feed{}, errors.New("database is not initialized")
	}
	title = strings.TrimSpace(title)
	selector = strings.TrimSpace(selector)
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return Feed{}, err
	}
	u.Fragment = ""
	address = u.String()
	feed := Feed{URL: watchSource(address, selector), WatchURL: address, WatchSelector: selector, WatchInterval: interval, Title: title}
	if title == "" || len(title) > 200 || !utf8.ValidString(title) || !validWatchFeed(feed) {
		return Feed{}, errors.New("enter a valid page URL, title, CSS selector and check interval")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return Feed{}, err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow("SELECT count(*) FROM feeds WHERE watch_url!='' AND url!=?", feed.URL).Scan(&count); err != nil {
		return Feed{}, err
	}
	if count >= 50 {
		return Feed{}, errors.New("up to 50 watched pages are supported")
	}
	if _, err = tx.Exec("INSERT INTO feeds(url,title,watch_url,watch_selector,watch_interval) VALUES(?,?,?,?,?) ON CONFLICT(url) DO UPDATE SET watch_interval=excluded.watch_interval", feed.URL, title, address, selector, interval); err != nil {
		return Feed{}, err
	}
	if err = tx.QueryRow("SELECT id,title,paused FROM feeds WHERE url=?", feed.URL).Scan(&feed.ID, &feed.Title, &feed.Paused); err != nil {
		return Feed{}, err
	}
	return feed, tx.Commit()
}
func watchStateKey(source string) string {
	return "watch-state:" + strings.TrimPrefix(source, siteWatchPrefix)
}
func (s *DatabaseService) ListSiteWatches() ([]SiteWatch, error) {
	feeds, err := s.ListFeeds()
	if err != nil {
		return nil, err
	}
	result := []SiteWatch{}
	for _, feed := range feeds {
		if feed.WatchURL == "" {
			continue
		}
		state := watchState{}
		var raw string
		err = s.db.QueryRow("SELECT value FROM local_settings WHERE key=?", watchStateKey(feed.URL)).Scan(&raw)
		if err != nil && err != sql.ErrNoRows {
			return nil, err
		}
		if raw != "" {
			if err = json.Unmarshal([]byte(raw), &state); err != nil {
				return nil, err
			}
		}
		result = append(result, SiteWatch{Feed: feed, Checked: state.Checked, Error: state.Error})
	}
	return result, nil
}
func (s *DatabaseService) FetchWatchPage(source string) (WatchPage, error) {
	if s.db == nil {
		return WatchPage{}, errors.New("database is not initialized")
	}
	var address, selector string
	if err := s.db.QueryRow("SELECT watch_url,watch_selector FROM feeds WHERE url=? AND watch_url!=''", source).Scan(&address, &selector); err != nil {
		return WatchPage{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return WatchPage{}, err
	}
	req.Header.Set("User-Agent", "Fluxus page watcher")
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") {
			return errors.New("unsupported page redirect")
		}
		return nil
	}}
	response, err := client.Do(req)
	if err != nil {
		return WatchPage{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return WatchPage{}, fmt.Errorf("page returned HTTP %d", response.StatusCode)
	}
	kind := strings.ToLower(response.Header.Get("Content-Type"))
	if !strings.Contains(kind, "text/html") && !strings.Contains(kind, "application/xhtml+xml") {
		return WatchPage{}, errors.New("page must return HTML")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, (5<<20)+1))
	if err != nil {
		return WatchPage{}, err
	}
	if len(data) > 5<<20 || !utf8.Valid(data) {
		return WatchPage{}, errors.New("page must be UTF-8 HTML smaller than 5 MB")
	}
	return WatchPage{Source: source, Selector: selector, HTML: string(data)}, nil
}
func (s *DatabaseService) SaveWatchSnapshot(source, text string) (bool, error) {
	if s.db == nil {
		return false, errors.New("database is not initialized")
	}
	if len(text) > 2<<20 {
		return false, errors.New("selected section is too large")
	}
	text = strings.Join(strings.Fields(text), " ")
	if text == "" || len(text) > 1<<20 || !utf8.ValidString(text) {
		return false, errors.New("selected page section must contain text smaller than 1 MB")
	}
	sum := sha256.Sum256([]byte(text))
	hash := hex.EncodeToString(sum[:])
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var id int64
	var title, address string
	if err = tx.QueryRow("SELECT id,CASE WHEN custom_title='' THEN title ELSE custom_title END,watch_url FROM feeds WHERE url=? AND watch_url!=''", source).Scan(&id, &title, &address); err != nil {
		return false, err
	}
	state := watchState{}
	var raw string
	err = tx.QueryRow("SELECT value FROM local_settings WHERE key=?", watchStateKey(source)).Scan(&raw)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if raw != "" {
		if err = json.Unmarshal([]byte(raw), &state); err != nil {
			return false, err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	updated := state.Hash != "" && state.Hash != hash
	if updated {
		identity := "watch:" + now + ":" + hash
		key := canonicalArticleKey("", id, identity)
		summary := "<p>Page updated. <a href=\"" + html.EscapeString(address) + "\">Open watched page</a></p><p>" + html.EscapeString(string([]rune(text)[:min(len([]rune(text)), 1000)])) + "</p>"
		result, err := tx.Exec("INSERT INTO articles(feed_id,identity,title,url,summary,published,content_text,canonical_key) VALUES(?,?,?,'',?,?,?,?)", id, identity, title+" · Page updated", summary, now, text, key)
		if err != nil {
			return false, err
		}
		articleID, err := result.LastInsertId()
		if err != nil {
			return false, err
		}
		rules, err := automationRows(tx)
		if err != nil {
			return false, err
		}
		ctx := context.Background()
		for _, rule := range rules {
			if ruleMatches(rule, title, text, source) {
				if err = applyAutomation(ctx, tx, articleID, rule); err != nil {
					return false, err
				}
			}
		}
		var hidden bool
		if err = tx.QueryRow("SELECT NOT ("+visibleArticle+") FROM articles a WHERE id=?", articleID).Scan(&hidden); err != nil {
			return false, err
		}
		if !hidden {
			if err = queueArticleNotifications(ctx, tx, articleID, id, title, text); err != nil {
				return false, err
			}
		}
		if _, err = tx.Exec("UPDATE feeds SET last_new_article=? WHERE id=?", now, id); err != nil {
			return false, err
		}
	}
	data, err := json.Marshal(watchState{Hash: hash, Checked: now})
	if err != nil {
		return false, err
	}
	if _, err = tx.Exec("INSERT INTO local_settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", watchStateKey(source), string(data)); err != nil {
		return false, err
	}
	return updated, tx.Commit()
}

func (s *DatabaseService) RecordWatchFailure(source, message string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if len(message) > 2000 {
		message = string([]rune(message)[:min(len([]rune(message)), 500)])
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var exists int
	if err = tx.QueryRow("SELECT count(*) FROM feeds WHERE url=? AND watch_url!=''", source).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return errors.New("watched page no longer exists")
	}
	state := watchState{}
	var raw string
	err = tx.QueryRow("SELECT value FROM local_settings WHERE key=?", watchStateKey(source)).Scan(&raw)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if raw != "" {
		if err = json.Unmarshal([]byte(raw), &state); err != nil {
			return err
		}
	}
	state.Checked = time.Now().UTC().Format(time.RFC3339Nano)
	state.Error = message
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if _, err = tx.Exec("INSERT INTO local_settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", watchStateKey(source), string(data)); err != nil {
		return err
	}
	return tx.Commit()
}
