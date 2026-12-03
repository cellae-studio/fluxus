package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

type SavedView struct {
	CollectionID int64   `json:"collectionId"`
	Kind         string  `json:"kind"`
	ID           int64   `json:"id"`
	Name         string  `json:"name"`
	FeedID       int64   `json:"feedId"`
	Category     *string `json:"category"`
	Mode         string  `json:"mode"`
	Query        string  `json:"query"`
	Deduplicate  bool    `json:"deduplicate"`
}

func migrateWorkspace(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS articles_canonical ON articles(canonical_key)"); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS saved_views(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE,feed_id INTEGER NOT NULL DEFAULT 0,category TEXT,mode TEXT NOT NULL,query TEXT NOT NULL,deduplicate INTEGER NOT NULL DEFAULT 1);
 CREATE TABLE IF NOT EXISTS notification_rules(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE,feed_id INTEGER NOT NULL DEFAULT 0,keyword TEXT NOT NULL,enabled INTEGER NOT NULL DEFAULT 1);
 CREATE TABLE IF NOT EXISTS notification_queue(id INTEGER PRIMARY KEY,article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,rule_name TEXT NOT NULL,created_at TEXT NOT NULL);`)
	if err != nil {
		return err
	}
	if err = migrateViewKind(ctx, db); err != nil {
		return err
	}
	if err = migrateNotebook(ctx, db); err != nil {
		return err
	}
	rows, err := db.QueryContext(ctx, "SELECT id,feed_id,identity,url FROM articles WHERE canonical_key=''")
	if err != nil {
		return err
	}
	type oldArticle struct {
		id, feedID        int64
		identity, address string
	}
	old := []oldArticle{}
	for rows.Next() {
		var a oldArticle
		if err = rows.Scan(&a.id, &a.feedID, &a.identity, &a.address); err != nil {
			rows.Close()
			return err
		}
		old = append(old, a)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, a := range old {
		if _, err = tx.ExecContext(ctx, "UPDATE articles SET canonical_key=? WHERE id=?", canonicalArticleKey(a.address, a.feedID, a.identity), a.id); err != nil {
			return err
		}
	}
	// Existing libraries may already contain read/saved copies before keys existed.
	// Preserve either flag when selecting a representative from the old records.
	if len(old) > 0 {
		if _, err = tx.ExecContext(ctx, `UPDATE articles SET
 is_read=(SELECT MAX(other.is_read) FROM articles other WHERE other.canonical_key=articles.canonical_key),
 saved=(SELECT MAX(other.saved) FROM articles other WHERE other.canonical_key=articles.canonical_key)
 WHERE canonical_key!=''`); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func canonicalArticleKey(address string, feedID int64, identity string) string {
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Sprintf("feed:%d:%s", feedID, identity)
	}
	u.Fragment = ""
	u.Host = strings.ToLower(u.Host)
	u.Host = strings.TrimPrefix(u.Host, "www.")
	u.Host = strings.TrimSuffix(strings.TrimSuffix(u.Host, ":443"), ":80")
	values := u.Query()
	for key := range values {
		if strings.HasPrefix(strings.ToLower(key), "utm_") || key == "fbclid" || key == "gclid" {
			values.Del(key)
		}
	}
	u.RawQuery = values.Encode()
	// Trim literal separators, preserving escaped separators such as %2F.
	u.RawPath = strings.TrimRight(u.EscapedPath(), "/")
	u.Path, _ = url.PathUnescape(u.RawPath)
	u.Scheme = "https"
	return u.String()
}
func (s *DatabaseService) Article(id int64) (Article, error) {
	if s.db == nil {
		return Article{}, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a WHERE id=?", id)
	if err != nil {
		return Article{}, err
	}
	items, err := readArticles(rows)
	if err != nil {
		return Article{}, err
	}
	if len(items) == 0 {
		return Article{}, errors.New("article not found")
	}
	return items[0], nil
}
func (s *DatabaseService) OpenArticle(id int64) (Article, error) {
	if s.db == nil {
		return Article{}, errors.New("database is not initialized")
	}
	result, err := s.db.Exec("UPDATE articles SET last_opened=?,is_read=1 WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", time.Now().UTC().Format(time.RFC3339Nano), id, id)
	if err = changed(result, err); err != nil {
		return Article{}, err
	}
	if err = s.SetArticleRead(id, true); err != nil {
		return Article{}, err
	}
	return s.Article(id)
}
func (s *DatabaseService) SaveReadingPosition(id int64, progress float64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if math.IsNaN(progress) || math.IsInf(progress, 0) || progress < 0 || progress > 1 {
		return errors.New("invalid reading position")
	}
	result, err := s.db.Exec("UPDATE articles SET progress=? WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", progress, id, id)
	return changed(result, err)
}
func (s *DatabaseService) ListSavedViews() ([]SavedView, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT id,name,feed_id,category,mode,query,deduplicate,kind,collection_id FROM saved_views ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []SavedView{}
	for rows.Next() {
		var v SavedView
		if err = rows.Scan(&v.ID, &v.Name, &v.FeedID, &v.Category, &v.Mode, &v.Query, &v.Deduplicate, &v.Kind, &v.CollectionID); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (s *DatabaseService) SaveView(view SavedView) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if view.Kind == "" {
		view.Kind = "all"
	}
	if !validContentKind(view.Kind) {
		return errors.New("invalid content kind")
	}
	if view.CollectionID < 0 {
		return errors.New("invalid collection")
	}
	if view.CollectionID > 0 {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM collections WHERE id=?", view.CollectionID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return errors.New("collection not found")
		}
	}
	view.Name = strings.TrimSpace(view.Name)
	if view.Name == "" || utf8.RuneCountInString(view.Name) > 80 || len(view.Query) > 500 || view.FeedID < 0 {
		return errors.New("invalid view name or query")
	}
	if view.Mode != "all" && view.Mode != "unread" && view.Mode != "saved" && view.Mode != "history" {
		return errors.New("invalid view mode")
	}
	if view.Category != nil {
		category, err := validateCategory(*view.Category)
		if err != nil {
			return err
		}
		view.Category = &category
	}
	if view.FeedID > 0 {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM feeds WHERE id=?", view.FeedID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return errors.New("feed for saved view not found")
		}
	}
	_, err := s.db.Exec("INSERT INTO saved_views(name,feed_id,category,mode,query,deduplicate,kind,collection_id) VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET feed_id=excluded.feed_id,category=excluded.category,mode=excluded.mode,query=excluded.query,deduplicate=excluded.deduplicate,kind=excluded.kind,collection_id=excluded.collection_id", view.Name, view.FeedID, view.Category, view.Mode, view.Query, view.Deduplicate, view.Kind, view.CollectionID)
	return err
}
func (s *DatabaseService) DeleteSavedView(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("DELETE FROM saved_views WHERE id=?", id)
	return changed(result, err)
}
