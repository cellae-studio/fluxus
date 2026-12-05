package services

import (
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

var coverageNumberPattern = regexp.MustCompile(`[0-9]+(?:[._/-][0-9]+)*`)

func coverageNumbers(title string) string {
	numbers := coverageNumberPattern.FindAllString(title, -1)
	sort.Strings(numbers)
	return strings.Join(numbers, " ")
}

func coverageWords(title string) map[string]bool {
	words := map[string]bool{}
	stop := " the and for with from this that into over after before about news yeni için ile bir daha olan nasıl "
	for _, word := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if (len([]rune(word)) >= 3 || strings.IndexFunc(word, unicode.IsDigit) >= 0) && !strings.Contains(stop, " "+word+" ") {
			words[word] = true
		}
	}
	return words
}
func publicationTime(value string) time.Time {
	for _, layout := range []string{time.RFC3339, time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, "2006-01-02"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}
func similarCoverage(a, b Article) bool {
	if a.FeedID == b.FeedID || a.Title == "" || b.Title == "" {
		return false
	}
	if a.CanonicalKey != "" && a.CanonicalKey == b.CanonicalKey {
		return true
	}
	first, second := publicationTime(a.Published), publicationTime(b.Published)
	if first.IsZero() || second.IsZero() {
		return strings.EqualFold(strings.TrimSpace(a.Title), strings.TrimSpace(b.Title))
	}
	if first.Sub(second) > 72*time.Hour || second.Sub(first) > 72*time.Hour {
		return false
	}
	left, right := coverageWords(a.Title), coverageWords(b.Title)
	if len(left) < 4 || len(right) < 4 {
		return false
	}
	// Distinct model/version numbers often identify different events.
	// Compare complete sequences before tokenization loses version ordering.
	if coverageNumbers(a.Title) != coverageNumbers(b.Title) {
		return false
	}
	numbers := func(words map[string]bool) string {
		result := []string{}
		for word := range words {
			if strings.IndexFunc(word, unicode.IsDigit) >= 0 {
				result = append(result, word)
			}
		}
		sort.Strings(result)
		return strings.Join(result, " ")
	}
	if numbers(left) != numbers(right) {
		return false
	}
	common := 0
	for word := range left {
		if right[word] {
			common++
		}
	}
	return common >= 3 && float64(common)/float64(len(left)+len(right)-common) >= .55
}
func (s *DatabaseService) RelatedArticles(id int64) ([]Article, error) {
	seed, err := s.Article(id)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query("SELECT "+articleColumns+" FROM articles a WHERE a.id!=? AND "+visibleArticle+" ORDER BY a.id DESC LIMIT 3000", id)
	if err != nil {
		return nil, err
	}
	candidates, err := readArticles(rows)
	if err != nil {
		return nil, err
	}
	result := []Article{}
	seen := map[int64]bool{}
	for _, item := range candidates {
		if !seen[item.FeedID] && similarCoverage(seed, item) {
			result = append(result, item)
			seen[item.FeedID] = true
			if len(result) == 8 {
				break
			}
		}
	}
	return result, nil
}
