package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func migrateQueue(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS reading_queue(canonical_key TEXT PRIMARY KEY,position INTEGER NOT NULL)")
	return err
}
func (s *DatabaseService) ListReadingQueue() ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT " + articleColumns + " FROM reading_queue q JOIN articles a ON a.id=(SELECT MIN(id) FROM articles copy WHERE copy.canonical_key=q.canonical_key) ORDER BY q.position,q.canonical_key")
	if err != nil {
		return nil, err
	}
	return readArticles(rows)
}
func (s *DatabaseService) EnqueueArticle(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var key string
	if err = tx.QueryRow("SELECT canonical_key FROM articles WHERE id=?", id).Scan(&key); err != nil {
		return err
	}
	var count int
	var existing bool
	if err = tx.QueryRow("SELECT count(*),EXISTS(SELECT 1 FROM reading_queue WHERE canonical_key=?) FROM reading_queue", key).Scan(&count, &existing); err != nil {
		return err
	}
	if existing {
		return tx.Commit()
	}
	if count >= 5000 {
		return errors.New("queue is limited to 5,000 stories")
	}
	if _, err = tx.Exec("INSERT OR IGNORE INTO reading_queue(canonical_key,position) VALUES(?,(SELECT COALESCE(MAX(position),-1)+1 FROM reading_queue))", key); err != nil {
		return err
	}
	return tx.Commit()
}

// Keep the queue attached when a feed changes the URL of a stable GUID.
// At capacity, retain an existing copy rather than automatically adding another key.
func reconcileQueuedKey(ctx context.Context, tx *sql.Tx, oldKey, newKey string) error {
	if oldKey == newKey {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO reading_queue(canonical_key,position)
 SELECT ?,CASE WHEN EXISTS(SELECT 1 FROM articles WHERE canonical_key=?)
 THEN (SELECT COALESCE(MAX(position),-1)+1 FROM reading_queue) ELSE position END
 FROM reading_queue WHERE canonical_key=?
 AND ((SELECT count(*) FROM reading_queue)<5000 OR NOT EXISTS(SELECT 1 FROM articles WHERE canonical_key=?))`, newKey, oldKey, oldKey, oldKey)
	return err
}
func (s *DatabaseService) RemoveQueuedArticle(key string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	_, err := s.db.Exec("DELETE FROM reading_queue WHERE canonical_key=?", key)
	return err
}
func (s *DatabaseService) ReorderReadingQueue(keys []string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if len(keys) > 5000 {
		return errors.New("queue is too long")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	existing, err := queueKeys(tx)
	if err != nil {
		return err
	}
	if len(existing) != len(keys) {
		return errors.New("queue changed; reload before reordering")
	}
	allowed := map[string]bool{}
	for _, key := range existing {
		allowed[key] = true
	}
	for i, key := range keys {
		if !allowed[key] {
			return errors.New("queue changed or contains duplicate stories")
		}
		delete(allowed, key)
		if _, err = tx.Exec("UPDATE reading_queue SET position=? WHERE canonical_key=?", i, key); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func queueKeys(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]string, error) {
	rows, err := tx.Query("SELECT canonical_key FROM reading_queue ORDER BY position,canonical_key")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []string{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return nil, err
		}
		result = append(result, key)
	}
	return result, rows.Err()
}
func validateQueueKeys(keys []string) error {
	if len(keys) > 5000 {
		return errors.New("queue is too long")
	}
	seen := map[string]bool{}
	for _, key := range keys {
		if strings.TrimSpace(key) == "" || len(key) > 8192 || seen[key] {
			return errors.New("invalid queue entry")
		}
		seen[key] = true
	}
	return nil
}
