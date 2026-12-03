package services

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var imageTags = regexp.MustCompile(`(?is)<img\b[^>]*>`)

type mediaResource struct {
	URL      string `xml:"url,attr"`
	Type     string `xml:"type,attr"`
	Medium   string `xml:"medium,attr"`
	Duration string `xml:"duration,attr"`
}
type mediaGroup struct {
	Contents   []mediaResource `xml:"content"`
	Thumbnails []mediaResource `xml:"thumbnail"`
}
type feedAuthor struct {
	Name string `xml:"name"`
	Text string `xml:",chardata"`
}
type itemMedia struct{ Author, ImageURL, MediaURL, MediaType, Duration string }

func mediaURL(base *url.URL, raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || raw == "" {
		return ""
	}
	u = base.ResolveReference(u)
	if u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return u.String()
}
func extractMedia(item feedItem, base *url.URL, link, summary string) itemMedia {
	result := itemMedia{Author: first(item.Author.Name, item.Author.Text, item.Creator), MediaType: "article", Duration: item.Duration}
	resources := append(append([]mediaResource{}, item.Enclosures...), item.MediaContents...)
	resources = append(resources, item.MediaGroup.Contents...)
	for _, enclosure := range item.Links {
		if enclosure.Rel == "enclosure" {
			resources = append(resources, mediaResource{URL: enclosure.Href, Type: enclosure.Type})
		}
	}
	thumbnails := append(append([]mediaResource{}, item.Thumbnails...), item.MediaGroup.Thumbnails...)
	for _, thumb := range thumbnails {
		if result.ImageURL == "" {
			result.ImageURL = mediaURL(base, thumb.URL)
		}
	}
	for _, resource := range resources {
		address := mediaURL(base, resource.URL)
		if address == "" {
			continue
		}
		kind := strings.ToLower(resource.Medium)
		mime := strings.ToLower(resource.Type)
		if strings.HasPrefix(mime, "audio/") {
			kind = "audio"
		}
		if strings.HasPrefix(mime, "video/") {
			kind = "video"
		}
		if strings.HasPrefix(mime, "image/") {
			kind = "image"
		}
		switch kind {
		case "audio", "video":
			if result.MediaURL == "" {
				result.MediaType = kind
				result.MediaURL = address
				result.Duration = first(resource.Duration, result.Duration)
			}
		case "image":
			if result.ImageURL == "" {
				result.ImageURL = address
			}
			if result.MediaType == "article" && strings.TrimSpace(summary) == "" {
				result.MediaType = "image"
			}
		}
	}
	if result.MediaType == "article" || result.MediaType == "image" {
		if u, err := url.Parse(link); err == nil && (u.Hostname() == "www.youtube.com" || u.Hostname() == "youtube.com" || u.Hostname() == "youtu.be") {
			result.MediaType = "video"
			result.MediaURL = link
		}
	}
	if result.ImageURL == "" {
		for _, tag := range imageTags.FindAllString(summary, -1) {
			for _, attr := range attributes.FindAllStringSubmatch(tag, -1) {
				if strings.EqualFold(attr[1], "src") {
					result.ImageURL = mediaURL(base, html.UnescapeString(first(attr[2], attr[3], attr[4])))
					break
				}
			}
			if result.ImageURL != "" {
				break
			}
		}
	}
	return result
}
