package services

import (
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/url"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

type OPMLSource struct {
	Title    string `json:"title"`
	URL      string `json:"url"`
	Category string `json:"category"`
}
type outline struct {
	Text     string    `xml:"text,attr"`
	Title    string    `xml:"title,attr,omitempty"`
	Type     string    `xml:"type,attr,omitempty"`
	URL      string    `xml:"xmlUrl,attr,omitempty"`
	Children []outline `xml:"outline"`
}
type opmlDocument struct {
	XMLName xml.Name `xml:"opml"`
	Version string   `xml:"version,attr"`
	Head    struct {
		Title string `xml:"title"`
	} `xml:"head"`
	Body struct {
		Outlines []outline `xml:"outline"`
	} `xml:"body"`
}

func (s *DatabaseService) ExportOPML() (string, error) {
	feeds, err := s.ListFeeds()
	if err != nil {
		return "", err
	}
	doc := opmlDocument{Version: "2.0"}
	doc.Head.Title = "Fluxus subscriptions"
	groups := map[string][]outline{}
	for _, feed := range feeds {
		groups[feed.Category] = append(groups[feed.Category], outline{Text: feed.Title, Title: feed.Title, Type: "rss", URL: feed.URL})
	}
	keys := []string{}
	for category := range groups {
		keys = append(keys, category)
	}
	sort.Strings(keys)
	for _, category := range keys {
		if category == "" {
			doc.Body.Outlines = append(doc.Body.Outlines, groups[category]...)
		} else {
			doc.Body.Outlines = append(doc.Body.Outlines, outline{Text: category, Children: groups[category]})
		}
	}
	result, err := xml.MarshalIndent(doc, "", "  ")
	return xml.Header + string(result), err
}
func (s *DatabaseService) ParseOPML(content string) ([]OPMLSource, error) {
	if len(content) > 1<<20 {
		return nil, errors.New("OPML file must be 1 MB or smaller")
	}
	var doc opmlDocument
	if err := xml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("failed to parse OPML: %w", err)
	}
	result := []OPMLSource{}
	seen := map[string]bool{}
	var visit func([]outline, string, int) error
	visit = func(outlines []outline, category string, depth int) error {
		if depth > 20 {
			return errors.New("OPML category nesting is too deep")
		}
		for _, item := range outlines {
			if item.URL != "" {
				address, err := resolveFeedAddress(item.URL)
				if err != nil {
					return err
				}
				u, err := url.Parse(address)
				if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
					return errors.New("OPML contains an invalid feed URL")
				}
				if !seen[address] {
					seen[address] = true
					result = append(result, OPMLSource{Title: first(item.Title, item.Text, address), URL: address, Category: category})
					if len(result) > 500 {
						return errors.New("at most 500 feeds can be imported at once")
					}
				}
			}
			nested := category
			if item.URL == "" {
				name := first(item.Text, item.Title)
				if name != "" {
					if nested != "" {
						nested += " / "
					}
					nested += name
				}
			}
			if _, err := validateCategory(nested); err != nil {
				return err
			}
			if err := visit(item.Children, nested, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(doc.Body.Outlines, "", 0); err != nil {
		return nil, err
	}
	return result, nil
}
func (s *DatabaseService) UpdateFeedDetails(id int64, title, category string) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	category, err := validateCategory(category)
	if err != nil {
		return err
	}
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) > 160 {
		return errors.New("feed title must be 160 characters or fewer")
	}
	result, err := s.db.Exec("UPDATE feeds SET custom_title=?,category=? WHERE id=?", title, category, id)
	return changed(result, err)
}
func (s *DatabaseService) BulkEditFeeds(ids []int64, category string, remove bool) error {
	if s.db == nil {
		return errors.New("database is not initialized")
	}
	if len(ids) == 0 || len(ids) > 500 {
		return errors.New("select between 1 and 500 feeds")
	}
	category, err := validateCategory(category)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range ids {
		if id <= 0 {
			return errors.New("invalid feed")
		}
	}
	if remove {
		if err = preserveNotebookCopies(tx, ids); err != nil {
			return err
		}
	}
	for _, id := range ids {
		if id <= 0 {
			return errors.New("invalid feed")
		}
		var err error
		if remove {
			if _, err = tx.Exec("DELETE FROM notification_rules WHERE feed_id=?", id); err != nil {
				return err
			}
			if _, err = tx.Exec("DELETE FROM saved_views WHERE feed_id=?", id); err != nil {
				return err
			}
			_, err = tx.Exec("DELETE FROM feeds WHERE id=?", id)
		} else {
			_, err = tx.Exec("UPDATE feeds SET category=? WHERE id=?", category, id)
		}
		if err != nil {
			return err
		}
	}
	if remove {
		if _, err = tx.Exec("DELETE FROM article_reminders WHERE NOT EXISTS(SELECT 1 FROM articles a WHERE a.canonical_key=article_reminders.canonical_key)"); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM reading_queue WHERE NOT EXISTS(SELECT 1 FROM articles a WHERE a.canonical_key=reading_queue.canonical_key)"); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ExportOPMLFile uses the native desktop save dialog rather than WebView downloads.
func (s *DatabaseService) ExportOPMLFile() (bool, error) {
	content, err := s.ExportOPML()
	if err != nil {
		return false, err
	}
	app := application.Get()
	if app == nil {
		return false, errors.New("desktop application is not running")
	}
	path, err := app.Dialog.SaveFile().SetFilename("fluxus-subscriptions.opml").PromptForSingleSelection()
	if err != nil || path == "" {
		return false, err
	}
	if err = os.WriteFile(path, []byte(content), 0600); err != nil {
		return false, err
	}
	return true, nil
}
