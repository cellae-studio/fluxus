package services

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SyncOptions struct {
	URL           string `json:"url"`
	Username      string `json:"username"`
	Password      string `json:"password"`
	ResetBaseline bool   `json:"resetBaseline"`
}
type SyncResult struct {
	Feeds       int `json:"feeds"`
	Articles    int `json:"articles"`
	Collections int `json:"collections"`
	Notes       int `json:"notes"`
	Conflicts   int `json:"conflicts"`
}

func migrateSync(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS sync_revision(id INTEGER PRIMARY KEY CHECK(id=1),revision INTEGER NOT NULL);INSERT OR IGNORE INTO sync_revision(id,revision) VALUES(1,0)"); err != nil {
		return err
	}
	for _, table := range []string{"feeds", "articles", "collections", "collection_articles", "article_notes", "saved_views", "notification_rules", "automation_rules", "article_visibility", "reading_queue", "podcast_positions", "research_files", "research_links", "article_reminders"} {
		for _, op := range []string{"INSERT", "UPDATE", "DELETE"} {
			if _, err := db.ExecContext(ctx, "CREATE TRIGGER IF NOT EXISTS sync_"+table+"_"+op+" AFTER "+op+" ON "+table+" BEGIN UPDATE sync_revision SET revision=revision+1 WHERE id=1; END"); err != nil {
				return err
			}
		}
	}
	return nil
}
func syncEndpoint(options SyncOptions) (string, error) {
	u, err := url.Parse(strings.TrimSpace(options.URL))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path == "" || strings.HasSuffix(u.Path, "/") {
		return "", errors.New("enter a complete HTTPS WebDAV file URL without credentials or query")
	}
	if len(options.Username) > 500 || len(options.Password) > 4096 {
		return "", errors.New("sync credentials are too long")
	}
	return u.String(), nil
}
func readSyncDocument(data []byte) (syncDocument, error) {
	var doc syncDocument
	if len(data) > 100<<20 {
		return doc, errors.New("sync document exceeds 100 MB")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&doc); err != nil {
		return doc, errors.New("server did not return a Fluxus sync document")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return doc, errors.New("sync document has trailing data")
	}
	if err := validateSyncReferences(doc); err != nil {
		return doc, fmt.Errorf("invalid remote library: %w", err)
	}
	var err error
	doc, err = normalizeSyncIDs(doc)
	if err != nil {
		return doc, fmt.Errorf("invalid remote library: %w", err)
	}
	if _, err := restorePortable(doc); err != nil {
		return doc, fmt.Errorf("invalid remote library: %w", err)
	}
	return doc, nil
}

func strongSyncETag(tag string) bool {
	if len(tag) < 2 || tag[0] != '"' || tag[len(tag)-1] != '"' {
		return false
	}
	for i := 1; i < len(tag)-1; i++ {
		c := tag[i]
		if c != 0x21 && (c < 0x23 || c > 0x7e) && c < 0x80 {
			return false
		}
	}
	return true
}
func syncClient() *http.Client {
	return &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
}
func syncRequest(ctx context.Context, method, endpoint string, options SyncOptions, body []byte) (*http.Request, error) {
	request, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Fluxus/0.2 WebDAV Sync")
	if options.Username != "" || options.Password != "" {
		request.SetBasicAuth(options.Username, options.Password)
	}
	return request, nil
}
func (s *DatabaseService) CancelSync() {
	s.syncCancelMu.Lock()
	defer s.syncCancelMu.Unlock()
	if s.syncCancel != nil {
		s.syncCancel()
	}
}

type syncExecutor struct {
	connection *sql.Conn
	ctx        context.Context
}

