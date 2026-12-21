# Plugin ecosystem and Dongpian guide

[Back to README](../../README.en.md) · [简体中文](../plugins.md)

Starting in `v0.3.1`, MyDouyin ships a pure-Go TypeScript plugin runtime powered by [`moejs`](https://github.com/MoeForge/moejs) alongside an on-demand **Plugin Market** across desktop, headless companion, and Android TV. Third-party site plugins that you do not install never execute locally and generate zero network traffic.

---

## Plugin Market and management

- **In-app management**: Browse, install, hide, or uninstall third-party plugins from the top-bar brand switcher or **Settings > Plugin Market**.
- **Background update indicator**: Checks installed plugins for updates automatically, shows a red dot indicator in the top bar and settings, and supports one-click **Update all** with clean local replacement.
- **A Plugins group of their own**: Every installed plugin shows in the Plugins group at the end of the mode menu, as a grid of tiles, rather than crowding a built-in group such as Short Video or Series & Movies. Its number key (`Cmd+7` / `Ctrl+7` by default) enters it, and pressing it again steps through the plugins. Plugins still join cross-source search, unified global history, and AI subtitles. The manifest's `group` no longer decides where a plugin sits in the menu; it only tells reading and listening plugins apart.

---

## Preload the next page on desktop

Set `"homePreload": true` at the top level of the plugin's `manifest.json`. When the user scrolls down to within one viewport of the end of the home feed, the desktop app calls `homeFeed(cursor)` early. Preloading is off by default. The usual automatic loading near the footer still works. Catalog, search and short drama lists are unchanged.

Return `has_more` and `next_cursor` for pagination. To extend a section, reuse its `id`. The app skips repeated cards on subsequent pages using `work_id`, falling back to `id`. If the cursor stays the same or no new cards arrive, automatic loading pauses. Users can still select **Load more** if another page is available. A failed request keeps the list and scroll position. **Retry** requests the same cursor again.

---

## First release: Dongpian plugin

**Dongpian** (`懂片帝`, plugin ID `dongpian`, CLI aliases `dp` / `mydongpian`) is the first site plugin published in the Plugin Market:

- **Fast startup and automatic line fallback**: Quick first-frame playback with inline episode drawer expansion and automatic line switching on failure.
- **Millisecond full danmaku**: Parses full millisecond-precision danmaku timelines and renders them natively over video.
- **Isolated local data**: Saves plugin history and sessions locally (`dongpian-history.json`, `dongpian-session.json`) while syncing titles into global cross-mode history (`hub.json`).
- **Direct links and AI subtitles**: Accepts `dongpian.ai/watch/...` links directly in search and works with desktop AI subtitles.

---

## Zhihu (`MyZhihu`) plugin

**Zhihu** (`知乎`, plugin ID `zhihu`, CLI aliases `zhihu` / `myzhihu` / `zh` / `zhuanlan`) brings Zhihu Q&A, Hot List, Zhuanlan articles, Pin photo galleries, and ZVideos into a single `moejs` plugin with automatic per-card routing across reader, gallery, and video player:

- **Guest Hot List and full feeds**: Browse the live 50-item Hot List and summaries without signing in; sign in via Zhihu QR code or browser Cookie import (`z_c0` + `d_c0`) to unlock Recommend, Following, Columns, Pins, ZVideos, search suggestions, and favorites.
- **Mixed-content native surfaces**: Questions open in the chapter reader with top answers as chapters and HD inline images; Zhuanlan articles open in the reader; photo Pins open in the gallery viewer; ZVideos and embedded `lens` videos resolve FHD/HD/SD/LD MP4 streams directly.
- **Signing, comments, and interactions**: Pure-TS `x-zse-96` (`101_3_3.0`) request signing, `zsEncrypt` encrypted `comment_v5` posting, 64-bit integer safe JSON parsing for 19-digit snowflake IDs, likes/collects/follows, and author profiles.

---

## CLI plugin management

Manage plugins from the terminal using the desktop CLI:

```sh
# List available Plugin Market entries and install status
mydouyin plugin market

# List currently installed plugins
mydouyin plugin list

# Install from Plugin Market, direct URL / GitHub, or local directory
mydouyin plugin install dongpian
mydouyin plugin install <URL-or-local-dir>

# Uninstall a plugin
mydouyin plugin remove dongpian

# Verify manifest, channels, and lifecycle (add --probe to test home feed)
mydouyin plugin verify dongpian --probe

# Jump straight into Dongpian search from CLI
mydouyin dp 凡人修仙传
```
