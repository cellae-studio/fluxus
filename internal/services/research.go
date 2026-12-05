package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"
)

type ResearchSummary struct {
	Name string `json:"name"`
	Text string `json:"text"`
}
type ResearchLink struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}
type ResearchQuote struct {
	UID       string `json:"uid"`
	ArticleID int64  `json:"articleId"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Quote     string `json:"quote"`
	Text      string `json:"text"`
}
type ResearchFile struct {
	Name     string          `json:"name"`
	Overview string          `json:"overview"`
	Notes    []ResearchQuote `json:"notes"`
	Links    []ResearchLink  `json:"links"`
}

func migrateResearch(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS research_files(collection_name TEXT PRIMARY KEY REFERENCES collections(name) ON DELETE CASCADE ON UPDATE CASCADE,overview TEXT NOT NULL);
 CREATE TABLE IF NOT EXISTS research_links(from_uid TEXT NOT NULL REFERENCES article_notes(uid) ON DELETE CASCADE,to_uid TEXT NOT NULL REFERENCES article_notes(uid) ON DELETE CASCADE,label TEXT NOT NULL,PRIMARY KEY(from_uid,to_uid));`)
	return err
}

const researchMembership = `EXISTS(SELECT 1 FROM collection_articles ca JOIN articles member ON member.id=ca.article_id WHERE ca.collection_id=? AND (member.id=a.id OR (a.canonical_key!='' AND member.canonical_key=a.canonical_key)))`

func (s *DatabaseService) ResearchFile(collectionID int64) (ResearchFile, error) {
	result := ResearchFile{Notes: []ResearchQuote{}, Links: []ResearchLink{}}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	if err := s.db.QueryRow("SELECT name FROM collections WHERE id=?", collectionID).Scan(&result.Name); err != nil {
		return result, err
	}
	err := s.db.QueryRow("SELECT overview FROM research_files WHERE collection_name=?", result.Name).Scan(&result.Overview)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	rows, err := s.db.Query(`SELECT n.uid,a.id,a.title,a.url,n.quote,n.text FROM article_notes n JOIN articles a ON a.id=n.article_id WHERE `+researchMembership+` ORDER BY n.id DESC LIMIT 1000`, collectionID)
	if err != nil {
		return result, err
	}
	members := map[string]bool{}
	for rows.Next() {
		var note ResearchQuote
		if err = rows.Scan(&note.UID, &note.ArticleID, &note.Title, &note.URL, &note.Quote, &note.Text); err != nil {
			rows.Close()
			return result, err
		}
		members[note.UID] = true
		result.Notes = append(result.Notes, note)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = s.db.Query("SELECT from_uid,to_uid,label FROM research_links ORDER BY from_uid,to_uid")
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var link ResearchLink
		if err = rows.Scan(&link.From, &link.To, &link.Label); err != nil {
			return result, err
		}
		if members[link.From] && members[link.To] {
			result.Links = append(result.Links, link)
		}
	}
	return result, rows.Err()
}
func (s *DatabaseService) SaveResearchOverview(collectionID int64, text string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if len(text) > 100000 {
		return errors.New("research overview is limited to 100 KB")
	}
	result, err := s.db.Exec(`INSERT INTO research_files(collection_name,overview) SELECT name,? FROM collections WHERE id=? ON CONFLICT(collection_name) DO UPDATE SET overview=excluded.overview`, text, collectionID)
	return changed(result, err)
}
func (s *DatabaseService) LinkResearchNotes(collectionID int64, from, to, label string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	label = strings.TrimSpace(label)
	if from == to || !validNoteUID(from) || !validNoteUID(to) || utf8.RuneCountInString(label) > 300 {
		return errors.New("choose two different notes and a label up to 300 characters")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow(`SELECT count(*) FROM article_notes n JOIN articles a ON a.id=n.article_id WHERE n.uid IN (?,?) AND `+researchMembership, from, to, collectionID).Scan(&count); err != nil {
		return err
	}
	if count != 2 {
		return errors.New("both notes must belong to this research collection")
	}
	var existing bool
	if err = tx.QueryRow("SELECT count(*),EXISTS(SELECT 1 FROM research_links WHERE from_uid=? AND to_uid=?) FROM research_links", from, to).Scan(&count, &existing); err != nil {
		return err
	}
	if count >= 20000 && !existing {
		return errors.New("research links are limited to 20,000")
	}
	if _, err = tx.Exec("INSERT INTO research_links(from_uid,to_uid,label) VALUES(?,?,?) ON CONFLICT(from_uid,to_uid) DO UPDATE SET label=excluded.label", from, to, label); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *DatabaseService) DeleteResearchLink(from, to string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	result, err := s.db.Exec("DELETE FROM research_links WHERE from_uid=? AND to_uid=?", from, to)
	return changed(result, err)
}
func researchSnapshot(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}) ([]ResearchSummary, []ResearchLink, error) {
	summaries := []ResearchSummary{}
	links := []ResearchLink{}
	rows, err := tx.Query("SELECT collection_name,overview FROM research_files ORDER BY collection_name")
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var summary ResearchSummary
		if err = rows.Scan(&summary.Name, &summary.Text); err != nil {
			rows.Close()
			return nil, nil, err
		}
		summaries = append(summaries, summary)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, nil, err
	}
	rows, err = tx.Query("SELECT from_uid,to_uid,label FROM research_links ORDER BY from_uid,to_uid")
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var link ResearchLink
		if err = rows.Scan(&link.From, &link.To, &link.Label); err != nil {
			return nil, nil, err
		}
		links = append(links, link)
	}
	return summaries, links, rows.Err()
}