func (tx syncExecutor) Exec(query string, args ...any) (sql.Result, error) {
	return tx.connection.ExecContext(tx.ctx, query, args...)
}
func (s *DatabaseService) SyncLibrary(options SyncOptions) (SyncResult, error) {
	result := SyncResult{}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	endpoint, err := syncEndpoint(options)
	if err != nil {
		return result, err
	}
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	s.syncCancelMu.Lock()
	s.syncCancel = cancel
	s.syncCancelMu.Unlock()
	defer func() { s.syncCancelMu.Lock(); s.syncCancel = nil; s.syncCancelMu.Unlock() }()
	client := syncClient()
	request, err := syncRequest(ctx, "GET", endpoint, options, nil)
	if err != nil {
		return result, err
	}
	response, err := client.Do(request)
	if err != nil {
		return result, errors.New("could not reach sync server")
	}
	missing := response.StatusCode == 404
	etag := response.Header.Get("ETag")
	var remote syncDocument
	if missing {
		response.Body.Close()
		remote = syncDocument{Version: 1, Records: map[string]syncRecord{}}
	} else {
		if response.StatusCode != 200 {
			response.Body.Close()
			return result, fmt.Errorf("sync server returned HTTP %d", response.StatusCode)
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, (100<<20)+1))
		response.Body.Close()
		if readErr != nil {
			return result, readErr
		}
		if !strongSyncETag(etag) {
			return result, errors.New("server must provide a strong ETag for safe synchronization")
		}
		remote, err = readSyncDocument(data)
		if err != nil {
			return result, err
		}
	}
	baselineKey := syncKey("sync_base", endpoint+"\x00"+options.Username)
	base := syncDocument{Version: 1, Records: map[string]syncRecord{}}
	var compressed []byte
	if !options.ResetBaseline {
		err = s.db.QueryRowContext(ctx, "SELECT value FROM local_settings WHERE key=?", baselineKey).Scan(&compressed)
		if err != nil && err != sql.ErrNoRows {
			return result, err
		}
		if len(compressed) > 0 {
			if missing {
				return result, errors.New("remote file disappeared; choose First sync to upload and merge again")
			}
			reader, e := gzip.NewReader(bytes.NewReader(compressed))
			if e != nil {
				return result, errors.New("local sync history is damaged")
			}
			data, e := io.ReadAll(io.LimitReader(reader, (100<<20)+1))
			reader.Close()
			if e != nil {
				return result, e
			}
			base, e = readSyncDocument(data)
			if e != nil {
				return result, e
			}
		}
	}
	var revision, before int64
	var local readerBackup
	for attempt := 0; attempt < 3; attempt++ {
		if err = s.db.QueryRowContext(ctx, "SELECT revision FROM sync_revision WHERE id=1").Scan(&before); err != nil {
			return result, err
		}
		local, err = s.backupSnapshot()
		if err != nil {
			return result, err
		}
		if err = s.db.QueryRowContext(ctx, "SELECT revision FROM sync_revision WHERE id=1").Scan(&revision); err != nil {
			return result, err
		}
		if revision == before {
			break
		}
		if attempt == 2 {
			return result, errors.New("library is changing; try synchronization again")
		}
	}
	merged, conflicts := mergeSync(base, portableBackup(local), remote)
	candidate, err := restorePortable(merged)
	if err != nil {
		return result, err
	}
	merged = portableBackup(candidate)
	data, err := json.Marshal(merged)
	if err != nil {
		return result, err
	}
	if len(data) > 100<<20 {
		return result, errors.New("sync document exceeds 100 MB")
	}
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err = writer.Write(data); err != nil {
		return result, err
	}
	if err = writer.Close(); err != nil {
		return result, err
	}
	s.notificationMu.Lock()
	defer s.notificationMu.Unlock()
	connection, err := s.db.Conn(ctx)
	if err != nil {
		return result, err
	}
	defer connection.Close()
	if _, err = connection.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return result, err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = connection.ExecContext(context.Background(), "ROLLBACK")
		}
	}()
	var current int64
	if err = connection.QueryRowContext(ctx, "SELECT revision FROM sync_revision WHERE id=1").Scan(&current); err != nil {
		return result, err
	}
	if current != revision {
		return result, errors.New("library changed while syncing; try again")
	}
	request, err = syncRequest(ctx, "PUT", endpoint, options, data)
	if err != nil {
		return result, err
	}
	request.Header.Set("Content-Type", "application/json")
	if missing {
		request.Header.Set("If-None-Match", "*")
	} else {
		request.Header.Set("If-Match", etag)
	}
	response, err = client.Do(request)
	if err != nil {
		return result, errors.New("sync upload failed; local library was not changed")
	}
	response.Body.Close()
	if response.StatusCode == 412 {
		return result, errors.New("another device changed the server file; sync again to merge it")
	}
	if response.StatusCode != 200 && response.StatusCode != 201 && response.StatusCode != 204 {
		return result, fmt.Errorf("sync upload returned HTTP %d", response.StatusCode)
	}
	tx := syncExecutor{connection, ctx}
	if err = restoreBackupRecords(tx, candidate); err != nil {
		return result, fmt.Errorf("server updated but local merge failed; sync again: %w", err)
	}
	if _, err = tx.Exec("INSERT INTO local_settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", baselineKey, packed.Bytes()); err != nil {
		return result, err
	}
	if _, err = connection.ExecContext(ctx, "COMMIT"); err != nil {
		return result, err
	}
	committed = true
	return SyncResult{Feeds: len(candidate.Feeds), Articles: len(candidate.Articles), Collections: len(candidate.Collections), Notes: len(candidate.Notes), Conflicts: conflicts}, nil
}
