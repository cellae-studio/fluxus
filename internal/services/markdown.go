package services

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const markdownLimit = 10 << 20

func markdownText(value string) string {
	return strings.NewReplacer("\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "#", "\\#", "|", "\\|", "!", "\\!").Replace(value)
}

// NotebookMarkdown exports every annotation, including articles outside the current page.
func (s *DatabaseService) NotebookMarkdown() (string, error) {
	if s.db == nil {
		return "", errors.New("database is not initialized")
	}
	rows, err := s.db.Query(`SELECT a.canonical_key,a.title,a.url,n.quote,n.text,n.created_at FROM article_notes n JOIN articles a ON a.id=n.article_id ORDER BY a.canonical_key,n.created_at,n.id`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var result strings.Builder
	result.WriteString("# Fluxus notebook\n\n")
	previous := ""
	first := true
	for rows.Next() {
		var key, title, address, quote, note, created string
		if err = rows.Scan(&key, &title, &address, &quote, &note, &created); err != nil {
			return "", err
		}
		if first || key != previous {
			result.WriteString("## " + markdownText(title) + "\n\n")
			if address != "" {
				result.WriteString("Source: " + markdownText(address) + "\n\n")
			}
			previous = key
			first = false
		}
		result.WriteString("### " + markdownText(created) + "\n\n")
		if quote != "" {
			result.WriteString("> " + strings.ReplaceAll(markdownText(quote), "\n", "\n> ") + "\n\n")
		}
		if note != "" {
			result.WriteString(markdownText(note) + "\n\n")
		}
		if result.Len() > markdownLimit {
			return "", errors.New("notebook exceeds the 10 MB export limit")
		}
	}
	if err = rows.Err(); err != nil {
		return "", err
	}
	return result.String(), nil
}

func markdownFilename(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\\:*?"<>|`, r) {
			return '-'
		}
		return r
	}, name)
	name = strings.Trim(name, " .")
	name = strings.TrimSuffix(name, ".md")
	if len([]rune(name)) > 100 {
		name = string([]rune(name)[:100])
	}
	if name == "" {
		name = "fluxus-" + time.Now().Format("2006-01-02")
	}
	stem := strings.ToLower(strings.Split(name, ".")[0])
	if stem == "con" || stem == "prn" || stem == "aux" || stem == "nul" || (len(stem) == 4 && (strings.HasPrefix(stem, "com") || strings.HasPrefix(stem, "lpt")) && stem[3] >= '1' && stem[3] <= '9') {
		name = "fluxus-" + name
	}
	return name + ".md"
}
func protectedExportPath(path, database string) bool {
	if database == "" {
		return false
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return true
	}
	target, _ := os.Stat(absolute)
	for _, p := range []string{database, database + "-wal", database + "-shm"} {
		other, err := filepath.Abs(p)
		if err != nil {
			return true
		}
		if absolute == other || ((runtime.GOOS == "darwin" || runtime.GOOS == "windows") && strings.EqualFold(absolute, other)) {
			return true
		}
		existing, _ := os.Stat(other)
		if target != nil && existing != nil && os.SameFile(target, existing) {
			return true
		}
	}
	return false
}

// SaveMarkdownFile always asks for a destination; frontend callers cannot write arbitrary paths.
func (s *DatabaseService) SaveMarkdownFile(name, content string) (bool, error) {
	if len(content) > markdownLimit || !utf8.ValidString(content) {
		return false, errors.New("Markdown must be valid UTF-8 and 10 MB or smaller")
	}
	app := application.Get()
	if app == nil {
		return false, errors.New("desktop application is not running")
	}
	path, err := app.Dialog.SaveFile().SetFilename(markdownFilename(name)).PromptForSingleSelection()
	if err != nil || path == "" {
		return false, err
	}
	if protectedExportPath(path, s.path) {
		return false, errors.New("cannot overwrite the application database")
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".fluxus-markdown-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(file.Name())
	if _, err = file.WriteString(content); err != nil {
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
	if err = os.Rename(file.Name(), path); err != nil {
		return false, fmt.Errorf("save Markdown: %w", err)
	}
	return true, nil
}
