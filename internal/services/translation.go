package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z]{2,4})?$`)

// TranslateText sends only the supplied plain text to the explicitly selected provider.
func (s *DatabaseService) TranslateText(endpoint, key, source, target, text string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("enter a translation endpoint URL without credentials or query parameters")
	}
	loopback := u.Hostname() == "127.0.0.1" || u.Hostname() == "::1" || u.Hostname() == "localhost"
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback) {
		return "", errors.New("translation requires HTTPS, or HTTP on localhost for a self-hosted provider")
	}
	if (source != "auto" && !languageCode.MatchString(source)) || !languageCode.MatchString(target) || len(key) > 4096 || strings.TrimSpace(text) == "" || len(text) > 100000 || !utf8.ValidString(text) {
		return "", errors.New("use valid language codes and 1–100,000 bytes of text")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	runes := []rune(text)
	var result strings.Builder
	for start := 0; start < len(runes); {
		end := start + 3500
		if end > len(runes) {
			end = len(runes)
		} else {
			for i := end; i > start+2000; i-- {
				if runes[i-1] == '\n' || runes[i-1] == '.' || unicode.IsSpace(runes[i-1]) {
					end = i
					break
				}
			}
		}
		form := url.Values{"q": {string(runes[start:end])}, "source": {source}, "target": {target}, "format": {"text"}}
		if key != "" {
			form.Set("api_key", key)
		}
		request, err := http.NewRequestWithContext(ctx, "POST", u.String(), strings.NewReader(form.Encode()))
		if err != nil {
			return "", errors.New("invalid translation request")
		}
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("User-Agent", "Fluxus/0.2")
		response, err := client.Do(request)
		if err != nil {
			return "", errors.New("translation provider could not be reached")
		}
		data, readErr := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
		response.Body.Close()
		if response.StatusCode != 200 {
			return "", fmt.Errorf("translation provider returned HTTP %d; check the endpoint, key, and supported languages", response.StatusCode)
		}
		if readErr != nil || len(data) > 1<<20 {
			return "", errors.New("translation response exceeds the limit")
		}
		var translated struct {
			Text string `json:"translatedText"`
		}
		if json.Unmarshal(data, &translated) != nil || strings.TrimSpace(translated.Text) == "" {
			return "", errors.New("provider did not return translated text")
		}
		if start > 0 {
			result.WriteString("\n\n")
		}
		result.WriteString(translated.Text)
		if result.Len() > 2<<20 {
			return "", errors.New("translation exceeds the 2 MB limit")
		}
		start = end
	}
	return result.String(), nil
}
