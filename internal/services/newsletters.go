package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const newsletterSourcePrefix = "https://fluxus.invalid/newsletters/"

type NewsletterImport struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Warnings []string `json:"warnings"`
}
type newsletterMessage struct{ Identity, Title, Author, Text, Published string }

var emailScripts = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>|<style\b[^>]*>.*?</style\s*>`)
var emailTags = regexp.MustCompile(`<[^>]*>`)

func emailText(reader io.Reader, header textproto.MIMEHeader, depth int, parts *int) (string, string, error) {
	*parts++
	if depth > 8 || *parts > 100 {
		return "", "", errors.New("email has too many MIME parts")
	}
	kind, params, err := mime.ParseMediaType(header.Get("Content-Type"))
	if err != nil {
		kind = "text/plain"
		params = map[string]string{}
	}
	disposition, _, _ := mime.ParseMediaType(header.Get("Content-Disposition"))
	if disposition == "attachment" {
		return "", "", nil
	}
	if strings.HasPrefix(kind, "multipart/") {
		boundary := params["boundary"]
		if boundary == "" {
			return "", "", errors.New("email MIME boundary is missing")
		}
		multi := multipart.NewReader(reader, boundary)
		var plain, rich string
		for {
			part, err := multi.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", "", err
			}
			p, h, err := emailText(part, part.Header, depth+1, parts)
			part.Close()
			if err != nil {
				return "", "", err
			}
			if plain == "" {
				plain = p
			}
			if rich == "" {
				rich = h
			}
		}
		return plain, rich, nil
	}
	if kind != "text/plain" && kind != "text/html" {
		return "", "", nil
	}
	switch strings.ToLower(header.Get("Content-Transfer-Encoding")) {
	case "base64":
		reader = base64.NewDecoder(base64.StdEncoding, reader)
	case "quoted-printable":
		reader = quotedprintable.NewReader(reader)
	}
	content, err := io.ReadAll(io.LimitReader(reader, (1<<20)+1))
	if err != nil || len(content) > 1<<20 {
		return "", "", errors.New("email text exceeds 1 MB or could not be decoded")
	}
	charset := strings.ToLower(params["charset"])
	var text string
	switch charset {
	case "", "utf-8", "us-ascii":
		if !utf8.Valid(content) {
			return "", "", errors.New("email text is not valid UTF-8")
		}
		text = string(content)
	case "iso-8859-1", "latin1", "latin-1":
		runes := make([]rune, len(content))
		for i, b := range content {
			runes[i] = rune(b)
		}
		text = string(runes)
	default:
		return "", "", fmt.Errorf("unsupported email charset %q; export it as UTF-8", charset)
	}
	if kind == "text/html" {
		return "", text, nil
	}
	return text, "", nil
}
func parseNewsletter(content []byte) (newsletterMessage, error) {
	var result newsletterMessage
	if len(content) > 5<<20 {
		return result, errors.New("email must be 5 MB or smaller")
	}
	message, err := mail.ReadMessage(bytes.NewReader(content))
	if err != nil {
		return result, errors.New("could not read RFC 822 email")
	}
	parts := 0
	plain, rich, err := emailText(message.Body, textproto.MIMEHeader(message.Header), 0, &parts)
	if err != nil {
		return result, err
	}
	if strings.TrimSpace(plain) == "" {
		plain = html.UnescapeString(emailTags.ReplaceAllString(emailScripts.ReplaceAllString(rich, ""), " "))
	}
	result.Text = strings.TrimSpace(plain)
	if result.Text == "" || len(result.Text) > 1<<20 {
		return result, errors.New("email has no supported text body (maximum 1 MB)")
	}
	decoder := new(mime.WordDecoder)
	decode := func(value string) string {
		decoded, err := decoder.DecodeHeader(value)
		if err != nil {
			return value
		}
		return decoded
	}
	result.Title = decode(message.Header.Get("Subject"))
	if result.Title == "" {
		result.Title = "Newsletter"
	}
	if utf8.RuneCountInString(result.Title) > 300 {
		result.Title = string([]rune(result.Title)[:300])
	}
	result.Author = decode(message.Header.Get("From"))
	if len(result.Author) > 1000 {
		result.Author = string([]rune(result.Author)[:min(300, len([]rune(result.Author)))])
	}
	if date, err := mail.ParseDate(message.Header.Get("Date")); err == nil {
		result.Published = date.UTC().Format(time.RFC3339)
	}
	identity := strings.TrimSpace(message.Header.Get("Message-ID"))
	if identity == "" {
		hash := sha256.Sum256(content)
		identity = hex.EncodeToString(hash[:])
	}
	hash := sha256.Sum256([]byte(identity))
	result.Identity = hex.EncodeToString(hash[:])
	return result, nil
}
func newsletterFeedURL(label string) string {
	hash := sha256.Sum256([]byte(label))
	return newsletterSourcePrefix + hex.EncodeToString(hash[:])
}
func (s *DatabaseService) storeNewsletters(source, label string, messages []newsletterMessage) (NewsletterImport, error) {
	result := NewsletterImport{Warnings: []string{}}
	if s.db == nil {
		return result, errors.New("database is not initialized")
	}
	if strings.TrimSpace(label) == "" || utf8.RuneCountInString(label) > 80 {
		return result, errors.New("mailbox label must be 1–80 characters")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR IGNORE INTO feeds(url,title,paused) VALUES(?,?,1)", source, label); err != nil {
		return result, err
	}
	var feedID int64
	if err = tx.QueryRow("SELECT id FROM feeds WHERE url=?", source).Scan(&feedID); err != nil {
		return result, err
	}
	for _, message := range messages {
		summary := []rune(message.Text)
		if len(summary) > 500 {
			summary = summary[:500]
		}
		outcome, err := tx.Exec(`INSERT OR IGNORE INTO articles(feed_id,identity,title,url,summary,published,canonical_key,author,content_text) VALUES(?,?,?,'',?,?,?,?,?)`, feedID, message.Identity, message.Title, html.EscapeString(string(summary)), message.Published, canonicalArticleKey("", feedID, message.Identity), message.Author, message.Text)
		if err != nil {
			return result, err
		}
		count, err := outcome.RowsAffected()
		if err != nil {
			return result, err
		}
		if count == 0 {
			result.Skipped++
		} else {
			result.Imported++
		}
	}
	if err = tx.Commit(); err != nil {
		return NewsletterImport{}, err
	}
	return result, nil
}
func (s *DatabaseService) ImportNewsletterEML(encoded, label string) (NewsletterImport, error) {
	if len(encoded) > 7<<20 {
		return NewsletterImport{}, errors.New("email must be 5 MB or smaller")
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return NewsletterImport{}, errors.New("invalid encoded email")
	}
	message, err := parseNewsletter(content)
	if err != nil {
		return NewsletterImport{}, err
	}
	return s.storeNewsletters(newsletterFeedURL("import:"+label), label, []newsletterMessage{message})
}
