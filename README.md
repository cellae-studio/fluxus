# fluxus

Desktop RSS reader built with Wails 3.0.0, SvelteKit 3, Svelte 5, TypeScript, and Tailwind CSS 4.
Read RSS and Atom subscriptions locally, with separate article, image, video, and podcast views.

## Reading workspace

The interface uses DaisyUI 5 with Fluxus light/dark tokens, a persistent source sidebar,
a compact navigation rail, and independent list/reader scrolling. On small windows the
navigation opens as a keyboard-accessible overlay. The command palette searches actions,
followed sources, and recent stories.

- **Discover:** browse sources by category, discover feeds from a website or YouTube channel, and preview five recent entries before following.
- **Library:** resize the source sidebar and article list, or turn off the reader pane for a magazine/compact view. Pane sizes and view preferences are remembered locally.
- **Rich reader:** images, links, tables, lists, and code blocks are preserved. Fetch full content once to cache it locally; use Find in article to navigate literal matches. Remote scripts, frames, and attributes are excluded from rendering.
- **Collections:** create a collection with the sidebar **+**, then select it under **Keep & annotate** in an article. An article can belong to several collections. Collection filters can be saved with other view settings.
- **Notes and highlights:** select article text and choose **Save selected quote**, or write a personal note. Quotes highlight matching text in the current summary/full content; stored quotes remain available when source content changes. Notes can be edited or deleted.
- **Authors:** use **More tools → Follow authors** to create an author flow across subscribed sources. Names are matched without case or surrounding whitespace.
- **Podcast transcripts:** import SRT, WebVTT or plain text beside an audio episode, or fetch a publisher-provided transcript. Search spoken words in the library and click timed passages to seek. Transcripts are included in backup and sync; speech recognition is not performed.
- **PDF library:** import and read local PDFs, search extracted text, and save quotes and notes. Mozilla PDF.js is bundled locally with evaluation disabled. Files stay on the device; text and annotations are backed up and synchronized. Reimport the same PDF elsewhere to reconnect it. Limits are 25 MB, 500 pages and 1 MB of extracted text; scanned documents need OCR first.
- **Page watches:** follow a CSS-selected HTML section on a page without RSS. The first check establishes a baseline; text changes become separate library entries. Checks run while Fluxus is open, with manual or 15-minute to daily intervals. Configurations sync; baselines and check errors remain local. JavaScript-rendered and authenticated pages are not supported.
- **Quiet hours:** pause desktop article alerts and reminders on a daily schedule in local time. Pending alerts are delivered in groups afterward while the app is open. The schedule is device-specific.
- **App updates:** open **More tools → App updates** or **Help → Check for updates**. Fluxus checks stable GitHub releases daily (optional), displays release notes, and downloads only when requested. Matching platform packages must have a valid `SHA256SUMS` entry. Choose **Restart & update** after download to apply it through the native Wails updater; your library remains in application data. Development builds can check releases but cannot replace themselves. macOS installation requires a packaged `.app`; Linux AppImage installations use the manual release link. The installation folder must be writable.
- **Storage cleanup:** preview and remove old downloaded media, or enable hourly cleanup for files unused for 7, 30, 90 or 180 days. Saved and manually protected articles retain all referenced files, including shared assets. Cleanup preserves PDFs, text, notes and highlights. Automatic cleanup is off by default; its policy and protection are device-specific.
- **Backup:** full JSON backups include media metadata, cached rich content, collections, notes, reading state, saved views, and notification rules. Older backups without these newer fields are accepted.

Content discovery and media availability depend on the publisher's RSS/Atom feed. Audio/video playback uses formats supported by the OS WebView. YouTube embeds load only after an explicit click. Subscriptions and annotations stay on this device unless you configure and run WebDAV synchronization. AI services are not configured.

## Development

Requires Go 1.26+, Node.js 22.17+ (Node.js 26 recommended), npm, and the Wails 3 CLI.

```sh
cd fluxus
wails3 dev
```

