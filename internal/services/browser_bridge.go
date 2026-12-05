package services

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/wailsapp/wails/v3/pkg/application"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const savedPagesURL = "https://fluxus.invalid/saved-pages"
const browserAddress = "127.0.0.1:9246"

type BrowserConnection struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
	Token   string `json:"token"`
}

func (s *DatabaseService) BrowserConnection() (BrowserConnection, error) {
	s.browserMu.Lock()
	defer s.browserMu.Unlock()
	result := BrowserConnection{Enabled: s.browserServer != nil, URL: "http://" + browserAddress}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	err := s.db.QueryRow("SELECT value FROM local_settings WHERE key='browser_token'").Scan(&result.Token)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return result, err
}
func (s *DatabaseService) EnableBrowserConnection() (BrowserConnection, error) {
	s.browserMu.Lock()
	defer s.browserMu.Unlock()
	result := BrowserConnection{URL: "http://" + browserAddress}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	err := s.db.QueryRow("SELECT value FROM local_settings WHERE key='browser_token'").Scan(&result.Token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}
	if len(result.Token) != 64 {
		bytes := make([]byte, 32)
		if _, err = rand.Read(bytes); err != nil {
			return result, err
		}
		result.Token = hex.EncodeToString(bytes)
		if _, err = s.db.Exec("INSERT INTO local_settings(key,value) VALUES('browser_token',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", result.Token); err != nil {
			return result, err
		}
	}
	if s.browserServer != nil {
		result.Enabled = true
		return result, nil
	}
	listener, err := net.Listen("tcp4", browserAddress)
	if err != nil {
		return result, errors.New("browser connection port 9246 is already in use")
	}
	server := &http.Server{Handler: s.browserHandler(result.Token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 16 << 10}
	s.browserServer = server
	result.Enabled = true
	go func() {
		_ = server.Serve(listener)
		s.browserMu.Lock()
		if s.browserServer == server {
			s.browserServer = nil
		}
		s.browserMu.Unlock()
	}()
	return result, nil
}
func (s *DatabaseService) DisableBrowserConnection() error {
	s.browserMu.Lock()
	defer s.browserMu.Unlock()
	server := s.browserServer
	if server == nil {
		return nil
	}
	s.browserServer = nil
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		_ = server.Close()
		return err
	}
	return nil
}
func browserOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && (u.Scheme == "chrome-extension" || u.Scheme == "moz-extension") && u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == ""
}
func (s *DatabaseService) browserHandler(token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || host != "127.0.0.1" || !browserOrigin(r.Header.Get("Origin")) {
			http.Error(w, "Forbidden origin or host", 403)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		if r.Method != "POST" {
			http.Error(w, "POST required", 405)
			return
		}
		provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") || len(token) != 64 || subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
			http.Error(w, "Pair the extension with Fluxus", 401)
			return
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			http.Error(w, "JSON required", 415)
			return
		}
		var input struct {
			URL   string `json:"url"`
			Title string `json:"title"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid request", 400)
			return
		}
		u, err := url.Parse(input.URL)
		if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || len(input.URL) > 8192 {
			http.Error(w, "Valid web URL required", 400)
			return
		}
		var result any
		switch r.URL.Path {
		case "/v1/save":
			err = s.SaveReadingLink(input.URL, input.Title)
			result = map[string]string{"message": "Page link saved to Fluxus"}
		case "/v1/discover":
			result, err = s.DiscoverSources(input.URL)
		case "/v1/follow":
			result, err = s.AddFeed(input.URL)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if r.URL.Path != "/v1/discover" {
			if app := application.Get(); app != nil {
				app.Event.Emit("reader:browser-update")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
}
func (s *DatabaseService) SaveReadingLink(address, title string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || len(address) > 8192 {
		return errors.New("enter a valid web URL")
	}
	title = strings.TrimSpace(title)
	if title == "" {
		title = u.Hostname()
	}
	if utf8.RuneCountInString(title) > 300 {
		title = string([]rune(title)[:300])
	}
	key := canonicalArticleKey(address, 0, "")
	if len(key) > 8192 {
		return errors.New("page URL is too long")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR IGNORE INTO feeds(url,title,paused) VALUES(?,'Saved pages',1)", savedPagesURL); err != nil {
		return err
	}
	var feedID int64
	if err = tx.QueryRow("SELECT id FROM feeds WHERE url=?", savedPagesURL).Scan(&feedID); err != nil {
		return err
	}
	if _, err = tx.Exec(`INSERT INTO articles(feed_id,identity,title,url,summary,published,canonical_key,saved) VALUES(?,?,?,?,'',?,?,1) ON CONFLICT(feed_id,identity) DO UPDATE SET title=excluded.title,url=excluded.url,saved=1`, feedID, key, title, address, time.Now().UTC().Format(time.RFC3339), key); err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE articles SET saved=1,is_read=(SELECT MAX(copy.is_read) FROM articles copy WHERE copy.canonical_key=?) WHERE canonical_key=?", key, key); err != nil {
		return err
	}
	return tx.Commit()
}
