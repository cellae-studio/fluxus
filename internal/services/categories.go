package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

func migrateCategories(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(feeds)")
	if err != nil {
		return err
	}
	found := false
	for rows.Next() {
		var cid, notnull, pk int
		var name, kind string
		var defaultValue sql.NullString
		if err := rows.Scan(&cid, &name, &kind, &notnull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "category" {
			found = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if !found {
		_, err = db.ExecContext(ctx, "ALTER TABLE feeds ADD COLUMN category TEXT NOT NULL DEFAULT ''")
	}
	return err
}
func validateCategory(category string) (string, error) {
	category = strings.TrimSpace(category)
	if utf8.RuneCountInString(category) > 80 {
		return "", errors.New("category must be 80 characters or fewer")
	}
	return category, nil
}
func (s *DatabaseService) SetFeedCategory(feedID int64, category string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	category, err := validateCategory(category)
	if err != nil {
		return err
	}
	result, err := s.db.Exec("UPDATE feeds SET category=? WHERE id=?", category, feedID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("feed not found")
	}
	return nil
}

// ListCategoryArticles filters before applying the result limit.
func (s *DatabaseService) ListCategoryArticles(category string) ([]Article, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE "+visibleArticle+" AND f.category=? ORDER BY a.id DESC LIMIT 500", category)
	if err != nil {
		return nil, err
	}
	return readArticles(rows)
}
func (s *DatabaseService) AddFeedWithCategory(address, category string) (Feed, error) {
	category, err := validateCategory(category)
	if err != nil {
		return Feed{}, err
	}
	return s.addFeed(address, &category)
}
