package services

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SourcePreview struct {
	URL      string    `json:"url"`
	Title    string    `json:"title"`
	IconURL  string    `json:"iconUrl"`
	Articles []Article `json:"articles"`
}

// PreviewSource fetches an RSS/Atom document without changing subscriptions or reading state.
func (s *DatabaseService) PreviewSource(address string) (SourcePreview, error) {
	result := SourcePreview{Articles: []Article{}}
	address, err := resolveFeedAddress(address)
	if err != nil {
		return result, err
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return result, errors.New("enter a valid HTTP or HTTPS feed URL")
	}
	u.Fragment = ""
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return result, err
	}
	req.Header.Set("User-Agent", "Fluxus/0.2 Feed Preview")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return result, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return result, fmt.Errorf("feed returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (5<<20)+1))
	if err != nil {
		return result, err
	}
	if len(body) > 5<<20 {
		return result, errors.New("feed exceeds the 5 MB limit")
	}
	var doc feedDocument
	if err = xml.Unmarshal(body, &doc); err != nil {
		return result, fmt.Errorf("failed to parse feed XML: %w", err)
	}
	title, items := doc.Channel.Title, doc.Channel.Items
	switch doc.XMLName.Local {
	case "rss":
	case "feed":
		title, items = doc.Title, doc.Entries
	default:
		return result, errors.New("URL does not contain an RSS or Atom feed")
	}
	result.URL = u.String()
	result.Title = first(title, u.Host)
	result.IconURL = mediaURL(response.Request.URL, first(doc.Channel.Image.URL, doc.Icon, doc.Logo))
	for _, item := range items {
		if len(result.Articles) == 5 {
			break
		}
		link := ""
		for _, l := range item.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				link = first(l.Href, l.Text)
				break
			}
		}
		link = mediaURL(response.Request.URL, link)
		summary := first(item.Encoded, item.Description, item.Summary, item.Content)
		media := extractMedia(item, response.Request.URL, link, summary)
		result.Articles = append(result.Articles, Article{Title: first(item.Title, "Untitled"), URL: link, Summary: summary, Published: first(item.Date, item.Published, item.Updated), Author: media.Author, ImageURL: media.ImageURL, MediaURL: media.MediaURL, MediaType: media.MediaType, Duration: media.Duration})
	}
	result.Title = strings.TrimSpace(result.Title)
	return result, nil
}
