package services

import (
	"context"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type DiscoveredSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

var linkTags = regexp.MustCompile(`(?is)<link\b[^>]*>`)
var attributes = regexp.MustCompile("(?is)([a-zA-Z_:][-a-zA-Z0-9_:.]*)\\s*=\\s*(?:\"([^\"]*)\"|'([^']*)'|([^\\s\"'=<>`]+))")
var channelID = regexp.MustCompile(`(?:"(?:channelId|externalId)"\s*:\s*"|/channel/)(UC[a-zA-Z0-9_-]{22})`)
var youtubeID = regexp.MustCompile(`^UC[a-zA-Z0-9_-]{22}$`)

func (s *DatabaseService) DiscoverSources(address string) ([]DiscoveredSource, error) {
	address = strings.TrimSpace(address)
	if strings.HasPrefix(address, "r/") {
		address = "https://www.reddit.com/" + address
	}
	if !strings.Contains(address, "://") && !strings.ContainsAny(address, " \t\n") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("enter a valid site or feed URL")
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	one := func(title, link string) ([]DiscoveredSource, error) {
		return []DiscoveredSource{{Title: title, URL: link}}, nil
	}
	if host == "reddit.com" || strings.HasSuffix(host, ".reddit.com") {
		return nil, errors.New("Reddit discontinued RSS feeds on November 13, 2026; this URL cannot be added directly")
	}
	if host == "youtube.com" && len(parts) == 2 && parts[0] == "channel" && youtubeID.MatchString(parts[1]) {
		return one("YouTube channel", "https://www.youtube.com/feeds/videos.xml?channel_id="+parts[1])
	}
	if host == "medium.com" && len(parts) == 1 && parts[0] != "" {
		return one("Medium · "+parts[0], "https://medium.com/feed/"+parts[0])
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Fluxus/0.1 Feed Discovery")
	response, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return nil, errors.New("could not reach site: " + response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	// Read the document root only; the full feed will be validated when subscribed.
	decoder := xml.NewDecoder(strings.NewReader(string(body)))
	for i := 0; i < 20; i++ {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		if root, ok := token.(xml.StartElement); ok {
			if root.Name.Local == "rss" || root.Name.Local == "feed" {
				return one(u.Hostname(), response.Request.URL.String())
			}
			break
		}
	}
	if host == "youtube.com" {
		if match := channelID.FindSubmatch(body); len(match) > 1 {
			return one("YouTube channel", "https://www.youtube.com/feeds/videos.xml?channel_id="+string(match[1]))
		}
	}
	result := []DiscoveredSource{}
	seen := map[string]bool{}
	for _, tag := range linkTags.FindAll(body, -1) {
		attr := map[string]string{}
		for _, match := range attributes.FindAllStringSubmatch(string(tag), -1) {
			attr[strings.ToLower(match[1])] = html.UnescapeString(first(match[2], match[3], match[4]))
		}
		rel := " " + strings.ToLower(attr["rel"]) + " "
		kind := strings.ToLower(strings.Split(attr["type"], ";")[0])
		if !strings.Contains(rel, " alternate ") || (kind != "application/rss+xml" && kind != "application/atom+xml") {
			continue
		}
		href, err := url.Parse(attr["href"])
		if err != nil || attr["href"] == "" {
			continue
		}
		href = response.Request.URL.ResolveReference(href)
		href.Fragment = ""
		if href.User != nil || (href.Scheme != "https" && href.Scheme != "http") || seen[href.String()] {
			continue
		}
		seen[href.String()] = true
		result = append(result, DiscoveredSource{Title: first(attr["title"], href.Hostname()), URL: href.String()})
		if len(result) == 20 {
			break
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no RSS or Atom feed links found on this page; try the direct feed URL")
	}
	return result, nil
}
