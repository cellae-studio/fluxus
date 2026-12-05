package services

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxTranscriptBytes = 2 << 20

type TranscriptCue struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
	Timed bool    `json:"timed"`
}

func transcriptTime(value string) (float64, error) {
	parts := strings.Split(strings.ReplaceAll(value, ",", "."), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, errors.New("invalid transcript timestamp")
	}
	total := float64(0)
	for i, part := range parts {
		n, err := strconv.ParseFloat(part, 64)
		if err != nil || n < 0 || n != n || n > 31536000 || (i > 0 && n >= 60) {
			return 0, errors.New("invalid transcript timestamp")
		}
		total = total*60 + n
	}
	if total > 31536000 {
		return 0, errors.New("transcript timestamp exceeds one year")
	}
	return total, nil
}

func parseTranscript(raw string) ([]TranscriptCue, error) {
	if len(raw) > maxTranscriptBytes || !utf8.ValidString(raw) || strings.IndexByte(raw, 0) >= 0 {
		return nil, errors.New("transcript must be valid UTF-8 text of at most 2 MB")
	}
	raw = strings.TrimSpace(strings.TrimPrefix(strings.ReplaceAll(raw, "\r\n", "\n"), "\ufeff"))
	cues := []TranscriptCue{}
	if raw == "" {
		return cues, nil
	}
	if !strings.Contains(raw, "-->") {
		if strings.HasPrefix(strings.ToLower(raw), "<!doctype html") || strings.HasPrefix(strings.ToLower(raw), "<html") {
			return nil, errors.New("expected transcript text, received HTML")
		}
		return []TranscriptCue{{Text: raw}}, nil
	}
	lines := strings.Split(raw, "\n")
	for i := 0; i < len(lines); i++ {
		if !strings.Contains(lines[i], "-->") {
			continue
		}
		stamps := strings.SplitN(lines[i], "-->", 2)
		left := strings.TrimSpace(stamps[0])
		right := strings.Fields(stamps[1])
		if len(right) == 0 {
			return nil, errors.New("missing transcript end time")
		}
		start, err := transcriptTime(left)
		if err != nil {
			return nil, err
		}
		end, err := transcriptTime(right[0])
		if err != nil || end <= start {
			return nil, errors.New("transcript cue must end after it starts")
		}
		text := []string{}
		for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
			i++
			if strings.Contains(lines[i], "-->") {
				return nil, errors.New("separate transcript cues with a blank line")
			}
			text = append(text, lines[i])
		}
		if len(text) > 0 {
			cues = append(cues, TranscriptCue{Start: start, End: end, Text: strings.Join(text, "\n"), Timed: true})
		}
		if len(cues) > 20000 {
			return nil, errors.New("transcript exceeds 20,000 cues")
		}
	}
	if len(cues) == 0 {
		return nil, errors.New("no transcript cues found")
	}
	return cues, nil
}

func (s *DatabaseService) ArticleTranscript(id int64) ([]TranscriptCue, error) {
	a, err := s.Article(id)
	if err != nil {
		return nil, err
	}
	return parseTranscript(a.Transcript)
}
func (s *DatabaseService) SaveTranscript(id int64, raw string) ([]TranscriptCue, error) {
	cues, err := parseTranscript(raw)
	if err != nil {
		return nil, err
	}
	if s.db == nil {
		return nil, errors.New("database is not initialized")
	}
	result, err := s.db.Exec("UPDATE articles SET transcript=? WHERE id=? OR (canonical_key!='' AND canonical_key=(SELECT canonical_key FROM articles WHERE id=?))", raw, id, id)
	if err = changed(result, err); err != nil {
		return nil, err
	}
	return cues, nil
}
func (s *DatabaseService) FetchPublishedTranscript(id int64) (string, error) {
	// Fetch only: the caller saves after checking its library session is still current.
	a, err := s.Article(id)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(a.TranscriptURL)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("this episode has no supported publisher transcript")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Fluxus RSS Reader")
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") {
			return errors.New("unsupported transcript redirect")
		}
		return nil
	}}
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("transcript returned HTTP %d", response.StatusCode)
	}
	if strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "html") {
		return "", errors.New("publisher returned HTML instead of transcript text")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxTranscriptBytes+1))
	if err != nil {
		return "", err
	}
	if _, err = parseTranscript(string(body)); err != nil {
		return "", err
	}
	return string(body), nil
}
