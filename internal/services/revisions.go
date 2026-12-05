package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

type ArticleVersion struct {
	Hash       string `json:"hash"`
	Title      string `json:"title"`
	Text       string `json:"text"`
	CapturedAt string `json:"capturedAt"`
}

func migrateRevisions(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS article_versions(logical_key TEXT NOT NULL,hash TEXT NOT NULL,title TEXT NOT NULL,text TEXT NOT NULL,captured_at TEXT NOT NULL,PRIMARY KEY(logical_key,hash));CREATE INDEX IF NOT EXISTS versions_date ON article_versions(captured_at)`)
	return err
}
func versionHash(title, text string) string {
	hash := sha256.Sum256([]byte(title + "\x00" + text))
	return hex.EncodeToString(hash[:])
}
func revisionKey(address, feedURL, identity string) string {
	if address != "" {
		return canonicalArticleKey(address, 1, identity)
	}
	return feedURL + "\x00" + identity
}
func recordArticleVersions(tx *sql.Tx, key, title, oldText, newText string) error {
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	if oldText != "" {
		if _, err := tx.Exec("INSERT OR IGNORE INTO article_versions(logical_key,hash,title,text,captured_at) VALUES(?,?,?,?,?)", key, versionHash(title, oldText), title, oldText, now); err != nil {
			return err
		}
	}
	if oldText == newText {
		if oldText == "" {
			return nil
		}
	} else {
		if _, err := tx.Exec(`INSERT INTO article_versions(logical_key,hash,title,text,captured_at) VALUES(?,?,?,?,?) ON CONFLICT(logical_key,hash) DO UPDATE SET captured_at=excluded.captured_at`, key, versionHash(title, newText), title, newText, time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("DELETE FROM article_versions WHERE logical_key=? AND hash NOT IN (SELECT hash FROM article_versions WHERE logical_key=? ORDER BY captured_at DESC,rowid DESC LIMIT 5)", key, key); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM article_versions WHERE rowid IN (SELECT rowid FROM (SELECT rowid,SUM(length(CAST(text AS BLOB))) OVER(ORDER BY captured_at DESC,rowid DESC) AS bytes FROM article_versions) WHERE bytes>?)`, 50<<20)
	return err
}
func (s *DatabaseService) ArticleVersions(id int64) ([]ArticleVersion, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	var address, feedURL, identity string
	if err := s.db.QueryRow("SELECT a.url,f.url,a.identity FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE a.id=?", id).Scan(&address, &feedURL, &identity); err != nil {
		return nil, err
	}
	rows, err := s.db.Query("SELECT hash,title,text,captured_at FROM article_versions WHERE logical_key=? ORDER BY captured_at DESC,rowid DESC LIMIT 5", revisionKey(address, feedURL, identity))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ArticleVersion{}
	for rows.Next() {
		var version ArticleVersion
		if err = rows.Scan(&version.Hash, &version.Title, &version.Text, &version.CapturedAt); err != nil {
			return nil, err
		}
		result = append(result, version)
	}
	return result, rows.Err()
}
