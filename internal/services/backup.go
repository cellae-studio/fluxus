package services

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type backupFeed struct {
	Feed
	CustomTitle string `json:"customTitle"`
}
type backupArticle struct {
	Article
	Identity string `json:"identity"`
}
type readerBackup struct {
	Reminders          []ArticleReminder  `json:"reminders,omitempty"`
	Research           []ResearchSummary  `json:"research,omitempty"`
	NoteLinks          []ResearchLink     `json:"noteLinks,omitempty"`
	Podcasts           []PodcastPosition  `json:"podcasts,omitempty"`
	ReadingQueue       []string           `json:"readingQueue"`
	Automation         []AutomationRule   `json:"automation"`
	Hidden             []string           `json:"hidden"`
	Collections        []Collection       `json:"collections"`
	CollectionArticles []collectionEntry  `json:"collectionArticles"`
	Notes              []ArticleNote      `json:"notes"`
	Version            int                `json:"version"`
	CreatedAt          string             `json:"createdAt"`
	Feeds              []backupFeed       `json:"feeds"`
	Articles           []backupArticle    `json:"articles"`
	Views              []SavedView        `json:"views"`
	Rules              []NotificationRule `json:"rules"`
}
type BackupInfo struct {
	Collections int    `json:"collections"`
	Notes       int    `json:"notes"`
	CreatedAt   string `json:"createdAt"`
	Feeds       int    `json:"feeds"`
	Articles    int    `json:"articles"`
	Views       int    `json:"views"`
	Rules       int    `json:"rules"`
}

