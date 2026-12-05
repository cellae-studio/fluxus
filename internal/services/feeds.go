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
	WatchURL       string `json:"watchUrl,omitempty"`
	WatchSelector  string `json:"watchSelector,omitempty"`
	WatchInterval  int    `json:"watchInterval,omitempty"`
	IconURL        string `json:"iconUrl"`
	LastNewArticle string `json:"lastNewArticle"`
	Paused         bool   `json:"paused"`
	LastSuccess    string `json:"lastSuccess"`
	ErrorCount     int    `json:"errorCount"`
	NextRetry      string `json:"nextRetry"`
	LastChecked    string `json:"lastChecked"`
	LastError      string `json:"lastError"`
	Category       string `json:"category"`
	ID             int64  `json:"id"`
	URL            string `json:"url"`
	Title          string `json:"title"`
}
type Article struct {
	Transcript    string  `json:"transcript"`
	TranscriptURL string  `json:"transcriptUrl"`
	ContentMarkup string  `json:"contentMarkup"`
	Author        string  `json:"author"`
	ImageURL      string  `json:"imageUrl"`
	MediaURL      string  `json:"mediaUrl"`
	MediaType     string  `json:"mediaType"`
	Duration      string  `json:"duration"`
	CanonicalKey  string  `json:"canonicalKey"`
	LastOpened    string  `json:"lastOpened"`
	Progress      float64 `json:"progress"`
	IsRead        bool    `json:"isRead"`
	Saved         bool    `json:"saved"`
	ContentText   string  `json:"contentText"`
	ID            int64   `json:"id"`
	FeedID        int64   `json:"feedId"`
	Title         string  `json:"title"`
	URL           string  `json:"url"`
	Summary       string  `json:"summary"`
	Published     string  `json:"published"`
}

