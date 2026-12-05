package services

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type syncRecord map[string]json.RawMessage
type syncDocument struct {
	Version int                   `json:"version"`
	Records map[string]syncRecord `json:"records"`
}

func syncKey(kind, identity string) string {
	hash := sha256.Sum256([]byte(identity))
	return kind + ":" + hex.EncodeToString(hash[:])
}
func recordOf(value any) syncRecord {
	data, _ := json.Marshal(value)
	var r syncRecord
	_ = json.Unmarshal(data, &r)
	return r
}
func putField(r syncRecord, key string, value any) { r[key], _ = json.Marshal(value) }
func textField(r syncRecord, key string) string {
	var value string
	_ = json.Unmarshal(r[key], &value)
	return value
}

func requiredTextField(r syncRecord, key string) (string, error) {
	raw := bytes.TrimSpace(r[key])
	if len(raw) == 0 || raw[0] != '"' {
		return "", fmt.Errorf("sync field %s must be a string", key)
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}
func decodeRecord(r syncRecord, target any) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
func portableBackup(b readerBackup) syncDocument {
	doc := syncDocument{Version: 1, Records: map[string]syncRecord{}}
	podcasts := map[string]PodcastPosition{}
	for _, p := range b.Podcasts {
		podcasts[p.CanonicalKey] = p
	}
	feeds := map[int64]string{}
	groups := map[int64]string{}
	articles := map[int64]string{}
	canon := map[string]string{}
	keys := map[int64]string{}
	canonicalURLs := map[int64]string{}
	logicalArticles := map[int64]string{}
	logicalKeys := map[string]string{}
	for _, f := range b.Feeds {
		feeds[f.ID] = f.URL
		r := recordOf(f)
		for _, field := range []string{"id", "lastChecked", "lastError", "lastSuccess", "errorCount", "nextRetry", "lastNewArticle"} {
			delete(r, field)
		}
		doc.Records[syncKey("feed", f.URL)] = r
	}
	for _, c := range b.Collections {
		key := syncKey("collection", c.Name)
		groups[c.ID] = key
		doc.Records[key] = recordOf(map[string]string{"name": c.Name})
	}
	for _, a := range b.Articles {
		key := syncKey("article", feeds[a.FeedID]+"\x00"+a.Identity)
		articles[a.ID] = key
		canonical := canonicalArticleKey(a.URL, a.FeedID, a.Identity)
		keys[a.ID] = canonical
		logical := feeds[a.FeedID] + "\x00" + a.Identity
		if a.URL != "" {
			logical = canonicalArticleKey(a.URL, 1, "")
			canonicalURLs[a.ID] = logical
		}
		stateKey := syncKey("state", logical)
		logicalArticles[a.ID] = logical
		logicalKeys[canonical] = logical
		state := recordOf(map[string]any{"isRead": a.IsRead, "saved": a.Saved, "progress": a.Progress, "lastOpened": a.LastOpened, "contentText": a.ContentText, "contentMarkup": a.ContentMarkup, "transcript": a.Transcript})
		if previous := doc.Records[stateKey]; previous != nil {
			var old Article
			_ = decodeRecord(previous, &old)
			putField(state, "isRead", old.IsRead || a.IsRead)
			putField(state, "saved", old.Saved || a.Saved)
			if old.Progress > a.Progress {
				putField(state, "progress", old.Progress)
			}
			if old.LastOpened > a.LastOpened {
				putField(state, "lastOpened", old.LastOpened)
			}
			if old.Transcript != "" && a.Transcript == "" {
				putField(state, "transcript", old.Transcript)
			}
			if len(old.ContentText) > len(a.ContentText) {
				putField(state, "contentText", old.ContentText)
				putField(state, "contentMarkup", old.ContentMarkup)
			}
		}
		if p, ok := podcasts[canonical]; ok {
			data := recordOf(p)
			delete(data, "canonicalKey")
			putField(state, "podcast", data)
		}
		doc.Records[stateKey] = state
		if canon[canonical] == "" || key < canon[canonical] {
			canon[canonical] = key
		}
		r := recordOf(a)
		delete(r, "id")
		delete(r, "feedId")
		delete(r, "canonicalKey")
		for _, field := range []string{"isRead", "saved", "progress", "lastOpened", "contentText", "contentMarkup", "transcript"} {
			delete(r, field)
		}
		putField(r, "_state", stateKey)
		putField(r, "_feed", feeds[a.FeedID])
		doc.Records[key] = r
	}
	ref := func(id int64) string {
		if key := canon[keys[id]]; key != "" {
			return key
		}
		return articles[id]
	}
	canonicalURL := func(id int64) string { return canonicalURLs[id] }
	for _, entry := range b.CollectionArticles {
		group, article := groups[entry.CollectionID], ref(entry.ArticleID)
		if group == "" || article == "" {
			continue
		}
		r := recordOf(map[string]string{"_collection": group, "_article": article, "_canonical": canonicalURL(entry.ArticleID)})
		doc.Records[syncKey("membership", group+"\x00"+logicalArticles[entry.ArticleID])] = r
	}
	for _, n := range b.Notes {
		if n.UID == "" {
			n.UID = legacyNoteUID(n)
		}
		article := ref(n.ArticleID)
		r := recordOf(n)
		delete(r, "id")
		delete(r, "articleId")
		putField(r, "_article", article)
		putField(r, "_canonical", canonicalURL(n.ArticleID))
		doc.Records[syncKey("note", n.UID)] = r
	}
	for _, file := range b.Research {
		doc.Records[syncKey("research", file.Name)] = recordOf(map[string]string{"_collection": syncKey("collection", file.Name), "text": file.Text})
	}
	for _, link := range b.NoteLinks {
		doc.Records[syncKey("note-link", link.From+"\x00"+link.To)] = recordOf(map[string]string{"_from": syncKey("note", link.From), "_to": syncKey("note", link.To), "label": link.Label})
	}
	for _, key := range b.Hidden {
		if article := canon[key]; article != "" {
			canonical := ""
			if textField(doc.Records[article], "url") != "" {
				canonical = logicalKeys[key]
			}
			doc.Records[syncKey("hidden", logicalKeys[key])] = recordOf(map[string]string{"_article": article, "_canonical": canonical})
		}
	}
	for _, reminder := range b.Reminders {
		if article := canon[reminder.CanonicalKey]; article != "" {
			canonical := ""
			if textField(doc.Records[article], "url") != "" {
				canonical = logicalKeys[reminder.CanonicalKey]
			}
			doc.Records[syncKey("reminder", logicalKeys[reminder.CanonicalKey])] = recordOf(map[string]string{"_article": article, "_canonical": canonical, "dueAt": reminder.DueAt})
		}
	}
	queue := []string{}
	for _, key := range b.ReadingQueue {
		if article := canon[key]; article != "" {
			queue = append(queue, article)
		}
	}
	doc.Records["queue:default"] = recordOf(map[string]any{"items": queue})
	for _, v := range b.Views {
		r := recordOf(v)
		delete(r, "id")
		delete(r, "feedId")
		delete(r, "collectionId")
		putField(r, "_feed", feeds[v.FeedID])
		putField(r, "_collection", groups[v.CollectionID])
		doc.Records[syncKey("view", v.Name)] = r
	}
	for _, r := range b.Rules {
		data := recordOf(r)
		delete(data, "id")
		delete(data, "feedId")
		putField(data, "_feed", feeds[r.FeedID])
		doc.Records[syncKey("notification", r.Name)] = data
	}
	for _, r := range b.Automation {
		if r.Action == "collection" && groups[r.CollectionID] == "" {
			continue
		}
		data := recordOf(r)
		delete(data, "id")
		delete(data, "collectionId")
		putField(data, "_collection", groups[r.CollectionID])
		doc.Records[syncKey("automation", r.Name)] = data
	}
	return doc
}

// Validate received references before merge. restorePortable deliberately prunes
// references after a legitimate three-way deletion and cannot validate input.
func validateSyncReferences(doc syncDocument) error {
	if doc.Version != 1 || doc.Records == nil || len(doc.Records) > 1500000 {
		return errors.New("invalid Fluxus sync document")
	}
	feeds := map[string]bool{}
	for key, record := range doc.Records {
		if strings.HasPrefix(key, "feed:") {
			feeds[textField(record, "url")] = true
		}
	}
	ref := func(record syncRecord, field, kind string, required bool) error {
		var value string
		if raw, ok := record[field]; ok {
			if err := json.Unmarshal(raw, &value); err != nil {
				return fmt.Errorf("invalid sync reference %s", field)
			}
		}
		if value == "" {
			if required {
				return fmt.Errorf("missing sync reference %s", field)
			}
			return nil
		}
		if kind == "feed" {
			if feeds[value] {
				return nil
			}
		} else if strings.HasPrefix(value, kind+":") && doc.Records[value] != nil {
			return nil
		}
		return fmt.Errorf("orphan sync reference %s", field)
	}
	for key, record := range doc.Records {
		kind, _, _ := strings.Cut(key, ":")
		switch kind {
		case "article":
			if err := ref(record, "_feed", "feed", true); err != nil {
				return err
			}
			if err := ref(record, "_state", "state", true); err != nil {
				return err
			}
		case "research":
			if err := ref(record, "_collection", "collection", true); err != nil {
				return err
			}
		case "note-link":
			if err := ref(record, "_from", "note", true); err != nil {
				return err
			}
			if err := ref(record, "_to", "note", true); err != nil {
				return err
			}
		case "membership":
			if err := ref(record, "_collection", "collection", true); err != nil {
				return err
			}
			if err := ref(record, "_article", "article", true); err != nil {
				return err
			}
		case "reminder":
			if _, err := requiredTextField(record, "dueAt"); err != nil {
				return err
			}
			if err := ref(record, "_article", "article", true); err != nil {
				return err
			}
		case "note", "hidden":
			if err := ref(record, "_article", "article", true); err != nil {
				return err
			}
		case "view":
			if err := ref(record, "_feed", "feed", false); err != nil {
				return err
			}
			if err := ref(record, "_collection", "collection", false); err != nil {
				return err
			}
		case "notification":
			if err := ref(record, "_feed", "feed", false); err != nil {
				return err
			}
		case "automation":
			if err := ref(record, "_collection", "collection", textField(record, "action") == "collection"); err != nil {
				return err
			}
		case "queue":
			var items []string
			if err := json.Unmarshal(record["items"], &items); err != nil {
				return err
			}
			for _, item := range items {
				if !strings.HasPrefix(item, "article:") || doc.Records[item] == nil {
					return errors.New("orphan sync queue reference")
				}
			}
		}
	}
	return nil
}

func normalizeSyncIDs(doc syncDocument) (syncDocument, error) {
	result := syncDocument{Version: doc.Version, Records: map[string]syncRecord{}}
	noteKeys := map[string]string{}
	for key, record := range doc.Records {
		if strings.HasPrefix(key, "membership:") || strings.HasPrefix(key, "hidden:") || strings.HasPrefix(key, "reminder:") {
			article := doc.Records[textField(record, "_article")]
			logical := textField(article, "_feed") + "\x00" + textField(article, "identity")
			canonical := ""
			if address := textField(article, "url"); address != "" {
				logical = canonicalArticleKey(address, 1, "")
				canonical = logical
			}
			copy := syncRecord{}
			for field, value := range record {
				copy[field] = value
			}
			record = copy
			putField(record, "_canonical", canonical)
			if strings.HasPrefix(key, "membership:") {
				key = syncKey("membership", textField(record, "_collection")+"\x00"+logical)
			} else if strings.HasPrefix(key, "reminder:") {
				key = syncKey("reminder", logical)
				if _, exists := result.Records[key]; exists {
					return doc, errors.New("duplicate sync reminder identity")
				}
			} else {
				key = syncKey("hidden", logical)
			}
		}
		if strings.HasPrefix(key, "note:") {
			oldKey := key
			var uid string
			if raw, ok := record["uid"]; ok {
				if err := json.Unmarshal(raw, &uid); err != nil {
					return doc, errors.New("invalid sync note identity")
				}
			}
			if uid == "" {
				uid = strings.TrimPrefix(syncKey("legacy-note", key), "legacy-note:")
				copy := syncRecord{}
				for field, value := range record {
					copy[field] = value
				}
				record = copy
				putField(record, "uid", uid)
			}
			if !validNoteUID(uid) {
				return doc, errors.New("invalid sync note identity")
			}
			key = syncKey("note", uid)
			noteKeys[oldKey] = key
			if result.Records[key] != nil {
				return doc, errors.New("duplicate sync note identity")
			}
		}
		result.Records[key] = record
	}
	for key, record := range result.Records {
		if !strings.HasPrefix(key, "note-link:") {
			continue
		}
		copy := syncRecord{}
		for field, value := range record {
			copy[field] = value
		}
		for _, field := range []string{"_from", "_to"} {
			if normalized, ok := noteKeys[textField(record, field)]; ok {
				putField(copy, field, normalized)
			}
		}
		result.Records[key] = copy
	}
	if err := validateSyncReferences(result); err != nil {
		return doc, err
	}
	return result, nil
}
func restorePortable(doc syncDocument) (readerBackup, error) {
	b := readerBackup{Version: 1, CreatedAt: time.Now().UTC().Format(time.RFC3339)}
	if doc.Version != 1 || doc.Records == nil || len(doc.Records) > 1500000 {
		return b, errors.New("invalid Fluxus sync document")
	}
	ordered := make([]string, 0, len(doc.Records))
	for key, record := range doc.Records {
		kind, _, ok := strings.Cut(key, ":")
		if !ok || !strings.Contains("|feed|article|state|collection|membership|note|hidden|queue|view|notification|automation|research|note-link|reminder|", "|"+kind+"|") || len(record) > 50 {
			return b, errors.New("invalid sync record")
		}
		ordered = append(ordered, key)
	}
	sort.Strings(ordered)
	feeds := map[string]int64{}
	groups := map[string]int64{}
	articles := map[string]int64{}
	canonical := map[string]int64{}
	articleKeys := map[int64]string{}
	podcastKeys := map[string]bool{}
	for _, key := range ordered {
		if strings.HasPrefix(key, "feed:") {
			var f backupFeed
			if err := decodeRecord(doc.Records[key], &f); err != nil {
				return b, err
			}
			f.ID = int64(len(b.Feeds) + 1)
			feeds[f.URL] = f.ID
			b.Feeds = append(b.Feeds, f)
		} else if strings.HasPrefix(key, "collection:") {
			var c Collection
			if err := decodeRecord(doc.Records[key], &c); err != nil {
				return b, err
			}
			c.ID = int64(len(b.Collections) + 1)
			groups[key] = c.ID
			b.Collections = append(b.Collections, c)
		}
	}
	for _, key := range ordered {
		if !strings.HasPrefix(key, "article:") {
			continue
		}
		r := doc.Records[key]
		feed := feeds[textField(r, "_feed")]
		if feed == 0 {
			continue
		}
		var a backupArticle
		if err := decodeRecord(r, &a); err != nil {
			return b, err
		}
		state := doc.Records[textField(r, "_state")]
		if state == nil {
			return b, errors.New("article sync state missing")
		}
		if err := decodeRecord(state, &a.Article); err != nil {
			return b, err
		}
		a.ID = int64(len(b.Articles) + 1)
		a.FeedID = feed
		a.CanonicalKey = canonicalArticleKey(a.URL, a.FeedID, a.Identity)
		if raw, ok := state["podcast"]; ok && !podcastKeys[a.CanonicalKey] {
			var p PodcastPosition
			if err := json.Unmarshal(raw, &p); err != nil {
				return b, err
			}
			p.CanonicalKey = a.CanonicalKey
			b.Podcasts = append(b.Podcasts, p)
			podcastKeys[a.CanonicalKey] = true
		}
		articles[key] = a.ID
		articleKeys[a.ID] = a.CanonicalKey
		if a.URL != "" {
			canonical[canonicalArticleKey(a.URL, 1, "")] = a.ID
		}
		b.Articles = append(b.Articles, a)
	}
	resolve := func(r syncRecord) int64 {
		if id := articles[textField(r, "_article")]; id != 0 {
			return id
		}
		return canonical[textField(r, "_canonical")]
	}
	notesSeen := map[string]bool{}
	membershipSeen := map[collectionEntry]bool{}
	hiddenSeen := map[string]bool{}
	for _, key := range ordered {
		r := doc.Records[key]
		switch {
		case strings.HasPrefix(key, "membership:"):
			id, group := resolve(r), groups[textField(r, "_collection")]
			if id != 0 && group != 0 {
				entry := collectionEntry{group, id}
				if !membershipSeen[entry] {
					b.CollectionArticles = append(b.CollectionArticles, entry)
					membershipSeen[entry] = true
				}
			}
		case strings.HasPrefix(key, "note:"):
			id := resolve(r)
			if id != 0 {
				var n ArticleNote
				if err := decodeRecord(r, &n); err != nil {
					return b, err
				}
				if n.UID == "" {
					n.UID = strings.TrimPrefix(syncKey("legacy-note", key), "legacy-note:")
				}
				if !notesSeen[n.UID] {
					notesSeen[n.UID] = true
					n.ID = int64(len(b.Notes) + 1)
					n.ArticleID = id
					b.Notes = append(b.Notes, n)
				}
			}
		case strings.HasPrefix(key, "reminder:"):
			if id := resolve(r); id != 0 {
				due, err := requiredTextField(r, "dueAt")
				if err != nil {
					return b, err
				}
				b.Reminders = append(b.Reminders, ArticleReminder{CanonicalKey: articleKeys[id], DueAt: due})
			}
		case strings.HasPrefix(key, "hidden:"):
			if id := resolve(r); id != 0 && !hiddenSeen[articleKeys[id]] {
				b.Hidden = append(b.Hidden, articleKeys[id])
				hiddenSeen[articleKeys[id]] = true
			}
		case strings.HasPrefix(key, "view:"):
			var v SavedView
			if err := decodeRecord(r, &v); err != nil {
				return b, err
			}
			feed, group := textField(r, "_feed"), textField(r, "_collection")
			if (feed != "" && feeds[feed] == 0) || (group != "" && groups[group] == 0) {
				continue
			}
			v.ID = int64(len(b.Views) + 1)
			v.FeedID = feeds[feed]
			v.CollectionID = groups[group]
			b.Views = append(b.Views, v)
		case strings.HasPrefix(key, "notification:"):
			var n NotificationRule
			if err := decodeRecord(r, &n); err != nil {
				return b, err
			}
			feed := textField(r, "_feed")
			if feed != "" && feeds[feed] == 0 {
				continue
			}
			n.ID = int64(len(b.Rules) + 1)
			n.FeedID = feeds[feed]
			b.Rules = append(b.Rules, n)
		case strings.HasPrefix(key, "automation:"):
			var rule AutomationRule
			if err := decodeRecord(r, &rule); err != nil {
				return b, err
			}
			rule.CollectionID = groups[textField(r, "_collection")]
			if rule.Action == "collection" && rule.CollectionID == 0 {
				continue
			}
			rule.ID = int64(len(b.Automation) + 1)
			b.Automation = append(b.Automation, rule)
		}
	}
	if queue, ok := doc.Records["queue:default"]; ok {
		var refs []string
		if err := json.Unmarshal(queue["items"], &refs); err != nil {
			return b, err
		}
		seen := map[string]bool{}
		for _, ref := range refs {
			if id := articles[ref]; id != 0 && !seen[articleKeys[id]] {
				b.ReadingQueue = append(b.ReadingQueue, articleKeys[id])
				seen[articleKeys[id]] = true
			}
		}
	}
	for _, key := range ordered {
		r := doc.Records[key]
		if strings.HasPrefix(key, "research:") {
			text, err := requiredTextField(r, "text")
			if err != nil {
				return b, err
			}
			if id := groups[textField(r, "_collection")]; id != 0 {
				b.Research = append(b.Research, ResearchSummary{Name: b.Collections[id-1].Name, Text: text})
			}
		} else if strings.HasPrefix(key, "note-link:") {
			label, err := requiredTextField(r, "label")
			if err != nil {
				return b, err
			}
			from := textField(doc.Records[textField(r, "_from")], "uid")
			to := textField(doc.Records[textField(r, "_to")], "uid")
			if notesSeen[from] && notesSeen[to] {
				b.NoteLinks = append(b.NoteLinks, ResearchLink{From: from, To: to, Label: label})
			}
		}
	}
	data, err := json.Marshal(b)
	if err != nil {
		return b, err
	}
	return parseBackup(string(data))
}
func sameRecord(a, b syncRecord) bool {
	first, _ := json.Marshal(a)
	second, _ := json.Marshal(b)
	return bytes.Equal(first, second)
}

func sameSyncRecord(key string, a, b syncRecord) bool {
	if a != nil && b != nil && (strings.HasPrefix(key, "membership:") || strings.HasPrefix(key, "hidden:") || strings.HasPrefix(key, "note:") || strings.HasPrefix(key, "reminder:")) && textField(a, "_canonical") != "" && textField(a, "_canonical") == textField(b, "_canonical") {
		first, second := syncRecord{}, syncRecord{}
		for field, value := range a {
			if field != "_article" {
				first[field] = value
			}
		}
		for field, value := range b {
			if field != "_article" {
				second[field] = value
			}
		}
		return sameRecord(first, second)
	}
	return sameRecord(a, b)
}
func mergedQueue(local, remote json.RawMessage) json.RawMessage {
	var a, b []string
	_ = json.Unmarshal(local, &a)
	_ = json.Unmarshal(remote, &b)
	seen := map[string]bool{}
	result := []string{}
	for _, key := range append(a, b...) {
		if !seen[key] {
			result = append(result, key)
			seen[key] = true
		}
	}
	data, _ := json.Marshal(result)
	return data
}
func mergeSync(base, local, remote syncDocument) (syncDocument, int) {
	result := syncDocument{Version: 1, Records: map[string]syncRecord{}}
	conflicts := 0
	keys := map[string]bool{}
	for key := range base.Records {
		keys[key] = true
	}
	for key := range local.Records {
		keys[key] = true
	}
	for key := range remote.Records {
		keys[key] = true
	}
	for key := range keys {
		b, l, r := base.Records[key], local.Records[key], remote.Records[key]
		switch {
		case sameSyncRecord(key, l, b):
			if r != nil {
				result.Records[key] = r
			}
		case sameSyncRecord(key, r, b) || sameSyncRecord(key, l, r):
			if l != nil {
				result.Records[key] = l
			}
		case l == nil:
			result.Records[key] = r
			conflicts++
		case r == nil:
			result.Records[key] = l
			conflicts++
		default:
			merged := syncRecord{}
			fields := map[string]bool{}
			for f := range b {
				fields[f] = true
			}
			for f := range l {
				fields[f] = true
			}
			for f := range r {
				fields[f] = true
			}
			for field := range fields {
				bv, lv, rv := b[field], l[field], r[field]
				switch {
				case bytes.Equal(lv, bv):
					merged[field] = rv
				case bytes.Equal(rv, bv) || bytes.Equal(lv, rv):
					merged[field] = lv
				default:
					merged[field] = lv
					conflicts++
					if strings.HasPrefix(key, "queue:") && field == "items" {
						merged[field] = mergedQueue(lv, rv)
					} else if b == nil && strings.HasPrefix(key, "state:") {
						switch field {
						case "isRead", "saved":
							var a, b bool
							_ = json.Unmarshal(lv, &a)
							_ = json.Unmarshal(rv, &b)
							putField(merged, field, a || b)
						case "progress":
							var a, b float64
							_ = json.Unmarshal(lv, &a)
							_ = json.Unmarshal(rv, &b)
							if b > a {
								putField(merged, field, b)
							}
						case "lastOpened":
							if textField(r, field) > textField(l, field) {
								merged[field] = rv
							}
						case "contentText", "contentMarkup", "transcript":
							if textField(l, field) == "" {
								merged[field] = rv
							}
						}
					}
				}
				if len(merged[field]) == 0 {
					delete(merged, field)
				}
			}
			result.Records[key] = merged
		}
	}
	return result, conflicts
}
