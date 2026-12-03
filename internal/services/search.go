package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

func (s *DatabaseService) initSearch(ctx context.Context, db *sql.DB) error {
	var available int
	if err := db.QueryRowContext(ctx, "SELECT sqlite_compileoption_used('ENABLE_FTS5')").Scan(&available); err != nil {
		return err
	}
	s.fts = available == 1
	var existing int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name='articles_search'").Scan(&existing); err != nil {
		return err
	}
	if !s.fts {
		if existing > 0 {
			return errors.New("build with -tags sqlite_fts5 to open this database")
		}
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `CREATE VIRTUAL TABLE IF NOT EXISTS articles_search USING fts5(title,summary,content_text,content='articles',content_rowid='id',tokenize='unicode61');
 CREATE TRIGGER IF NOT EXISTS articles_search_insert AFTER INSERT ON articles BEGIN
 INSERT INTO articles_search(rowid,title,summary,content_text) VALUES(new.id,new.title,new.summary,new.content_text); END;
 CREATE TRIGGER IF NOT EXISTS articles_search_delete AFTER DELETE ON articles BEGIN
 INSERT INTO articles_search(articles_search,rowid,title,summary,content_text) VALUES('delete',old.id,old.title,old.summary,old.content_text); END;
 CREATE TRIGGER IF NOT EXISTS articles_search_update AFTER UPDATE OF title,summary,content_text ON articles BEGIN
 INSERT INTO articles_search(articles_search,rowid,title,summary,content_text) VALUES('delete',old.id,old.title,old.summary,old.content_text);
 INSERT INTO articles_search(rowid,title,summary,content_text) VALUES(new.id,new.title,new.summary,new.content_text); END;`)
	if err != nil {
		return err
	}
	if existing == 0 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO articles_search(articles_search) VALUES('rebuild')"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func searchTerms(query string) string {
	terms := strings.Fields(query)
	for i, term := range terms {
		terms[i] = `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
	}
	return strings.Join(terms, " AND ")
}
