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
	var notesExisting int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name='notes_search'").Scan(&notesExisting); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE VIRTUAL TABLE IF NOT EXISTS notes_search USING fts5(quote,text,content='article_notes',content_rowid='id',tokenize='unicode61');
 CREATE TRIGGER IF NOT EXISTS notes_search_insert AFTER INSERT ON article_notes BEGIN INSERT INTO notes_search(rowid,quote,text) VALUES(new.id,new.quote,new.text); END;
 CREATE TRIGGER IF NOT EXISTS notes_search_delete AFTER DELETE ON article_notes BEGIN INSERT INTO notes_search(notes_search,rowid,quote,text) VALUES('delete',old.id,old.quote,old.text); END;
 CREATE TRIGGER IF NOT EXISTS notes_search_update AFTER UPDATE OF quote,text ON article_notes BEGIN INSERT INTO notes_search(notes_search,rowid,quote,text) VALUES('delete',old.id,old.quote,old.text); INSERT INTO notes_search(rowid,quote,text) VALUES(new.id,new.quote,new.text); END;`); err != nil {
		return err
	}
	if notesExisting == 0 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO notes_search(notes_search) VALUES('rebuild')"); err != nil {
			return err
		}
	}
	if existing == 0 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO articles_search(articles_search) VALUES('rebuild')"); err != nil {
			return err
		}
	}
	var transcriptsExisting int
	if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name='transcripts_search'").Scan(&transcriptsExisting); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE VIRTUAL TABLE IF NOT EXISTS transcripts_search USING fts5(transcript,content='articles',content_rowid='id',tokenize='unicode61');
 CREATE TRIGGER IF NOT EXISTS transcripts_search_insert AFTER INSERT ON articles BEGIN INSERT INTO transcripts_search(rowid,transcript) VALUES(new.id,new.transcript); END;
 CREATE TRIGGER IF NOT EXISTS transcripts_search_delete AFTER DELETE ON articles BEGIN INSERT INTO transcripts_search(transcripts_search,rowid,transcript) VALUES('delete',old.id,old.transcript); END;
 CREATE TRIGGER IF NOT EXISTS transcripts_search_update AFTER UPDATE OF transcript ON articles BEGIN INSERT INTO transcripts_search(transcripts_search,rowid,transcript) VALUES('delete',old.id,old.transcript); INSERT INTO transcripts_search(rowid,transcript) VALUES(new.id,new.transcript); END;`); err != nil {
		return err
	}
	if transcriptsExisting == 0 {
		if _, err = tx.ExecContext(ctx, "INSERT INTO transcripts_search(transcripts_search) VALUES('rebuild')"); err != nil {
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