func (s *DatabaseService) backupSnapshot() (readerBackup, error) {
	result := readerBackup{Version: 1, CreatedAt: time.Now().UTC().Format(time.RFC3339), Feeds: []backupFeed{}, Articles: []backupArticle{}, Views: []SavedView{}, Rules: []NotificationRule{}}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT id,url,title,category,last_checked,last_error,paused,last_success,error_count,next_retry,custom_title,last_new_article,icon_url,watch_url,watch_selector,watch_interval FROM feeds ORDER BY id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var f backupFeed
		if err = rows.Scan(&f.ID, &f.URL, &f.Title, &f.Category, &f.LastChecked, &f.LastError, &f.Paused, &f.LastSuccess, &f.ErrorCount, &f.NextRetry, &f.CustomTitle, &f.LastNewArticle, &f.IconURL, &f.WatchURL, &f.WatchSelector, &f.WatchInterval); err != nil {
			rows.Close()
			return result, err
		}
		result.Feeds = append(result.Feeds, f)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT " + articleColumns + ",a.identity FROM articles a ORDER BY a.id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var a backupArticle
		if err = rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.URL, &a.Summary, &a.Published, &a.IsRead, &a.Saved, &a.ContentText, &a.CanonicalKey, &a.LastOpened, &a.Progress, &a.Author, &a.ImageURL, &a.MediaURL, &a.MediaType, &a.Duration, &a.ContentMarkup, &a.Transcript, &a.TranscriptURL, &a.Identity); err != nil {
			rows.Close()
			return result, err
		}
		result.Articles = append(result.Articles, a)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT id,name,feed_id,category,mode,query,deduplicate,kind,collection_id FROM saved_views ORDER BY id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var v SavedView
		if err = rows.Scan(&v.ID, &v.Name, &v.FeedID, &v.Category, &v.Mode, &v.Query, &v.Deduplicate, &v.Kind, &v.CollectionID); err != nil {
			rows.Close()
			return result, err
		}
		result.Views = append(result.Views, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT id,name,feed_id,keyword,enabled FROM notification_rules ORDER BY id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var r NotificationRule
		if err = rows.Scan(&r.ID, &r.Name, &r.FeedID, &r.Keyword, &r.Enabled); err != nil {
			rows.Close()
			return result, err
		}
		result.Rules = append(result.Rules, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	result.Collections = []Collection{}
	result.CollectionArticles = []collectionEntry{}
	result.Notes = []ArticleNote{}
	rows, err = tx.Query("SELECT id,name FROM collections ORDER BY id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var c Collection
		if err = rows.Scan(&c.ID, &c.Name); err != nil {
			rows.Close()
			return result, err
		}
		result.Collections = append(result.Collections, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT collection_id,article_id FROM collection_articles ORDER BY collection_id,article_id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var entry collectionEntry
		if err = rows.Scan(&entry.CollectionID, &entry.ArticleID); err != nil {
			rows.Close()
			return result, err
		}
		result.CollectionArticles = append(result.CollectionArticles, entry)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT id,article_id,quote,text,created_at,uid FROM article_notes ORDER BY id")
	if err != nil {
		return result, err
	}
	for rows.Next() {
		var n ArticleNote
		if err = rows.Scan(&n.ID, &n.ArticleID, &n.Quote, &n.Text, &n.CreatedAt, &n.UID); err != nil {
			rows.Close()
			return result, err
		}
		result.Notes = append(result.Notes, n)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	result.Automation, err = automationRows(tx)
	if err != nil {
		return result, err
	}
	rows, err = tx.Query("SELECT canonical_key FROM article_visibility WHERE hidden=1 ORDER BY canonical_key")
	if err != nil {
		return result, err
	}
	result.Hidden = []string{}
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			rows.Close()
			return result, err
		}
		result.Hidden = append(result.Hidden, key)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return result, err
	}
	result.ReadingQueue, err = queueKeys(tx)
	if err != nil {
		return result, err
	}
	result.Podcasts, err = podcastPositions(tx)
	if err != nil {
		return result, err
	}
	result.Research, result.NoteLinks, err = researchSnapshot(tx)
	if err != nil {
		return result, err
	}
	result.Reminders, err = reminderSnapshot(tx)
	if err != nil {
		return result, err
	}
	return result, tx.Commit()
}
func parseBackup(content string) (readerBackup, error) {
	var backup readerBackup
	if len(content) > 100<<20 {
		return backup, errors.New("backup must be 100 MB or smaller")
	}
	decoder := json.NewDecoder(bytes.NewBufferString(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&backup); err != nil {
		return backup, fmt.Errorf("failed to read backup: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return backup, errors.New("backup file contains trailing data")
	}
	if backup.Version != 1 {
		return backup, errors.New("unsupported backup version")
	}
	if len(backup.Collections) > 1000 || len(backup.Notes) > 200000 || len(backup.CollectionArticles) > 1000000 {
		return backup, errors.New("backup notebook exceeds record limits")
	}
	if len(backup.Feeds) > 10000 || len(backup.Articles) > 200000 || len(backup.Views) > 1000 || len(backup.Rules) > 1000 {
		return backup, errors.New("backup exceeds the maximum record count")
	}
	watchCount := 0
	feeds := map[int64]bool{}
	urls := map[string]bool{}
	for _, f := range backup.Feeds {
		u, err := url.Parse(f.URL)
		if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || f.ID <= 0 || feeds[f.ID] || urls[f.URL] {
			return backup, errors.New("backup contains an invalid or duplicate feed")
		}
		if _, err = validateCategory(f.Category); err != nil {
			return backup, err
		}
		if utf8.RuneCountInString(f.CustomTitle) > 160 {
			return backup, errors.New("backup contains a feed title that is too long")
		}
		if f.IconURL != "" && mediaURL(&url.URL{}, f.IconURL) == "" {
			return backup, errors.New("backup contains an invalid feed icon URL")
		}
		if f.WatchURL != "" {
			watchCount++
			if watchCount > 50 {
				return backup, errors.New("backup exceeds 50 watched pages")
			}
		}
		if !validWatchFeed(f.Feed) {
			return backup, errors.New("backup contains an invalid watched page")
		}
		feeds[f.ID] = true
		urls[f.URL] = true
	}
	articles := map[int64]bool{}
	identities := map[string]bool{}
	for _, a := range backup.Articles {
		key := fmt.Sprintf("%d:%s", a.FeedID, a.Identity)
		if a.ID <= 0 || articles[a.ID] || !feeds[a.FeedID] || a.Identity == "" || identities[key] || math.IsNaN(a.Progress) || math.IsInf(a.Progress, 0) || a.Progress < 0 || a.Progress > 1 {
			return backup, errors.New("backup contains an invalid article")
		}
		if a.URL != "" {
			u, err := url.Parse(a.URL)
			if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
				return backup, errors.New("backup contains an invalid article URL")
			}
		}
		if len(a.ContentMarkup) > 2<<20 || len(a.ContentText) > 1<<20 || len(a.Transcript) > maxTranscriptBytes {
			return backup, errors.New("backup article content exceeds the size limit")
		}
		for _, address := range []string{a.ImageURL, a.MediaURL, a.TranscriptURL} {
			if address != "" && mediaURL(&url.URL{}, address) == "" {
				return backup, errors.New("backup contains an invalid media URL")
			}
		}
		if a.MediaType != "" && a.MediaType != "article" && a.MediaType != "image" && a.MediaType != "video" && a.MediaType != "audio" {
			return backup, errors.New("backup contains an invalid media type")
		}
		articles[a.ID] = true
		identities[key] = true
	}
	collections := map[int64]bool{}
	collectionNames := map[string]bool{}
	for _, c := range backup.Collections {
		if c.ID <= 0 || collections[c.ID] || collectionNames[c.Name] || !validCollectionName(c.Name) {
			return backup, errors.New("backup contains an invalid collection")
		}
		collections[c.ID] = true
		collectionNames[c.Name] = true
	}
	entries := map[collectionEntry]bool{}
	for _, e := range backup.CollectionArticles {
		if !collections[e.CollectionID] || !articles[e.ArticleID] || entries[e] {
			return backup, errors.New("backup contains an invalid collection entry")
		}
		entries[e] = true
	}
	notes := map[int64]bool{}
	noteUIDs := map[string]bool{}
	for i := range backup.Notes {
		n := &backup.Notes[i]
		if n.UID == "" {
			n.UID = legacyNoteUID(*n)
		}
		if n.ID <= 0 || notes[n.ID] || !articles[n.ArticleID] || !validNote(n.Quote, n.Text) || !validNoteUID(n.UID) || noteUIDs[n.UID] {
			return backup, errors.New("backup contains an invalid note")
		}
		if _, err := time.Parse(time.RFC3339, n.CreatedAt); err != nil {
			return backup, errors.New("backup contains an invalid note date")
		}
		notes[n.ID] = true
		noteUIDs[n.UID] = true
	}
	if len(backup.Research) > 1000 || len(backup.NoteLinks) > 20000 {
		return backup, errors.New("research backup exceeds record limits")
	}
	researchNames := map[string]bool{}
	for _, file := range backup.Research {
		if !collectionNames[file.Name] || researchNames[file.Name] || len(file.Text) > 100000 {
			return backup, errors.New("invalid research overview")
		}
		researchNames[file.Name] = true
	}
	linkKeys := map[string]bool{}
	for _, link := range backup.NoteLinks {
		key := link.From + "\x00" + link.To
		if link.From == link.To || !noteUIDs[link.From] || !noteUIDs[link.To] || linkKeys[key] || utf8.RuneCountInString(link.Label) > 300 {
			return backup, errors.New("invalid research note link")
		}
		linkKeys[key] = true
	}
	if len(backup.Automation) > 1000 || len(backup.Hidden) > 200000 {
		return backup, errors.New("too many automation records")
	}
	automationIDs := map[int64]bool{}
	automationNames := map[string]bool{}
	for _, r := range backup.Automation {
		if r.ID <= 0 || automationIDs[r.ID] || automationNames[r.Name] || !validAutomation(r) || (r.Action == "collection" && r.Enabled && !collections[r.CollectionID]) {
			return backup, errors.New("invalid automation rule in backup")
		}
		automationIDs[r.ID] = true
		automationNames[r.Name] = true
	}
	for _, key := range backup.Hidden {
		if key == "" || len(key) > 8192 {
			return backup, errors.New("invalid hidden article key")
		}
	}
	queueArticles := map[string]bool{}
	for _, a := range backup.Articles {
		queueArticles[canonicalArticleKey(a.URL, a.FeedID, a.Identity)] = true
	}
	for _, key := range backup.ReadingQueue {
		if !queueArticles[key] {
			return backup, errors.New("queue references missing article")
		}
	}
	if err := validateQueueKeys(backup.ReadingQueue); err != nil {
		return backup, err
	}
	if len(backup.Reminders) > 500 {
		return backup, errors.New("too many reading reminders")
	}
	reminderKeys := map[string]bool{}
	for i := range backup.Reminders {
		reminder := &backup.Reminders[i]
		date, err := time.Parse(time.RFC3339Nano, reminder.DueAt)
		if err != nil || !queueArticles[reminder.CanonicalKey] || reminderKeys[reminder.CanonicalKey] {
			return backup, errors.New("invalid reading reminder")
		}
		reminder.DueAt = date.UTC().Format(reminderTimeFormat)
		reminderKeys[reminder.CanonicalKey] = true
	}
	podcastArticles := map[string]bool{}
	for _, a := range backup.Articles {
		if a.MediaType == "audio" {
			podcastArticles[canonicalArticleKey(a.URL, a.FeedID, a.Identity)] = true
		}
	}
	podcastKeys := map[string]bool{}
	for _, p := range backup.Podcasts {
		if !validPodcastPosition(p) || !podcastArticles[p.CanonicalKey] || podcastKeys[p.CanonicalKey] {
			return backup, errors.New("invalid podcast playback position in backup")
		}
		if _, err := time.Parse(time.RFC3339Nano, p.UpdatedAt); err != nil {
			return backup, errors.New("invalid podcast playback date")
		}
		podcastKeys[p.CanonicalKey] = true
	}
	views := map[int64]bool{}
	names := map[string]bool{}
	for _, v := range backup.Views {
		if v.ID <= 0 || views[v.ID] || v.Name == "" || names[v.Name] || (v.FeedID != 0 && !feeds[v.FeedID]) || (v.Mode != "all" && v.Mode != "unread" && v.Mode != "saved" && v.Mode != "history") {
			return backup, errors.New("backup contains an invalid saved view")
		}
		if v.CollectionID < 0 || (v.CollectionID > 0 && !collections[v.CollectionID]) {
			return backup, errors.New("backup contains an invalid saved collection filter")
		}
		if v.Kind != "" && !validContentKind(v.Kind) {
			return backup, errors.New("backup contains an invalid content kind")
		}
		if len(v.Query) > 500 || utf8.RuneCountInString(v.Name) > 80 {
			return backup, errors.New("backup contains a saved view name or query that is too long")
		}
		if v.Category != nil {
			if _, err := validateCategory(*v.Category); err != nil {
				return backup, err
			}
		}
		views[v.ID] = true
		names[v.Name] = true
	}
	rules := map[int64]bool{}
	names = map[string]bool{}
	for _, r := range backup.Rules {
		if r.ID <= 0 || rules[r.ID] || r.Name == "" || names[r.Name] || (r.FeedID != 0 && !feeds[r.FeedID]) {
			return backup, errors.New("backup contains an invalid notification rule")
		}
		if utf8.RuneCountInString(r.Name) > 80 || utf8.RuneCountInString(r.Keyword) > 200 {
			return backup, errors.New("backup contains a notification rule that is too long")
		}
		rules[r.ID] = true
		names[r.Name] = true
	}
	return backup, nil
}
func (s *DatabaseService) PreviewBackup(content string) (BackupInfo, error) {
	b, err := parseBackup(content)
	if err != nil {
		return BackupInfo{}, err
	}
	return BackupInfo{Collections: len(b.Collections), Notes: len(b.Notes), CreatedAt: b.CreatedAt, Feeds: len(b.Feeds), Articles: len(b.Articles), Views: len(b.Views), Rules: len(b.Rules)}, nil
}
func (s *DatabaseService) RestoreBackup(content string, confirmed bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if !confirmed {
		return errors.New("restore confirmation is required")
	}
	b, err := parseBackup(content)
	if err != nil {
		return err
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = restoreBackupRecords(tx, b); err != nil {
		return err
	}
	return tx.Commit()
}

func restoreBackupRecords(tx interface {
	Exec(string, ...any) (sql.Result, error)
}, b readerBackup) error {
	var err error
	if _, err = tx.Exec("DELETE FROM article_reminders;DELETE FROM research_links;DELETE FROM research_files;DELETE FROM podcast_positions;DELETE FROM reading_queue;DELETE FROM automation_rules;DELETE FROM article_visibility;DELETE FROM notification_queue;DELETE FROM notification_rules;DELETE FROM saved_views;DELETE FROM article_notes;DELETE FROM collection_articles;DELETE FROM collections;DELETE FROM articles;DELETE FROM feeds;"); err != nil {
		return err
	}
	for _, f := range b.Feeds {
		_, err = tx.Exec("INSERT INTO feeds(id,url,title,category,last_checked,last_error,paused,last_success,error_count,next_retry,custom_title,last_new_article,icon_url,watch_url,watch_selector,watch_interval) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)", f.ID, f.URL, f.Title, f.Category, f.LastChecked, f.LastError, f.Paused, f.LastSuccess, f.ErrorCount, f.NextRetry, f.CustomTitle, f.LastNewArticle, f.IconURL, f.WatchURL, f.WatchSelector, f.WatchInterval)
		if err != nil {
			return err
		}
	}
	for _, a := range b.Articles {
		_, err = tx.Exec("INSERT INTO articles(id,feed_id,title,url,summary,published,is_read,saved,content_text,canonical_key,last_opened,progress,author,image_url,media_url,media_type,duration,content_markup,transcript,transcript_url,identity) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)", a.ID, a.FeedID, a.Title, a.URL, a.Summary, a.Published, a.IsRead, a.Saved, a.ContentText, canonicalArticleKey(a.URL, a.FeedID, a.Identity), a.LastOpened, a.Progress, a.Author, a.ImageURL, a.MediaURL, first(a.MediaType, "article"), a.Duration, a.ContentMarkup, a.Transcript, a.TranscriptURL, a.Identity)
		if err != nil {
			return err
		}
	}
	for _, reminder := range b.Reminders {
		if _, err = tx.Exec("INSERT INTO article_reminders(canonical_key,due_at) VALUES(?,?)", reminder.CanonicalKey, reminder.DueAt); err != nil {
			return err
		}
	}
	for _, p := range b.Podcasts {
		if _, err = tx.Exec("INSERT INTO podcast_positions(canonical_key,position,duration,speed,updated_at) VALUES(?,?,?,?,?)", p.CanonicalKey, p.Position, p.Duration, p.Speed, p.UpdatedAt); err != nil {
			return err
		}
	}
	for _, c := range b.Collections {
		if _, err = tx.Exec("INSERT INTO collections(id,name) VALUES(?,?)", c.ID, c.Name); err != nil {
			return err
		}
	}
	for _, e := range b.CollectionArticles {
		if _, err = tx.Exec("INSERT INTO collection_articles(collection_id,article_id) VALUES(?,?)", e.CollectionID, e.ArticleID); err != nil {
			return err
		}
	}
	for _, n := range b.Notes {
		if _, err = tx.Exec("INSERT INTO article_notes(id,article_id,quote,text,created_at,uid) VALUES(?,?,?,?,?,?)", n.ID, n.ArticleID, n.Quote, n.Text, n.CreatedAt, n.UID); err != nil {
			return err
		}
	}
	for _, file := range b.Research {
		if _, err = tx.Exec("INSERT INTO research_files(collection_name,overview) VALUES(?,?)", file.Name, file.Text); err != nil {
			return err
		}
	}
	for _, link := range b.NoteLinks {
		if _, err = tx.Exec("INSERT INTO research_links(from_uid,to_uid,label) VALUES(?,?,?)", link.From, link.To, link.Label); err != nil {
			return err
		}
	}
	for _, v := range b.Views {
		_, err = tx.Exec("INSERT INTO saved_views(id,name,feed_id,category,mode,query,deduplicate,kind,collection_id) VALUES(?,?,?,?,?,?,?,?,?)", v.ID, v.Name, v.FeedID, v.Category, v.Mode, v.Query, v.Deduplicate, first(v.Kind, "all"), v.CollectionID)
		if err != nil {
			return err
		}
	}
	for _, r := range b.Automation {
		if _, err = tx.Exec("INSERT INTO automation_rules(id,name,feed_url,keyword,field,action,collection_id,enabled) VALUES(?,?,?,?,?,?,?,?)", r.ID, r.Name, r.FeedURL, r.Keyword, r.Field, r.Action, r.CollectionID, r.Enabled); err != nil {
			return err
		}
	}
	for _, key := range b.Hidden {
		if _, err = tx.Exec("INSERT OR IGNORE INTO article_visibility(canonical_key,hidden) VALUES(?,1)", key); err != nil {
			return err
		}
	}
	for position, key := range b.ReadingQueue {
		if _, err = tx.Exec("INSERT INTO reading_queue(canonical_key,position) VALUES(?,?)", key, position); err != nil {
			return err
		}
	}
	for _, r := range b.Rules {
		_, err = tx.Exec("INSERT INTO notification_rules(id,name,feed_id,keyword,enabled) VALUES(?,?,?,?,?)", r.ID, r.Name, r.FeedID, r.Keyword, r.Enabled)
		if err != nil {
			return err
		}
	}
	return nil
}
func (s *DatabaseService) ExportBackupFile() (bool, error) {
	backup, err := s.backupSnapshot()
	if err != nil {
		return false, err
	}
	content, err := json.Marshal(backup)
	if err != nil {
		return false, err
	}
	if len(content) > 100<<20 {
		return false, errors.New("backup exceeds the 100 MB limit")
	}
	app := application.Get()
	if app == nil {
		return false, errors.New("desktop application is not running")
	}
	path, err := app.Dialog.SaveFile().SetFilename("fluxus-" + time.Now().Format("2006-01-02") + ".json").PromptForSingleSelection()
	if err != nil || path == "" {
		return false, err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	if absolute == s.path || absolute == s.path+"-wal" || absolute == s.path+"-shm" {
		return false, errors.New("cannot overwrite the application database with a backup")
	}
	file, err := os.CreateTemp(filepath.Dir(absolute), ".fluxus-backup-*")
	if err != nil {
		return false, err
	}
	temp := file.Name()
	defer os.Remove(temp)
	if _, err = file.Write(content); err != nil {
		file.Close()
		return false, err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return false, err
	}
	if err = file.Close(); err != nil {
		return false, err
	}
	if err = os.Rename(temp, absolute); err != nil {
		return false, err
	}
	return true, nil
}
