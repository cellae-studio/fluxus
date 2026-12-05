package services

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestNewsletterImportTextAndSafeHTML(t *testing.T) {
	s := syncTestService(t)
	content := "From: Newsletter <mail@example.com>\r\nSubject: =?UTF-8?B?TmV3cyB1cGRhdGU=?=\r\nMessage-ID: <message@example.com>\r\nDate: Fri, 4 Dec 2026 10:00:00 +0000\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<p>A newsletter story</p><script>track()</script><img src='https://tracker.example.com/x'>"
	encoded := base64.StdEncoding.EncodeToString([]byte(content))
	result, err := s.ImportNewsletterEML(encoded, "Newsletters")
	if err != nil || result.Imported != 1 {
		t.Fatal(result, err)
	}
	result, err = s.ImportNewsletterEML(encoded, "Newsletters")
	if err != nil || result.Skipped != 1 {
		t.Fatal("notidempotent", err)
	}
	items, _ := s.ListArticles(0)
	if len(items) != 1 || strings.Contains(items[0].ContentText, "track()") || strings.Contains(items[0].ContentText, "tracker.example") || items[0].Title != "News update" {
		t.Fatalf("unsafeimport %+v", items)
	}
	backup, err := s.backupSnapshot()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(backup)
	if _, err = parseBackup(string(data)); err != nil {
		t.Fatal(err)
	}
}

func TestNewsletterMIMEPlaintextPreferenceAndCharsets(t *testing.T) {
	cases := []struct{ body, want string }{
		{"Content-Type: multipart/alternative; boundary=test\r\n\r\n--test\r\nContent-Type: text/html\r\n\r\n<p>HTML alternative</p>\r\n--test\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n" + base64.StdEncoding.EncodeToString([]byte("Preferred plain text")) + "\r\n--test--\r\n", "Preferred plain text"},
		{"Content-Type: text/plain; charset=iso-8859-1\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\nCaf=E9 newsletter", "Café newsletter"},
	}
	for _, tc := range cases {
		message, err := parseNewsletter([]byte("Subject: Newsletter\r\n" + tc.body))
		if err != nil || message.Text != tc.want {
			t.Fatalf("MIME %q %v", message.Text, err)
		}
	}
}
