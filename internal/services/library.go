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
		{"feeds", map[string]string{"custom_title": "TEXT NOT NULL DEFAULT ''", "last_checked": "TEXT NOT NULL DEFAULT ''", "last_error": "TEXT NOT NULL DEFAULT ''"}},
		{"articles", map[string]string{"is_read": "INTEGER NOT NULL DEFAULT 0", "saved": "INTEGER NOT NULL DEFAULT 0", "content_text": "TEXT NOT NULL DEFAULT ''"}},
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
	result, err := s.db.Exec("UPDATE articles SET "+column+"=? WHERE id=?", value, id)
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
		return errors.New("kayıt bulunamadı")
	}
	return nil
}
func (s *DatabaseService) MarkFeedRead(id int64) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	_, err := s.db.Exec("UPDATE articles SET is_read=1 WHERE (?=0 OR feed_id=?)", id, id)
	return err
}

const articleColumns = `a.id,a.feed_id,a.title,a.url,a.summary,a.published,a.is_read,a.saved,a.content_text`

func readArticles(rows *sql.Rows) ([]Article, error) {
	defer rows.Close()
	result := []Article{}
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &a.Summary, &a.Published, &a.IsRead, &a.Saved, &a.ContentText); err != nil {
			return nil, err
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// Library applies all filters before limiting results. Offset supports paging.
func (s *DatabaseService) Library(feedID int64, category *string, mode string, query string, offset int) ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	if offset < 0 {
		return nil, fmt.Errorf("geçersiz sayfa")
	}
	if mode != "all" && mode != "unread" && mode != "saved" {
		return nil, fmt.Errorf("geçersiz görünüm")
	}
	sqlQuery := `SELECT ` + articleColumns + ` FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE (?=0 OR a.feed_id=?) AND (? IS NULL OR f.category=?) AND (?!='unread' OR a.is_read=0) AND (?!='saved' OR a.saved=1)`
	args := []any{feedID, feedID, category, category, mode, mode}
	query = strings.TrimSpace(query)
	if len(query) > 500 {
		return nil, errors.New("arama en fazla 500 bayt olabilir")
	}
	if query != "" {
		if s.fts {
			sqlQuery += ` AND a.id IN (SELECT rowid FROM articles_search WHERE articles_search MATCH ?)`
			args = append(args, searchTerms(query))
		} else {
			sqlQuery += ` AND (a.title LIKE ? ESCAPE '\' OR a.summary LIKE ? ESCAPE '\' OR a.content_text LIKE ? ESCAPE '\')`
			pattern := "%" + escapeLike(query) + "%"
			args = append(args, pattern, pattern, pattern)
		}
	}
	sqlQuery += ` ORDER BY a.id DESC LIMIT 100 OFFSET ?`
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
	_, err := s.db.Exec(`UPDATE articles SET is_read=1 WHERE (?=0 OR feed_id=?) AND feed_id IN (SELECT id FROM feeds WHERE ? IS NULL OR category=?)`, feedID, feedID, category, category)
	return err
}
