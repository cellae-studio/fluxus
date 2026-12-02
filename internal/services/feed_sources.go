package services

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var githubName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

// Resolve repository pages and owner/repo shortcuts before storing the subscription.
// Existing RSS/Atom URLs remain usable as-is.
func resolveFeedAddress(address string) (string, error) {
	address = strings.TrimSpace(address)
	if strings.HasPrefix(strings.ToLower(address), "github.com/") {
		address = "https://" + address
	}
	if !strings.Contains(address, "://") {
		parts := strings.Split(strings.Trim(address, "/"), "/")
		if len(parts) == 2 && githubName.MatchString(parts[0]) && githubName.MatchString(parts[1]) {
			address = "https://github.com/" + strings.Join(parts, "/")
		}
	}
	u, err := url.Parse(address)
	if err != nil {
		return "", fmt.Errorf("kaynak adresi okunamadı: %w", err)
	}
	if strings.EqualFold(u.Host, "github.com") && (u.Scheme == "https" || u.Scheme == "http") && u.User == nil {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 || !githubName.MatchString(parts[0]) || !githubName.MatchString(parts[1]) {
			return "", fmt.Errorf("GitHub için bir depo adresi girin: owner/repo")
		}
		parts[1] = strings.TrimSuffix(parts[1], ".git")
		if parts[1] == "" || parts[0] == "." || parts[0] == ".." || parts[1] == "." || parts[1] == ".." {
			return "", fmt.Errorf("geçersiz GitHub depo adresi")
		}
		// Explicit Atom URLs (commits, releases, tags) are already resolved.
		if strings.HasSuffix(u.Path, ".atom") && len(parts) > 2 {
			return address, nil
		}
		if len(parts) > 2 && !(len(parts) == 3 && parts[2] == "releases") {
			return "", fmt.Errorf("GitHub depo ana sayfasını veya doğrudan Atom adresini girin")
		}
		return "https://github.com/" + strings.ToLower(parts[0]) + "/" + strings.ToLower(parts[1]) + "/releases.atom", nil
	}
	return address, nil
}

// AddGitHubRepository selects the public repository feed without requiring an API token.
func (s *DatabaseService) AddGitHubRepository(address, kind, branch, category string) (Feed, error) {
	normalized, err := resolveFeedAddress(address)
	if err != nil {
		return Feed{}, err
	}
	u, err := url.Parse(normalized)
	if err != nil || u.Host != "github.com" || u.User != nil {
		return Feed{}, fmt.Errorf("geçerli bir GitHub depo adresi girin")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		return Feed{}, fmt.Errorf("GitHub depo adresi eksik")
	}
	base := "https://github.com/" + parts[0] + "/" + parts[1]
	switch kind {
	case "releases":
		base += "/releases.atom"
	case "tags":
		base += "/tags.atom"
	case "commits":
		branch = strings.TrimSpace(branch)
		if branch == "" || strings.Contains(branch, "..") || !regexp.MustCompile(`^[A-Za-z0-9_./-]+$`).MatchString(branch) {
			return Feed{}, fmt.Errorf("commit takibi için geçerli bir dal adı girin")
		}
		base += "/commits/" + branch + ".atom"
	default:
		return Feed{}, fmt.Errorf("geçersiz GitHub takip türü")
	}
	return s.AddFeedWithCategory(base, category)
}
