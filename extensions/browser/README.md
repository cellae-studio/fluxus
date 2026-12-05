# Save to Fluxus

Chromium extension (Chrome, Edge, Brave, and other browsers supporting Manifest V3).

1. In Fluxus, open **More tools → Browser connection**, enable it, and copy the pairing key.
2. Open your browser's extension manager, enable Developer mode, and choose **Load unpacked**. Select this `extensions/browser` folder.
3. Click the Fluxus extension, paste the key, and click **Save key**.
4. **Save page link** adds the current page to Saved pages / Read later. Open it in Fluxus to fetch full text. **Find RSS feeds** previews available sources before following one.

Fluxus must remain open with Browser connection enabled; it is disabled on each app start. The key is kept locally by the desktop app and extension, and excluded from Fluxus backup/sync. The extension has no content scripts, remote telemetry, or broad web access. It uses only activeTab, local storage, and loopback host permission. The loopback port is 9246. This folder is ready to load locally; store publication is not included.
