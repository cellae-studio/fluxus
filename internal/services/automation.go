package services

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"
)

type AutomationRule struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	FeedURL      string `json:"feedUrl"`
	Keyword      string `json:"keyword"`
	Field        string `json:"field"`
	Action       string `json:"action"`
	CollectionID int64  `json:"collectionId"`
	Enabled      bool   `json:"enabled"`
}

func migrateAutomation(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS automation_rules(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE,feed_url TEXT NOT NULL,keyword TEXT NOT NULL,field TEXT NOT NULL,action TEXT NOT NULL,collection_id INTEGER NOT NULL DEFAULT 0,enabled INTEGER NOT NULL);
 CREATE TABLE IF NOT EXISTS article_visibility(canonical_key TEXT PRIMARY KEY,hidden INTEGER NOT NULL DEFAULT 1);`)
	return err
}
func validAutomation(r AutomationRule) bool {
	if strings.TrimSpace(r.Name) == "" || utf8.RuneCountInString(r.Name) > 80 || strings.TrimSpace(r.Keyword) == "" || utf8.RuneCountInString(r.Keyword) > 200 {
		return false
	}
	if r.FeedURL != "" {
		u, e := url.Parse(r.FeedURL)
		if e != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return false
		}
	}
	return (r.Field == "title" || r.Field == "any") && (r.Action == "read" || r.Action == "save" || r.Action == "hide" || (r.Action == "collection" && r.CollectionID > 0))
}
func automationRows(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]AutomationRule, error) {
	rows, err := tx.Query("SELECT id,name,feed_url,keyword,field,action,collection_id,enabled FROM automation_rules ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []AutomationRule{}
	for rows.Next() {
		var r AutomationRule
		if err = rows.Scan(&r.ID, &r.Name, &r.FeedURL, &r.Keyword, &r.Field, &r.Action, &r.CollectionID, &r.Enabled); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}
func (s *DatabaseService) ListAutomationRules() ([]AutomationRule, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	return automationRows(s.db)
}
func (s *DatabaseService) SaveAutomationRule(r AutomationRule) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Keyword = strings.TrimSpace(r.Keyword)
	if !validAutomation(r) {
		return errors.New("enter a name, keyword, valid field and action")
	}
	if r.Action != "collection" {
		r.CollectionID = 0
	} else {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM collections WHERE id=?", r.CollectionID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return errors.New("collection not found")
		}
	}
	_, err := s.db.Exec("INSERT INTO automation_rules(name,feed_url,keyword,field,action,collection_id,enabled) VALUES(?,?,?,?,?,?,?) ON CONFLICT(name) DO UPDATE SET feed_url=excluded.feed_url,keyword=excluded.keyword,field=excluded.field,action=excluded.action,collection_id=excluded.collection_id,enabled=excluded.enabled", r.Name, r.FeedURL, r.Keyword, r.Field, r.Action, r.CollectionID, r.Enabled)
	return err
}
func (s *DatabaseService) DeleteAutomationRule(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("DELETE FROM automation_rules WHERE id=?", id)
	return changed(result, err)
}
func ruleMatches(r AutomationRule, title, summary, address string) bool {
	if !r.Enabled || (r.FeedURL != "" && r.FeedURL != address) {
		return false
	}
	text := title
	if r.Field == "any" {
		text += " " + summary
	}
	return strings.Contains(strings.ToLower(text), strings.ToLower(r.Keyword))
}
func applyAutomation(ctx context.Context, tx *sql.Tx, id int64, r AutomationRule) error {
	switch r.Action {
	case "read", "save":
		column := "is_read"
		if r.Action == "save" {
			column = "saved"
		}
		_, err := tx.ExecContext(ctx, "UPDATE articles SET "+column+"=1 WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", id, id)
		return err
	case "hide":
		_, err := tx.ExecContext(ctx, "INSERT INTO article_visibility(canonical_key,hidden) SELECT canonical_key,1 FROM articles WHERE id=? ON CONFLICT(canonical_key) DO UPDATE SET hidden=1", id)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM notification_queue WHERE article_id IN (SELECT id FROM articles WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?)))", id, id)
		return err
	case "collection":
		_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO collection_articles(collection_id,article_id) SELECT ?,? WHERE EXISTS(SELECT 1 FROM collections WHERE id=?) AND NOT EXISTS(SELECT 1 FROM collection_articles ca JOIN articles a ON a.id=ca.article_id WHERE ca.collection_id=? AND a.canonical_key=(SELECT canonical_key FROM articles WHERE id=?))`, r.CollectionID, id, r.CollectionID, r.CollectionID, id)
		return err
	}
	return errors.New("invalid automation action")
}
func (s *DatabaseService) PreviewAutomationRule(id int64) (int, error) {
	return s.runAutomation(id, false)
}
func (s *DatabaseService) ApplyAutomationRule(id int64) (int, error) {
	return s.runAutomation(id, true)
}
func (s *DatabaseService) runAutomation(id int64, apply bool) (int, error) {
	if s.db == nil {
		return 0, errors.New("database is not initialized")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rules, err := automationRows(tx)
	if err != nil {
		return 0, err
	}
	var rule *AutomationRule
	for _, r := range rules {
		if r.ID == id {
			copy := r
			rule = &copy
			break
		}
	}
	if rule == nil {
		return 0, errors.New("rule not found")
	}
	rows, err := tx.Query("SELECT a.id,a.canonical_key,a.title,a.summary,f.url FROM articles a JOIN feeds f ON f.id=a.feed_id ORDER BY a.id")
	if err != nil {
		return 0, err
	}
	ids := []int64{}
	seen := map[string]bool{}
	for rows.Next() {
		var aid int64
		var key, title, summary, address string
		if err = rows.Scan(&aid, &key, &title, &summary, &address); err != nil {
			rows.Close()
			return 0, err
		}
		if ruleMatches(*rule, title, summary, address) && !seen[key] {
			ids = append(ids, aid)
			seen[key] = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	if apply {
		for _, aid := range ids {
			if err = applyAutomation(context.Background(), tx, aid, *rule); err != nil {
				return 0, err
			}
		}
	}
	return len(ids), tx.Commit()
}

const visibleArticle = `NOT EXISTS(SELECT 1 FROM article_visibility visibility WHERE visibility.canonical_key=a.canonical_key AND visibility.hidden=1)`

func (s *DatabaseService) HiddenArticles() ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT " + articleColumns + " FROM articles a WHERE NOT (" + visibleArticle + ") ORDER BY a.id DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	return readArticles(rows)
}
func (s *DatabaseService) RestoreHiddenArticle(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	_, err := s.db.Exec("DELETE FROM article_visibility WHERE canonical_key=(SELECT canonical_key FROM articles WHERE id=?)", id)
	return err
}
