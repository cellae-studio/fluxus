package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func migrateLibrary(ctx context.Context, db *sql.DB) error {
	for _, table := range []struct {
		name    string
		columns map[string]string
	}{
		{"feeds", map[string]string{"watch_url": "TEXT NOT NULL DEFAULT ''", "watch_selector": "TEXT NOT NULL DEFAULT ''", "watch_interval": "INTEGER NOT NULL DEFAULT 0", "icon_url": "TEXT NOT NULL DEFAULT ''", "last_new_article": "TEXT NOT NULL DEFAULT ''", "paused": "INTEGER NOT NULL DEFAULT 0", "last_success": "TEXT NOT NULL DEFAULT ''", "error_count": "INTEGER NOT NULL DEFAULT 0", "next_retry": "TEXT NOT NULL DEFAULT ''", "custom_title": "TEXT NOT NULL DEFAULT ''", "last_checked": "TEXT NOT NULL DEFAULT ''", "last_error": "TEXT NOT NULL DEFAULT ''"}},
		{"articles", map[string]string{"transcript": "TEXT NOT NULL DEFAULT ''", "transcript_url": "TEXT NOT NULL DEFAULT ''", "content_markup": "TEXT NOT NULL DEFAULT ''", "author": "TEXT NOT NULL DEFAULT ''", "image_url": "TEXT NOT NULL DEFAULT ''", "media_url": "TEXT NOT NULL DEFAULT ''", "media_type": "TEXT NOT NULL DEFAULT 'article'", "duration": "TEXT NOT NULL DEFAULT ''", "canonical_key": "TEXT NOT NULL DEFAULT ''", "last_opened": "TEXT NOT NULL DEFAULT ''", "progress": "REAL NOT NULL DEFAULT 0", "is_read": "INTEGER NOT NULL DEFAULT 0", "saved": "INTEGER NOT NULL DEFAULT 0", "content_text": "TEXT NOT NULL DEFAULT ''"}},
	} {
		rows, err := db.QueryContext(ctx, "PRAGMA table_info("+table.name+")")
		if err != nil {
			return err
		}
		existing := map[string]bool{}
		for rows.Next() {
			var cid, notnull, pk int
			var name, kind string
			var def sql.NullString
			if err = rows.Scan(&cid, &name, &kind, &notnull, &def, &pk); err != nil {
				rows.Close()
				return err
			}
			existing[name] = true
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for name, definition := range table.columns {
			if !existing[name] {
				if _, err = db.ExecContext(ctx, "ALTER TABLE "+table.name+" ADD COLUMN "+name+" "+definition); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
func (s *DatabaseService) SetArticleRead(id int64, read bool) error {
	return s.updateArticle("is_read", id, read)
}
func (s *DatabaseService) SetArticleSaved(id int64, saved bool) error {
	return s.updateArticle("saved", id, saved)
}
func (s *DatabaseService) updateArticle(column string, id int64, value bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("UPDATE articles SET "+column+"=? WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", value, id, id)
	return changed(result, err)
}
func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("record not found")
	}
	return nil
}
func (s *DatabaseService) MarkFeedRead(id int64) error {
	return s.MarkLibraryRead(id, nil)
}

const articleColumns = `a.id,a.feed_id,a.title,a.url,a.summary,a.published,a.is_read,a.saved,a.content_text,a.canonical_key,a.last_opened,a.progress,a.author,a.image_url,a.media_url,a.media_type,a.duration,a.content_markup,a.transcript,a.transcript_url`

func readArticles(rows *sql.Rows) ([]Article, error) {
	defer rows.Close()
	result := []Article{}
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &a.Summary, &a.Published, &a.IsRead, &a.Saved, &a.ContentText, &a.CanonicalKey, &a.LastOpened, &a.Progress, &a.Author, &a.ImageURL, &a.MediaURL, &a.MediaType, &a.Duration, &a.ContentMarkup, &a.Transcript, &a.TranscriptURL); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// Library applies all filters before limiting results. Offset supports paging.
func (s *DatabaseService) Library(feedID int64, category *string, mode string, query string, offset int) ([]Article, error) {
	return s.LibraryView(feedID, category, mode, query, offset, false)
}
func (s *DatabaseService) LibraryView(feedID int64, category *string, mode string, query string, offset int, deduplicate bool) ([]Article, error) {
	return s.LibraryMedia(feedID, category, mode, query, offset, deduplicate, "all")
}
func (s *DatabaseService) LibraryMedia(feedID int64, category *string, mode string, query string, offset int, deduplicate bool, kind string) ([]Article, error) {
	return s.LibraryCollection(feedID, category, mode, query, offset, deduplicate, kind, 0)
}
func (s *DatabaseService) LibraryCollection(feedID int64, category *string, mode string, query string, offset int, deduplicate bool, kind string, collectionID int64) ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	if !validContentKind(kind) {
		return nil, errors.New("invalid content kind")
	}
	if collectionID < 0 {
		return nil, errors.New("invalid collection")
	}
	if offset < 0 {
		return nil, fmt.Errorf("invalid page offset")
	}
	if mode != "all" && mode != "unread" && mode != "saved" && mode != "history" {
		return nil, fmt.Errorf("invalid view mode")
	}
	sqlQuery := `SELECT ` + articleColumns + ` FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE (?=0 OR a.feed_id=?) AND (? IS NULL OR f.category=?) AND (?!='unread' OR a.is_read=0) AND (?!='saved' OR a.saved=1) AND (?!='history' OR a.last_opened!='')`
	sqlQuery += " AND " + visibleArticle
	args := []any{feedID, feedID, category, category, mode, mode, mode}
	if collectionID > 0 {
		sqlQuery += ` AND EXISTS(SELECT 1 FROM collection_articles ca JOIN articles member ON member.id=ca.article_id WHERE ca.collection_id=? AND (member.id=a.id OR (a.canonical_key!='' AND member.canonical_key=a.canonical_key)))`
		args = append(args, collectionID)
	}
	if kind != "all" {
		sqlQuery += " AND a.media_type=?"
		args = append(args, kind)
	}
	query = strings.TrimSpace(query)
	if len(query) > 500 {
		return nil, errors.New("search query must be 500 bytes or fewer")
	}
	if strings.HasPrefix(query, "author:") {
		values, err := s.authorValues(strings.TrimPrefix(query, "author:"))
		if err != nil {
			return nil, err
		}
		if len(values) == 0 {
			sqlQuery += " AND 0"
		} else {
			sqlQuery += " AND a.author IN (" + strings.TrimSuffix(strings.Repeat("?,", len(values)), ",") + ")"
			for _, value := range values {
				args = append(args, value)
			}
		}
	} else if query != "" {
		terms, err := topicSearchTerms(query)
		if err != nil {
			return nil, err
		}
		conditions := []string{}
		for _, term := range terms {
			if s.fts {
				conditions = append(conditions, `(a.id IN (SELECT rowid FROM transcripts_search WHERE transcripts_search MATCH ?) OR a.id IN (SELECT rowid FROM articles_search WHERE articles_search MATCH ?) OR EXISTS(SELECT 1 FROM article_notes n JOIN articles owner ON owner.id=n.article_id WHERE (owner.id=a.id OR (a.canonical_key!='' AND owner.canonical_key=a.canonical_key)) AND n.id IN (SELECT rowid FROM notes_search WHERE notes_search MATCH ?)))`)
				args = append(args, searchTerms(term), searchTerms(term), searchTerms(term))
			} else {
				conditions = append(conditions, `(a.transcript LIKE ? ESCAPE '\' OR a.title LIKE ? ESCAPE '\' OR a.summary LIKE ? ESCAPE '\' OR a.content_text LIKE ? ESCAPE '\' OR EXISTS(SELECT 1 FROM article_notes n JOIN articles owner ON owner.id=n.article_id WHERE (owner.id=a.id OR (a.canonical_key!='' AND owner.canonical_key=a.canonical_key)) AND (n.quote LIKE ? ESCAPE '\' OR n.text LIKE ? ESCAPE '\')))`)
				pattern := "%" + escapeLike(term) + "%"
				args = append(args, pattern, pattern, pattern, pattern, pattern, pattern)
			}
		}
		sqlQuery += " AND (" + strings.Join(conditions, " OR ") + ")"
	}

	if deduplicate {
		sqlQuery = strings.Replace(sqlQuery, "SELECT "+articleColumns, "WITH matching AS (SELECT a.id,ROW_NUMBER() OVER(PARTITION BY CASE WHEN a.canonical_key='' THEN CAST(a.id AS TEXT) ELSE a.canonical_key END ORDER BY a.id DESC) AS duplicate_rank", 1) + ") SELECT " + articleColumns + " FROM articles a JOIN matching m ON m.id=a.id WHERE m.duplicate_rank=1"
	}
	if mode == "history" {
		sqlQuery += ` ORDER BY a.last_opened DESC,a.id DESC LIMIT 100 OFFSET ?`
	} else {
		sqlQuery += ` ORDER BY a.id DESC LIMIT 100 OFFSET ?`
	}
	args = append(args, offset)
	rows, err := s.db.Query(sqlQuery, args...)
	if err != nil {
		return nil, err
	}
	return readArticles(rows)
}
func escapeLike(s string) string {
	result := ""
	for _, r := range s {
		if r == '%' || r == '_' || r == '\\' {
			result += "\\"
		}
		result += string(r)
	}
	return result
}

func (s *DatabaseService) MarkLibraryRead(feedID int64, category *string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	_, err := s.db.Exec(`WITH targets AS (
 SELECT id,canonical_key FROM articles WHERE (?=0 OR feed_id=?) AND feed_id IN (SELECT id FROM feeds WHERE ? IS NULL OR category=?)
 ) UPDATE articles SET is_read=1 WHERE id IN (SELECT id FROM targets) OR (canonical_key!='' AND canonical_key IN (SELECT canonical_key FROM targets WHERE canonical_key!=''))`, feedID, feedID, category, category)
	return err
}
