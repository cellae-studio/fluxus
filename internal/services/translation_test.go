package services

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type translationTransport struct{ calls int }

func (t *translationTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	t.calls++
	r.ParseForm()
	data, _ := json.Marshal(map[string]string{"translatedText": "translated:" + r.Form.Get("q")})
	return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(string(data))), Request: r}, nil
}
func TestTranslationValidatesAndChunksPlainText(t *testing.T) {
	previous := http.DefaultTransport
	defer func() { http.DefaultTransport = previous }()
	transport := &translationTransport{}
	http.DefaultTransport = transport
	s := &DatabaseService{}
	result, err := s.TranslateText("https://translate.example.com/translate", "", "auto", "tr", strings.Repeat("A", 7100))
	if err != nil || transport.calls != 3 || strings.Count(result, "A") != 7100 {
		t.Fatalf("chunks %d %v", transport.calls, err)
	}
	for _, endpoint := range []string{"http://example.com/translate", "https://user:pass@example.com/translate", "file:///tmp/a", "https://example.com/translate?key=secret"} {
		if _, err = s.TranslateText(endpoint, "", "auto", "tr", "Text"); err == nil {
			t.Fatalf("invalid endpointaccepted %s", endpoint)
		}
	}
}