type feedDocument struct {
	XMLName xml.Name
	Channel struct {
		Image struct {
			URL string `xml:"url"`
		} `xml:"image"`
		Title string     `xml:"title"`
		Items []feedItem `xml:"item"`
	} `xml:"channel"`
	Icon    string     `xml:"icon"`
	Logo    string     `xml:"logo"`
	Title   string     `xml:"title"`
	Entries []feedItem `xml:"entry"`
}
type feedItem struct {
	Transcripts []struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"https://podcastindex.org/namespace/1.0 transcript"`
	Author        feedAuthor      `xml:"author"`
	Creator       string          `xml:"creator"`
	MediaContents []mediaResource `xml:"http://search.yahoo.com/mrss/ content"`
	Thumbnails    []mediaResource `xml:"http://search.yahoo.com/mrss/ thumbnail"`
	MediaGroup    mediaGroup      `xml:"http://search.yahoo.com/mrss/ group"`
	Enclosures    []mediaResource `xml:"enclosure"`
	Duration      string          `xml:"http://www.itunes.com/dtds/podcast-1.0.dtd duration"`
	Encoded       string          `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	Title         string          `xml:"title"`

	Links []struct {
		Text string `xml:",chardata"`
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
		Type string `xml:"type,attr"`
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
	if err = migrateWorkspace(ctx, db); err != nil {
		return err
	}
	if err = migrateAutomation(ctx, db); err != nil {
		return err
	}
	if err = migrateQueue(ctx, db); err != nil {
		return err
	}
	if err = migrateOffline(ctx, db); err != nil {
		return err
	}
	if err = migratePodcast(ctx, db); err != nil {
		return err
	}
	if err = migrateRevisions(ctx, db); err != nil {
		return err
	}
	if err = migrateResearch(ctx, db); err != nil {
		return err
	}
	if err = migrateReminders(ctx, db); err != nil {
		return err
	}
	if err = migrateSync(ctx, db); err != nil {
		return err
	}
	return s.initSearch(ctx, db)
}

func (s *DatabaseService) ListFeeds() ([]Feed, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT id, url, CASE WHEN custom_title='' THEN title ELSE custom_title END, category,last_checked,last_error,paused,last_success,error_count,next_retry,last_new_article,icon_url,watch_url,watch_selector,watch_interval FROM feeds ORDER BY title, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	feeds := []Feed{}
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.URL, &f.Title, &f.Category, &f.LastChecked, &f.LastError, &f.Paused, &f.LastSuccess, &f.ErrorCount, &f.NextRetry, &f.LastNewArticle, &f.IconURL, &f.WatchURL, &f.WatchSelector, &f.WatchInterval); err != nil {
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
	rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a WHERE "+visibleArticle+" AND (?=0 OR a.feed_id=?) ORDER BY a.id DESC LIMIT 500", feedID, feedID)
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
	if address == savedPagesURL || address == documentsSourceURL || strings.HasPrefix(address, newsletterSourcePrefix) || strings.HasPrefix(address, siteWatchPrefix) {
		feeds, err := s.ListFeeds()
		if err != nil {
			return Feed{}, err
		}
		for _, f := range feeds {
			if f.URL == address {
				return f, nil
			}
		}
		return Feed{}, errors.New("save a page to create the Saved pages source")
	}
	address, err := resolveFeedAddress(address)
	if err != nil {
		return Feed{}, err
	}
	defer func() {
		if retErr != nil {
			var failures int
			_ = s.db.QueryRow("SELECT error_count FROM feeds WHERE url=?", address).Scan(&failures)
			shift := failures
			if shift > 6 {
				shift = 6
			}
			delay := time.Minute * time.Duration(1<<shift)
			_, _ = s.db.Exec("UPDATE feeds SET last_checked=?,last_error=?,error_count=error_count+1,next_retry=? WHERE url=?", time.Now().UTC().Format(time.RFC3339), retErr.Error(), time.Now().UTC().Add(delay).Format(time.RFC3339), address)
		}
	}()
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return Feed{}, errors.New("enter a valid HTTP or HTTPS feed URL")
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
		return Feed{}, fmt.Errorf("failed to fetch feed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Feed{}, fmt.Errorf("feed returned HTTP %d", response.StatusCode)
	}
	const maxSize = 5 << 20
	body, err := io.ReadAll(io.LimitReader(response.Body, maxSize+1))
	if err != nil {
		return Feed{}, err
	}
	if len(body) > maxSize {
		return Feed{}, errors.New("feed exceeds the 5 MB limit")
	}
	var doc feedDocument
	if err := xml.Unmarshal(body, &doc); err != nil {
		return Feed{}, fmt.Errorf("failed to parse feed XML: %w", err)
	}
	title, items := doc.Channel.Title, doc.Channel.Items
	switch doc.XMLName.Local {
	case "rss":
	case "feed":
		title, items = doc.Title, doc.Entries
	default:
		return Feed{}, errors.New("URL does not contain an RSS or Atom feed")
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
	icon := mediaURL(response.Request.URL, first(doc.Channel.Image.URL, doc.Icon, doc.Logo))
	if _, err = tx.ExecContext(ctx, "UPDATE feeds SET icon_url=? WHERE id=?", icon, f.ID); err != nil {
		return Feed{}, err
	}
	automationRules, err := automationRows(tx)
	if err != nil {
		return Feed{}, err
	}
	newArticles := 0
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
		var existing int
		var previousKey sql.NullString
		if err = tx.QueryRowContext(ctx, "SELECT count(*),MIN(canonical_key) FROM articles WHERE feed_id=? AND identity=?", f.ID, identity).Scan(&existing, &previousKey); err != nil {
			return Feed{}, err
		}
		summary := first(item.Encoded, item.Description, item.Summary, item.Content)
		media := extractMedia(item, response.Request.URL, link, summary)
		key := canonicalArticleKey(link, f.ID, identity)
		_, err = tx.ExecContext(ctx, `INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key,author,image_url,media_url,media_type,duration) VALUES(?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(feed_id,identity) DO UPDATE SET title=excluded.title,url=excluded.url,summary=excluded.summary,published=excluded.published,canonical_key=excluded.canonical_key,author=excluded.author,image_url=excluded.image_url,media_url=excluded.media_url,media_type=excluded.media_type,duration=excluded.duration`, f.ID, identity, first(item.Title, "Untitled"), link, summary, first(item.Date, item.Published, item.Updated), key, media.Author, media.ImageURL, media.MediaURL, media.MediaType, media.Duration)
		if err != nil {
			return Feed{}, err
		}
		transcriptURL := ""
		for _, transcript := range item.Transcripts {
			if transcript.Type == "text/vtt" || transcript.Type == "application/x-subrip" || transcript.Type == "text/plain" {
				transcriptURL = mediaURL(response.Request.URL, transcript.URL)
				if transcriptURL != "" {
					break
				}
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE articles SET transcript_url=? WHERE feed_id=? AND identity=?", transcriptURL, f.ID, identity); err != nil {
			return Feed{}, err
		}
		if previousKey.Valid {
			if err = reconcileReminderKey(ctx, tx, previousKey.String, key); err != nil {
				return Feed{}, err
			}
			if err = reconcilePodcastKey(ctx, tx, previousKey.String, key); err != nil {
				return Feed{}, err
			}
			if err = reconcileQueuedKey(ctx, tx, previousKey.String, key); err != nil {
				return Feed{}, err
			}
		}
		if existing == 0 {
			newArticles++
			var articleID int64
			if err = tx.QueryRowContext(ctx, "SELECT id FROM articles WHERE feed_id=? AND identity=?", f.ID, identity).Scan(&articleID); err != nil {
				return Feed{}, err
			}
			// A newly discovered copy belongs to the existing logical article.
			if _, err = tx.ExecContext(ctx, `UPDATE articles SET (is_read,saved,progress,content_text,content_markup,last_opened,transcript)=(
 SELECT is_read,saved,progress,content_text,content_markup,last_opened,transcript FROM articles source
 WHERE source.canonical_key=articles.canonical_key AND source.id!=articles.id
 ORDER BY source.last_opened DESC,source.id DESC LIMIT 1)
 WHERE id=? AND canonical_key!='' AND EXISTS(SELECT 1 FROM articles source WHERE source.canonical_key=articles.canonical_key AND source.id!=articles.id)`, articleID); err != nil {
				return Feed{}, err
			}
			for _, rule := range automationRules {
				if ruleMatches(rule, item.Title, summary, address) {
					if err = applyAutomation(ctx, tx, articleID, rule); err != nil {
						return Feed{}, err
					}
				}
			}
			var hidden bool
			if err = tx.QueryRowContext(ctx, "SELECT NOT ("+visibleArticle+") FROM articles a WHERE id=?", articleID).Scan(&hidden); err != nil {
				return Feed{}, err
			}
			if !hidden {
				if err = queueArticleNotifications(ctx, tx, articleID, f.ID, item.Title, summary); err != nil {
					return Feed{}, err
				}
			}
		}
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM reading_queue WHERE NOT EXISTS(SELECT 1 FROM articles WHERE articles.canonical_key=reading_queue.canonical_key)"); err != nil {
		return Feed{}, err
	}
	if newArticles > 0 {
		if _, err = tx.ExecContext(ctx, "UPDATE feeds SET last_new_article=? WHERE id=?", time.Now().UTC().Format(time.RFC3339), f.ID); err != nil {
			return Feed{}, err
		}
	}
	if _, err = tx.ExecContext(ctx, "UPDATE feeds SET last_checked=?,last_success=?,last_error='',error_count=0,next_retry='' WHERE id=?", time.Now().UTC().Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339), f.ID); err != nil {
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
	rows, err := s.db.Query("SELECT a.feed_id, COUNT(*) FROM articles a WHERE " + visibleArticle + " GROUP BY a.feed_id")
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
