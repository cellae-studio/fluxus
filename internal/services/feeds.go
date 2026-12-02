package services

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Feed struct {
	LastChecked string `json:"lastChecked"`
	LastError   string `json:"lastError"`
	Category    string `json:"category"`
	ID          int64  `json:"id"`
	URL         string `json:"url"`
	Title       string `json:"title"`
}
type Article struct {
	IsRead      bool   `json:"isRead"`
	Saved       bool   `json:"saved"`
	ContentText string `json:"contentText"`
	ID          int64  `json:"id"`
	FeedID      int64  `json:"feedId"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Summary     string `json:"summary"`
	Published   string `json:"published"`
}

type feedDocument struct {
	XMLName xml.Name
	Channel struct {
		Title string     `xml:"title"`
		Items []feedItem `xml:"item"`
	} `xml:"channel"`
	Title   string     `xml:"title"`
	Entries []feedItem `xml:"entry"`
}
type feedItem struct {
	Title string `xml:"title"`

	Links []struct {
		Text string `xml:",chardata"`
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
	GUID        string `xml:"guid"`
	ID          string `xml:"id"`
	Description string `xml:"description"`
	Summary     string `xml:"summary"`
	Content     string `xml:"content"`
	Published   string `xml:"published"`
	Updated     string `xml:"updated"`
	Date        string `xml:"pubDate"`
}

func (s *DatabaseService) initFeeds(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS feeds (
 id INTEGER PRIMARY KEY, url TEXT NOT NULL UNIQUE, title TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS articles (
 id INTEGER PRIMARY KEY, feed_id INTEGER NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
 identity TEXT NOT NULL, title TEXT NOT NULL, url TEXT NOT NULL, summary TEXT NOT NULL,
 published TEXT NOT NULL, UNIQUE(feed_id, identity));`)
	if err != nil {
		return err
	}
	if err = migrateCategories(ctx, db); err != nil {
		return err
	}
	if err = migrateLibrary(ctx, db); err != nil {
		return err
	}
	return s.initSearch(ctx, db)
}

func (s *DatabaseService) ListFeeds() ([]Feed, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT id, url, CASE WHEN custom_title='' THEN title ELSE custom_title END, category,last_checked,last_error FROM feeds ORDER BY title, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	feeds := []Feed{}
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.URL, &f.Title, &f.Category, &f.LastChecked, &f.LastError); err != nil {
			return nil, err
		}
		feeds = append(feeds, f)
	}
	return feeds, rows.Err()
}

func (s *DatabaseService) ListArticles(feedID int64) ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a WHERE (?=0 OR a.feed_id=?) ORDER BY a.id DESC LIMIT 500", feedID, feedID)
	if err != nil {
		return nil, err
	}
	return readArticles(rows)
}

// AddFeed also refreshes an existing subscription. Network work completes before a transaction starts.
func (s *DatabaseService) AddFeed(address string) (Feed, error) { return s.addFeed(address, nil) }

func (s *DatabaseService) addFeed(address string, category *string) (feed Feed, retErr error) {
	if s.db == nil {
		return Feed{}, errors.New("database is not initialized")
	}
	address, err := resolveFeedAddress(address)
	if err != nil {
		return Feed{}, err
	}
	defer func() {
		if retErr != nil {
			_, _ = s.db.Exec("UPDATE feeds SET last_checked=?,last_error=? WHERE url=?", time.Now().UTC().Format(time.RFC3339), retErr.Error(), address)
		}
	}()
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Feed{}, errors.New("geçerli bir HTTP veya HTTPS besleme adresi girin")
	}
	u.Fragment = ""
	address = u.String()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return Feed{}, err
	}
	req.Header.Set("User-Agent", "Fluxus/0.1 RSS Reader")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return Feed{}, fmt.Errorf("besleme indirilemedi: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Feed{}, fmt.Errorf("besleme HTTP %d döndürdü", response.StatusCode)
	}
	const maxSize = 5 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		return Feed{}, err
	}
	if len(body) > maxSize {
		return Feed{}, errors.New("besleme 5 MB sınırını aşıyor")
	}
	var doc feedDocument
	if err := xml.Unmarshal(body, &doc); err != nil {
		return Feed{}, fmt.Errorf("besleme XML okunamadı: %w", err)
	}
	title, items := doc.Channel.Title, doc.Channel.Items
	switch doc.XMLName.Local {
	case "rss":
	case "feed":
		title, items = doc.Title, doc.Entries
	default:
		return Feed{}, errors.New("adres RSS veya Atom beslemesi içermiyor")
	}
	if strings.TrimSpace(title) == "" {
		title = u.Host
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Feed{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO feeds(url,title) VALUES(?,?) ON CONFLICT(url) DO UPDATE SET title=excluded.title`, address, title); err != nil {
		return Feed{}, err
	}
	f := Feed{URL: address, Title: title}
	if err = tx.QueryRowContext(ctx, "SELECT id, category FROM feeds WHERE url=?", address).Scan(&f.ID, &f.Category); err != nil {
		return Feed{}, err
	}
	if category != nil {
		if _, err = tx.ExecContext(ctx, "UPDATE feeds SET category=? WHERE id=?", *category, f.ID); err != nil {
			return Feed{}, err
		}
		f.Category = *category
	}
	for _, item := range items {
		link := ""
		for _, l := range item.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				link = first(l.Href, l.Text)
				break
			}
		}
		link = safeArticleURL(response.Request.URL, link)
		identity := first(item.GUID, item.ID, link, item.Title)
		if identity == "" {
			continue
		}
		summary := first(item.Description, item.Summary, item.Content)
		_, err = tx.ExecContext(ctx, `INSERT INTO articles(feed_id,identity,title,url,summary,published) VALUES(?,?,?,?,?,?) ON CONFLICT(feed_id,identity) DO UPDATE SET title=excluded.title,url=excluded.url,summary=excluded.summary,published=excluded.published`, f.ID, identity, first(item.Title, "Başlıksız"), link, summary, first(item.Date, item.Published, item.Updated))
		if err != nil {
			return Feed{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE feeds SET last_checked=?,last_error='' WHERE id=?", time.Now().UTC().Format(time.RFC3339), f.ID); err != nil {
		return Feed{}, err
	}
	if err = tx.Commit(); err != nil {
		return Feed{}, err
	}
	return f, nil
}
func first(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
func safeArticleURL(base *url.URL, raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || raw == "" {
		return ""
	}
	u = base.ResolveReference(u)
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

type FeedCount struct {
	FeedID int64 `json:"feedId"`
	Count  int64 `json:"count"`
}
type ReaderStats struct {
	TotalArticles int64       `json:"totalArticles"`
	FeedCounts    []FeedCount `json:"feedCounts"`
}

// ReaderStats counts the full library, independently of the article list limit.
func (s *DatabaseService) Stats() (ReaderStats, error) {
	stats := ReaderStats{FeedCounts: []FeedCount{}}
	if s.db == nil {
		return stats, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT feed_id, COUNT(*) FROM articles GROUP BY feed_id")
	if err != nil {
		return stats, err
	}
	defer rows.Close()
	for rows.Next() {
		var count FeedCount
		if err := rows.Scan(&count.FeedID, &count.Count); err != nil {
			return stats, err
		}
		stats.TotalArticles += count.Count
		stats.FeedCounts = append(stats.FeedCounts, count)
	}
	return stats, rows.Err()
}
