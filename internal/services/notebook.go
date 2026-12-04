package services

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

type Collection struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Count    int64  `json:"count"`
	Selected bool   `json:"selected"`
}
type ArticleNote struct {
	UID       string `json:"uid,omitempty"`
	ID        int64  `json:"id"`
	ArticleID int64  `json:"articleId"`
	Quote     string `json:"quote"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
}
type collectionEntry struct {
	CollectionID int64 `json:"collectionId"`
	ArticleID    int64 `json:"articleId"`
}

func migrateNotebook(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS collections(id INTEGER PRIMARY KEY,name TEXT NOT NULL UNIQUE);
 CREATE TABLE IF NOT EXISTS collection_articles(collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,PRIMARY KEY(collection_id,article_id));
 CREATE TABLE IF NOT EXISTS article_notes(id INTEGER PRIMARY KEY,article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,quote TEXT NOT NULL,text TEXT NOT NULL,created_at TEXT NOT NULL);
 CREATE INDEX IF NOT EXISTS notes_article ON article_notes(article_id);
 CREATE INDEX IF NOT EXISTS collections_article ON collection_articles(article_id);`)
	if err != nil {
		return err
	}
	if err = migrateNoteIdentity(ctx, db); err != nil {
		return err
	}
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(saved_views)")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, kind string
		var def sql.NullString
		if err = rows.Scan(&cid, &name, &kind, &notnull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "collection_id" {
			found = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !found {
		_, err = db.ExecContext(ctx, "ALTER TABLE saved_views ADD COLUMN collection_id INTEGER NOT NULL DEFAULT 0")
	}
	return err
}

func migrateNoteIdentity(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(article_notes)")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, kind string
		var value sql.NullString
		if err = rows.Scan(&cid, &name, &kind, &notnull, &value, &pk); err != nil {
			rows.Close()
			return err
		}
		found = found || name == "uid"
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !found {
		if _, err = db.ExecContext(ctx, "ALTER TABLE article_notes ADD COLUMN uid TEXT NOT NULL DEFAULT ''"); err != nil {
			return err
		}
	}
	_, err = db.ExecContext(ctx, `UPDATE article_notes SET uid=lower(hex(randomblob(16))) WHERE uid='';
 CREATE UNIQUE INDEX IF NOT EXISTS notes_uid ON article_notes(uid);
 CREATE TRIGGER IF NOT EXISTS notes_assign_uid AFTER INSERT ON article_notes WHEN NEW.uid='' BEGIN UPDATE article_notes SET uid=lower(hex(randomblob(16))) WHERE id=NEW.id; END;`)
	return err
}

func validNoteUID(uid string) bool {
	if (len(uid) != 32 && len(uid) != 64) || uid != strings.ToLower(uid) {
		return false
	}
	_, err := hex.DecodeString(uid)
	return err == nil
}

// Legacy backups receive an identity once, then preserve it through every edit.
func legacyNoteUID(note ArticleNote) string {
	key := fmt.Sprintf("%d\x00%d\x00%s\x00%s\x00%s", note.ID, note.ArticleID, note.CreatedAt, note.Quote, note.Text)
	digest := sha256.Sum256([]byte(key))
	return hex.EncodeToString(digest[:])
}
func validCollectionName(name string) bool {
	return strings.TrimSpace(name) != "" && utf8.RuneCountInString(name) <= 80
}
func (s *DatabaseService) CreateCollection(name string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	name = strings.TrimSpace(name)
	if !validCollectionName(name) {
		return errors.New("collection name must be 1–80 characters")
	}
	_, err := s.db.Exec("INSERT INTO collections(name) VALUES(?)", name)
	return err
}
func (s *DatabaseService) RenameCollection(id int64, name string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	name = strings.TrimSpace(name)
	if !validCollectionName(name) {
		return errors.New("collection name must be 1–80 characters")
	}
	result, err := s.db.Exec("UPDATE collections SET name=? WHERE id=?", name, id)
	return changed(result, err)
}
func (s *DatabaseService) DeleteCollection(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE automation_rules SET enabled=0 WHERE collection_id=?", id); err != nil {
		return err
	}
	// Saved views keep their other filters after the collection is removed.
	if _, err = tx.Exec("UPDATE saved_views SET collection_id=0 WHERE collection_id=?", id); err != nil {
		return err
	}
	result, err := tx.Exec("DELETE FROM collections WHERE id=?", id)
	if err = changed(result, err); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *DatabaseService) ListCollections(articleID int64) ([]Collection, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query(`SELECT c.id,c.name,
 (SELECT COUNT(DISTINCT CASE WHEN a.canonical_key='' THEN CAST(a.id AS TEXT) ELSE a.canonical_key END) FROM collection_articles ca JOIN articles a ON a.id=ca.article_id WHERE ca.collection_id=c.id AND `+visibleArticle+`),
 EXISTS(SELECT 1 FROM collection_articles ca JOIN articles a ON a.id=ca.article_id WHERE ca.collection_id=c.id AND (a.id=? OR (a.canonical_key!='' AND a.canonical_key=(SELECT canonical_key FROM articles WHERE id=?))))
 FROM collections c ORDER BY c.name`, articleID, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Collection{}
	for rows.Next() {
		var c Collection
		if err = rows.Scan(&c.ID, &c.Name, &c.Count, &c.Selected); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
func (s *DatabaseService) SetArticleCollection(articleID, collectionID int64, selected bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err = tx.QueryRow("SELECT count(*) FROM articles WHERE id=?", articleID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errors.New("article not found")
	}
	if err = tx.QueryRow("SELECT count(*) FROM collections WHERE id=?", collectionID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return errors.New("collection not found")
	}
	// A logical article has one membership, even when several feeds contain copies.
	if _, err = tx.Exec(`DELETE FROM collection_articles WHERE collection_id=? AND article_id IN (SELECT id FROM articles WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?)))`, collectionID, articleID, articleID); err != nil {
		return err
	}
	if selected {
		if _, err = tx.Exec("INSERT INTO collection_articles(collection_id,article_id) VALUES(?,?)", collectionID, articleID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *DatabaseService) ListArticleNotes(articleID int64) ([]ArticleNote, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query(`SELECT id,article_id,quote,text,created_at,uid FROM article_notes WHERE article_id IN (SELECT id FROM articles WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))) ORDER BY id DESC`, articleID, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []ArticleNote{}
	for rows.Next() {
		var n ArticleNote
		if err = rows.Scan(&n.ID, &n.ArticleID, &n.Quote, &n.Text, &n.CreatedAt, &n.UID); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}
func validNote(quote, text string) bool {
	return (strings.TrimSpace(quote) != "" || strings.TrimSpace(text) != "") && utf8.RuneCountInString(quote) <= 2000 && utf8.RuneCountInString(text) <= 10000
}
func (s *DatabaseService) AddArticleNote(articleID int64, quote, text string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	quote = strings.TrimSpace(quote)
	text = strings.TrimSpace(text)
	if !validNote(quote, text) {
		return errors.New("add a note or quote (quote: 2,000 characters; note: 10,000)")
	}
	_, err := s.db.Exec("INSERT INTO article_notes(article_id,quote,text,created_at) VALUES(?,?,?,?)", articleID, quote, text, time.Now().UTC().Format(time.RFC3339))
	return err
}
func (s *DatabaseService) UpdateArticleNote(id int64, text string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 10000 {
		return errors.New("note exceeds 10,000 characters")
	}
	result, err := s.db.Exec("UPDATE article_notes SET text=? WHERE id=? AND (quote!='' OR ?!='')", text, id, text)
	return changed(result, err)
}
func (s *DatabaseService) DeleteArticleNote(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("DELETE FROM article_notes WHERE id=?", id)
	return changed(result, err)
}

func (s *DatabaseService) MarkCollectionRead(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	_, err := s.db.Exec(`WITH targets AS (SELECT a.id,a.canonical_key FROM articles a JOIN collection_articles ca ON ca.article_id=a.id WHERE ca.collection_id=?) UPDATE articles SET is_read=1 WHERE id IN (SELECT id FROM targets) OR (canonical_key!='' AND canonical_key IN (SELECT canonical_key FROM targets))`, id)
	return err
}

// Transfer annotations before feed cascades remove their physical article rows.
// A surviving copy must be outside the entire deletion batch.
func preserveNotebookCopies(tx *sql.Tx, feedIDs []int64) error {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(feedIDs)), ",")
	args := make([]any, 0, len(feedIDs)*2)
	for _, id := range feedIDs {
		args = append(args, id)
	}
	for _, id := range feedIDs {
		args = append(args, id)
	}
	rows, err := tx.Query(`SELECT original.id,(SELECT MIN(copy.id) FROM articles copy WHERE copy.canonical_key=original.canonical_key AND copy.feed_id NOT IN (`+placeholders+`)) FROM articles original WHERE original.feed_id IN (`+placeholders+`) AND original.canonical_key!=''`, args...)
	if err != nil {
		return err
	}
	type transfer struct{ from, to int64 }
	moves := []transfer{}
	for rows.Next() {
		var original int64
		var survivor sql.NullInt64
		if err = rows.Scan(&original, &survivor); err != nil {
			rows.Close()
			return err
		}
		if survivor.Valid {
			moves = append(moves, transfer{original, survivor.Int64})
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for _, move := range moves {
		if _, err = tx.Exec("INSERT OR IGNORE INTO collection_articles(collection_id,article_id) SELECT collection_id,? FROM collection_articles WHERE article_id=?", move.to, move.from); err != nil {
			return err
		}
		if _, err = tx.Exec("UPDATE article_notes SET article_id=? WHERE article_id=?", move.to, move.from); err != nil {
			return err
		}
	}
	return nil
}