The first run downloads dependencies and generates TypeScript bindings under
`frontend/bindings/`. Internet access is required.

## SvelteKit and Tailwind

SvelteKit runs client-side inside the Wails WebView (`ssr = false`).
The static adapter writes `frontend/dist/index.html` and the app bundle, which
Wails embeds into the Go binary. Backend work goes through Go services.
SvelteKit server endpoints and server form actions are not used in this desktop setup.

Tailwind classes work directly in `.svelte` files:

```svelte
<h1 class="text-3xl font-bold">fluxus</h1>
```

Global CSS and Tailwind plugins live in `frontend/src/app.css`.

## SQLite

Uses `github.com/mattn/go-sqlite3` via `database/sql`.
`DatabaseService` verifies the connection on Wails startup and closes it on shutdown.
The database is stored at `os.UserConfigDir()/fluxus/fluxus.db`:

- macOS: `~/Library/Application Support/fluxus/fluxus.db`
- Windows: `%AppData%/fluxus/fluxus.db`
- Linux: `$XDG_CONFIG_HOME/fluxus/fluxus.db` (defaults to `~/.config/fluxus/fluxus.db`)

WAL mode, foreign key checks, and a 5-second busy timeout are enabled.
The connection pool uses a single connection. App tables and queries can be added
in `internal/services/`; migrations create and update reader tables at startup.

To read connection info from Svelte inside Wails:

```ts
import { DatabaseService } from '#lib/services/backend.js';

const { path, version } = await DatabaseService.Info();
```

This call only works inside the Wails WebView. A plain browser preview cannot reach the Go service.

The driver requires **CGO_ENABLED=1** and a C compiler. On macOS, Xcode Command Line
Tools provide it. Windows builds enable CGO by default; cross-compiling to Windows
from macOS or Linux requires the Wails Docker setup.
Docker server builds must use CGO-compatible images:

```sh
wails3 task build:docker CGO_ENABLED=1 GO_IMAGE=golang:bookworm RUNTIME_IMAGE=gcr.io/distroless/base-debian12
```

Database tests run in temporary directories and do not touch the real application file:

```sh
CGO_ENABLED=1 go test -tags sqlite_fts5 ./...
```

