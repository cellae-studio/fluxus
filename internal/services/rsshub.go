package services

import (
	"errors"
	"net/url"
	"strings"
)

// RSSHubURL builds a route without fetching or subscribing to it.
func (s *DatabaseService) RSSHubURL(instance, route string) (string, error) {
	if len(instance) > 2048 || len(route) > 4096 {
		return "", errors.New("RSSHub address is too long")
	}
	base, err := url.Parse(strings.TrimSpace(instance))
	if err != nil || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Scheme != "https" && base.Scheme != "http") {
		return "", errors.New("enter an HTTP or HTTPS RSSHub instance URL without credentials or query")
	}
	path, err := url.Parse(strings.TrimSpace(route))
	if err != nil || path.IsAbs() || path.Host != "" || path.Opaque != "" || path.Fragment != "" || !strings.HasPrefix(path.Path, "/") || strings.Contains(path.Path, "\\") || path.Path == "/" {
		return "", errors.New("enter an RSSHub route beginning with /, not another website URL")
	}
	for _, part := range strings.Split(path.Path, "/") {
		if part == "." || part == ".." {
			return "", errors.New("route cannot contain parent-directory segments")
		}
	}
	base.RawPath = strings.TrimRight(base.EscapedPath(), "/") + path.EscapedPath()
	base.Path, _ = url.PathUnescape(base.RawPath)
	base.RawQuery = path.RawQuery
	return base.String(), nil
}
