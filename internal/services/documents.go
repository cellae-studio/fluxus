package services

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const documentsSourceURL = "https://fluxus.invalid/documents"
const maxPDFBytes = 25 << 20

type PDFDocument struct {
	ArticleID int64  `json:"articleId"`
	Key       string `json:"key"`
	Title     string `json:"title"`
	Available bool   `json:"available"`
}

func validPDFKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil && strings.ToLower(key) == key
}
func (s *DatabaseService) ImportPDF(title, encoded, text string) (PDFDocument, error) {
	if s.db == nil {
		return PDFDocument{}, errors.New("database is not initialized")
	}
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 500 || !utf8.ValidString(title) || len(text) > 1<<20 || !utf8.ValidString(text) || len(encoded) > base64.StdEncoding.EncodedLen(maxPDFBytes) {
		return PDFDocument{}, errors.New("PDF title or extracted text exceeds the size limit")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) < 5 || len(data) > maxPDFBytes || !strings.Contains(string(data[:min(len(data), 1024)]), "%PDF-") {
		return PDFDocument{}, errors.New("choose a valid PDF smaller than 25 MB")
	}
	sum := sha256.Sum256(data)
	key := hex.EncodeToString(sum[:])
	directory := filepath.Join(filepath.Dir(s.path), "pdf")
	if err = os.MkdirAll(directory, 0700); err != nil {
		return PDFDocument{}, err
	}
	file, err := os.CreateTemp(directory, "import-*.tmp")
	if err != nil {
		return PDFDocument{}, err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	if _, err = file.Write(data); err != nil {
		file.Close()
		return PDFDocument{}, err
	}
	if err = file.Close(); err != nil {
		return PDFDocument{}, err
	}
	if err = os.Rename(temporary, filepath.Join(directory, key+".pdf")); err != nil {
		return PDFDocument{}, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return PDFDocument{}, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR IGNORE INTO feeds(url,title,paused) VALUES(?,'Documents',1)", documentsSourceURL); err != nil {
		return PDFDocument{}, err
	}
	var feedID, id int64
	if err = tx.QueryRow("SELECT id FROM feeds WHERE url=?", documentsSourceURL).Scan(&feedID); err != nil {
		return PDFDocument{}, err
	}
	if _, err = tx.Exec("INSERT INTO articles(feed_id,identity,title,url,summary,published,content_text,canonical_key) VALUES(?,?,?,'','','',?,?) ON CONFLICT(feed_id,identity) DO UPDATE SET content_text=excluded.content_text", feedID, key, title, text, canonicalArticleKey("", feedID, key)); err != nil {
		return PDFDocument{}, err
	}
	if err = tx.QueryRow("SELECT id,title FROM articles WHERE feed_id=? AND identity=?", feedID, key).Scan(&id, &title); err != nil {
		return PDFDocument{}, err
	}
	if err = tx.Commit(); err != nil {
		return PDFDocument{}, err
	}
	return PDFDocument{ArticleID: id, Key: key, Title: title, Available: true}, nil
}
func (s *DatabaseService) ListPDFDocuments() ([]PDFDocument, error) {
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	rows, err := s.db.Query("SELECT a.id,a.identity,a.title FROM articles a JOIN feeds f ON f.id=a.feed_id WHERE f.url=? ORDER BY a.id DESC LIMIT 500", documentsSourceURL)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []PDFDocument{}
	for rows.Next() {
		var doc PDFDocument
		if err = rows.Scan(&doc.ArticleID, &doc.Key, &doc.Title); err != nil {
			return nil, err
		}
		if !validPDFKey(doc.Key) {
			continue
		}
		info, err := os.Stat(filepath.Join(filepath.Dir(s.path), "pdf", doc.Key+".pdf"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		doc.Available = err == nil && info.Mode().IsRegular()
		result = append(result, doc)
	}
	return result, rows.Err()
}
func (s *DatabaseService) ReadPDF(key string) (string, error) {
	if s.db == nil {
		return "", errors.New("database is not initialized")
	}
	if !validPDFKey(key) {
		return "", errors.New("invalid document key")
	}
	file, err := os.Open(filepath.Join(filepath.Dir(s.path), "pdf", key+".pdf"))
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > maxPDFBytes {
		return "", errors.New("PDF exceeds 25 MB")
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		return "", err
	}
	if len(data) > maxPDFBytes {
		return "", errors.New("PDF exceeds 25 MB")
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