[Driver documentation](https://github.com/mattn/go-sqlite3)

## Build

```sh
wails3 build
```

Output: `bin/fluxus` (`bin/fluxus.exe` on Windows). For the macOS `.app` bundle:

```sh
wails3 package
```

Output: `bin/fluxus.app`.

Run frontend type checking after bindings are generated:

```sh
cd frontend
npm run check
```

## File structure

```text
fluxus/
├── main.go                     # Entry point and embedded frontend assets
├── internal/
│   ├── desktop/app.go          # Wails setup, window, and application events
│   └── services/
│       ├── database.go         # SQLite connection and lifecycle
│       ├── database_test.go    # SQLite persistence and error cases
│       └── greet.go            # Sample Go service
├── frontend/
│   ├── bindings/               # TypeScript bindings generated by Wails
│   ├── src/
│   │   ├── app.html            # HTML shell
│   │   ├── app.css             # Global CSS and Tailwind
│   │   ├── lib/
│   │   │   ├── assets/         # Images imported by components
│   │   │   ├── components/     # Svelte UI components
│   │   │   └── services/       # Access to Go services
│   │   └── routes/             # SvelteKit pages and shared layout
│   ├── static/                 # Files served directly by URL
│   └── vite.config.ts          # SvelteKit, Tailwind, and Wails plugins
├── build/                      # Platform configs, icons, and packaging
├── Taskfile.yml                # Development, build, and packaging tasks
├── go.mod
└── go.sum
```

Do not edit `frontend/bindings/` by hand. It is regenerated by `wails3 build` or
`wails3 dev` after moving Go services or changing their methods. UI components
access them through `#lib/services/backend.js`.

`frontend/dist/`, `frontend/.svelte-kit/`, `frontend/node_modules/`, and `bin/`
are generated outputs and are not tracked in Git. Platform files under `build/`
are kept in source control.

[Wails quick-start guide](https://wails.io/quick-start/first-app/)

## GitHub Actions and releases

[Build and Release](https://github.com/cellae-studio/fluxus/actions/workflows/build.yml)
builds four targets on pushes to `main`, pull requests, and manual runs:

- macOS Apple Silicon (`darwin-arm64`) and Intel (`darwin-amd64`): ZIP containing `.app`.
- Windows x64 (`windows-amd64`): portable `.exe` ZIP.
- Linux x64 (`linux-amd64`): `.tar.gz` containing the executable.

Each target runs a production Wails build with CGO, Go tests, `go vet`, and frontend
type checking. Artifacts are retained in Actions for 14 days.
The Linux build requires GTK4 and WebKitGTK 6.0 (Ubuntu 24.04+).
macOS bundles are ad hoc signed and do not include Apple Developer signing or notarization.

The version source of truth is `build/config.yml`. To cut a new release:

```sh
node scripts/version.mjs set 0.2.0
node scripts/version.mjs check v0.2.0
node --test scripts/version.test.mjs
git add build frontend/package.json frontend/package-lock.json
git commit -m "chore: release v0.2.0"
git tag -a v0.2.0 -m "Fluxus v0.2.0"
git push origin main v0.2.0
```

The version tool updates the frontend package, lockfile, and platform version
metadata together. Stable `X.Y.Z` versions are supported, with `vX.Y.Z` tags.
If the tag does not match the metadata, the workflow stops before building.

After a tag push builds all targets, it uploads the four archives and `SHA256SUMS`
to a draft release and then publishes it. No signing secrets are required; the
release job only uses GitHub's `GITHUB_TOKEN`. Re-running a published release
does not modify it.

## Logo and app icons

The logo sources are `build/fluxus.png` and `build/fluxus.svg`.
The PNG provides desktop app icons; the SVG provides the UI logo and favicon.
Frontend dev and build commands sync these copies automatically:

```sh
node scripts/sync-branding.mjs
wails3 task common:generate:icons
```

`build/appicon.png`, `build/ios/icon.png`, and `frontend/src/lib/assets/fluxus.svg`
are synced copies. Make logo edits in `build/fluxus.*`. macOS `.icns` and
Windows `.ico` files are generated by Wails.

### Desktop menus

The application menu appears in the macOS menu bar and in the window menu bar on
Windows and Linux. Standard edit, window, zoom, and fullscreen actions use native
Wails menu roles.

| Action | macOS | Windows / Linux |
| --- | --- | --- |
| Add feed | ⌘N | Ctrl+N |
| Refresh selected feed (or all in All articles) | ⌘R | Ctrl+R |
| Refresh all feeds | ⌘⇧R | Ctrl+Shift+R |
| All articles | ⌘1 | Ctrl+1 |
| Back to article list | Alt+← | Alt+← |

Article and feed rows also have right-click context menus.

### Suggested feeds and GitHub

Under **Add feed → Suggested feeds**, you can add Hacker News, Go Blog, GitHub Blog,
and Wails/Svelte/Vite releases. Feeds are fetched when selected; no subscriptions are
created automatically on startup.

The **URL / GitHub** field accepts public repository addresses such as `wailsapp/wails`
or `https://github.com/wailsapp/wails` alongside RSS/Atom URLs. The Go service
resolves them to `https://github.com/wailsapp/wails/releases.atom`. Direct commits
or tags Atom URLs also work. GitHub account linking and private repository access
are not included in this version. Updates are fetched on refresh.

### Feed categories

You can type a category name or pick an existing one when adding a feed.
**Edit feed** updates a saved feed's title and category; clearing the category moves
the feed to **Uncategorized**. The category filter applies to both the Reading desk
and the Library. Existing databases gain the category column on startup, and
refreshing a feed keeps its assigned category.

### Reading and library

- Opening an article marks it as read. Buttons inside the article let you mark it
  unread or save it to **Read later**. The **Show** filter opens those lists.
- Auto-refresh intervals can be set to manual, 5, 15, 30, or 60 minutes. Auto-refresh
  runs while the app is open. Each feed's last check time and error status appear in
  the Library.
- Library search matches titles, summaries, and fetched full text, loading results in
  batches of 100. Desktop build tasks and CI compile with `-tags sqlite_fts5`.
  When running Go commands directly, use `go test -tags sqlite_fts5 ./...` and
  `go build -tags sqlite_fts5`. Databases created with FTS5 cannot be opened by
  builds without that tag.
- **Fetch full text** extracts article paragraphs as plain text and stores them
  locally. Remote HTML and JavaScript never run. For pages that require JavaScript,
  have paywalls/restrictions, or lack article markup, use the original link. Font size
  and reading width settings are saved on the device.

### Subscription management

**Edit feed** changes a feed's display title and category. Leaving the title blank
falls back to the feed's own title. **Manage feeds** moves selected feeds to a
category or deletes them along with their articles; deletion requires confirmation.

OPML import and export carry feed URLs, titles, and categories, without articles,
read state, or saved items. Export opens a native file save dialog. Import skips
existing feeds and lists errors per feed. Stopping an import takes effect after the
active request finishes. Limits are 1 MB per file and 500 feeds per import.

When adding a GitHub repository, you can track **Releases**, **Commits**, or **Tags**.
Commit tracking requires a branch name such as `main` or `master`. Private
repositories and bulk-importing starred GitHub repositories are not supported in this
version.

### Shortcuts and saved views

`⌘/Ctrl+K` opens the command palette. `J/K` move between articles, `S` toggles Read
later, `M` toggles read state, and `/` focuses library search. Letter shortcuts are
disabled while typing in inputs or when a dialog is open.
**Filters & tools → Saved views** saves the current feed, category, search query,
view mode, and duplicate merging setting under a name. Saving with an existing name
updates that view.

**Merge duplicates** shows each article link once. Known tracking parameters
(`utm_*`, `fbclid`, `gclid`) are stripped while content ID parameters are preserved.
Merging applies at view time and does not delete stored article rows. Read and saved
states update together across matching links.

**Show → History** lists opened articles by most recently opened. For long articles,
reading position is saved and restored when reopened.

### Feed discovery and health

If you enter a website URL when adding a feed, the page is scanned for RSS/Atom
links. When multiple feeds are found, you can pick one. YouTube channel URLs
(`/channel/UC…` or `@handle`) and Medium profile/publication URLs are supported.
If a site blocks access, try entering its direct feed URL. Reddit discontinued RSS
feeds on November 13, 2026, so Reddit URLs return an explanatory error.

**Filters & tools → Feed health** shows the last successful check, last new article,
error count, and earliest retry time. Failing feeds back off from 1 minute up to
64 minutes. Retries run on the next scheduled auto-refresh round; **Check now**
bypasses the backoff. Auto-refresh can be paused per feed.

### Notifications and full backup

**Notifications** lets you create rules by feed and/or matching phrase. Rules only
trigger for newly stored articles; refreshing the same feed does not re-queue older
items. Matching items in each refresh round are grouped into one desktop notification.
Permission is requested via the **Allow notifications** button. macOS notifications
require a packaged app with a valid bundle identifier; if the notification service
is unavailable, the reader continues working. Windows and Linux require the OS
notification service. Refreshing and notifications do not run while the app is closed.

**Backup** exports feeds, all articles, fetched full text, read/saved status, reading
positions, saved views, and notification rules as JSON. Device preferences such as
theme, window layout, and refresh interval are excluded. The file limit is 100 MB.
Restoring validates the file first and previews record counts, requiring explicit
confirmation before replacing the current library. Changes apply in a single SQLite
transaction so validation or write errors keep existing data intact.

### Rules, queue, offline media, and RSSHub

**Automation** applies read/save/hide/collection rules to newly received stories. Preview a rule before saving; applying it to existing stories is an explicit action. Hidden stories can be restored from Automation.

**Reading queue** persists article order across restarts. Drag stories or use the arrow buttons to reorder. **Continue reading** opens the next unfinished story.

**Offline downloads** caches the current article’s images and optionally its audio/video enclosure. Storage is limited to 256 MB by default and configurable from 64 MB to 4 GB. Downloads are local to this device and excluded from backup/sync. YouTube embeds still need the network.

**RSSHub** in Discover accepts a route and a hosted or self-hosted instance. Preview the generated feed before following it. Route availability and upstream access depend on that instance.

### Device synchronization

Open **Device synchronization** in the toolbar and enter a full HTTPS WebDAV file URL, such as `https://your-server.example/dav/fluxus-sync.json`. Its parent directory must already exist. Use the same URL on each device, with the credentials required by your server. Passwords remain in memory for the app session.

Synchronization is manual. It sends sources, article content, read/saved state, reading positions, collections, notes, queue order, and rules. Downloads and device preferences stay local. The server must return strong ETags and honor conditional PUT requests; conflicting writes fail without replacing the local library.

Changes since each device’s last successful sync are merged, including deletions. Concurrent field changes prefer the synchronizing device; editing a record while another device deletes it retains the edit. For a first sync, read/saved flags are combined. **First sync** discards the previous merge baseline and should be used when intentionally starting a new sync history.

### Markdown export

**Export Markdown** saves the current article with optional notes/highlights, or the entire notebook. Preview the generated snapshot, copy it, or choose a destination with the native Save dialog. Export includes currently cached content (or the feed summary); fetch full content in the reader first when needed. Images remain original web links. Files are limited to 10 MB.

### Podcast player

Use **Play episode** in the Podcasts view or **Play in podcast player** in an article. The bottom player continues across page changes and remembers elapsed seconds and playback speed (0.5–3×). Completed episodes restart from the beginning when reopened. The player does not start automatically when the app opens.

Add audio episodes to the **Reading queue** to build the playlist; reorder them there. The player advances to the next queued audio episode. Playback uses downloaded enclosures when available, and its progress is included in JSON backups and WebDAV synchronization. Audio codecs depend on the operating system’s WebView.

### Search, coverage, and followed topics

Library search uses FTS5 for titles, summaries, cached full text, saved quotes, and personal notes; note edits/deletions update the index. Canonical copies share note matches. Search applies before pagination and deduplication.

**Compare coverage** in an article compares titles and publication times across different sources, then shows the original summaries side by side. This is a title-similarity heuristic, not a verified account of the same event. It searches the latest 3,000 stored entries, limits dated comparisons to 72 hours, and requires matching version/model numbers. Missing dates require identical titles unless the canonical URL matches.

**Follow topics** creates source-independent flows using up to 8 comma-separated keywords. Any keyword may match. Topics use portable saved views, so they are included in backup and WebDAV sync. They can also be opened or deleted under Saved views. The query syntax is `topic:Svelte,Go,SQLite`; normal library searches remain literal.

### Translation

**Translate article** shows an editable snapshot of the original text next to its translation. Configure a LibreTranslate-compatible `/translate` endpoint and any required API key. Text is sent only after **Send text & translate**. Keys stay in app memory; the endpoint and target language are remembered locally. HTTPS is required except for a self-hosted loopback HTTP endpoint. Input is limited to 100,000 UTF-8 bytes and translated in chunks; provider language support, access, and quotas vary. Translation is not configured automatically. [LibreTranslate API](https://docs.libretranslate.com/api/operations/translate/).

### Browser companion

The Chromium companion is in [`extensions/browser`](extensions/browser/README.md). Load it unpacked, enable **Browser connection** in Fluxus, and copy its pairing key into the extension. It can save the current page link or discover feeds before following one. The app must be open; the loopback connection is disabled after every restart. Pairing keys are excluded from backup/sync. No store publication is included. Extension host permission is limited to loopback; it uses no content scripts. [Chrome extension networking](https://developer.chrome.com/docs/extensions/develop/concepts/network-requests).

### Article versions

**Track changes** saves extracted source text on demand and compares it with earlier snapshots. Fetching full text also records a version. The last 5 distinct versions per article are retained within a shared 50 MB device-local history limit. Added and removed words are marked; large differences use a bounded block comparison. Checks are manual and depend on successful full-text extraction. Local history is excluded from backup/sync; the current article content is included.

### Daily selection

**Daily selection** chooses a limited number of unread stories from selected followed topics, favoring source diversity. It checks the latest 100 matches per topic, excludes dated stories older than 7 days, and permits undated stories. Today's selection stays fixed after reading; **Regenerate** replaces it with currently unread matches. Selection history does not accumulate and stays on this device. The command palette exposes all of these tools.

### Topic timelines and read aloud

**More tools → Topic timeline** arranges the latest 1,000 matching stories from a followed topic by publication day. Undated entries remain separate; choose oldest or newest day first.

**Listen to article** uses installed voices exposed as local by the operating system WebView. Fetch full text first to read the full article instead of its summary. Voice and speed are selectable, speech continues across navigation, and podcast/speech playback pause each other. Text is chunked for long articles; when word-boundary events are unavailable, resume accuracy is limited to chunk boundaries. Positions are remembered locally for up to 2,000 articles, excluded from backup/sync, and reset when the source text changes. No remote speech voices are selected. Voice availability depends on the WebView and installed OS voices. [Local speech voices](https://developer.mozilla.org/en-US/docs/Web/API/SpeechSynthesisVoice/localService).

### Newsletter inbox

Import `.eml` messages or connect manually to an implicit-TLS IMAP server using a username and app password. The importer reads the latest 20 messages from the last 30 days in an ASCII-named folder, using `EXAMINE` and `BODY.PEEK[]` without changing read flags. OAuth-only providers can use file import. Credentials are kept only in memory; server, username, and folder preferences stay on the device. [IMAP protocol](https://www.rfc-editor.org/rfc/rfc9051.html).

Imports accept up to 5 MB per message, 20 MB per batch, 1 MB of decoded text per article, 100 MIME parts, and depth 8. UTF-8 and Latin-1 bodies are supported; unsupported charsets are reported. Plain text is preferred over HTML. HTML is converted to text, and attachments/remote images are excluded. Message IDs deduplicate repeated imports. Imported email content becomes normal library data and is included in backup and WebDAV sync. Newsletter sources are local, paused entries and are not fetched as RSS feeds.

### Research files and source insights

A **Research file** uses an existing collection (or creates one). Collect articles, save their notes/quotes in the reader, then write a common overview and connect two notes with a relation such as “contrasts with.” Connections follow persistent note identities and appear wherever both notes are collected. The board shows the latest 1,000 notes. Overviews are limited to 100 KB; connections are limited to 20,000 globally. Research data is included in backup and sync, and can be exported as Markdown. Unsaved overview drafts survive connection edits.

**Source insights** compares stored/opened/read/saved counts, average scrolling progress for opened articles, and canonical links shared with other sources. Hidden items are included in stored totals; automation may affect read flags. These metrics describe personal usage and overlap, not a publisher’s accuracy or trustworthiness.

### Reading reminders

Schedule an article from **More tools → Reading reminders**. Scheduling also saves it to Read later. Up to 500 reminders can be active, with dates up to five years ahead. Snooze for tomorrow/next week, dismiss, or open and complete a reminder. Reminders share canonical article identities, survive representative-copy changes, and are included in backup and sync.

While Fluxus is open, due reminders appear in an in-app banner. The desktop notification service checks every 30 seconds when available and authorized; it does not request permission automatically. Missed reminders remain available on the next launch. Delivery markers remain local to each device and are excluded from backup/sync. Fluxus does not run a reminder daemon while closed.
