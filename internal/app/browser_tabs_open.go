package app

import "strings"

// browser_tabs_open.go owns browser-style background/foreground link opening
// (middle-click, Cmd/Ctrl+click, context menu "在后台新标签页打开") and Omnibox
// URL routing across Douyin, TikTok, Bilibili, YouTube, Hongguo, Fanqie, and plugins.

func (a *app) browserOpenOmnibox(raw string, background bool) bool {
	q := strings.TrimSpace(raw)
	if q == "" {
		return false
	}
	if background {
		a.openModeBrowserTab(modeDouyin, true)
		return true
	}
	if cur := a.browserActiveTab(); cur != nil && cur.kind == browserTabNew {
		cur.kind = browserTabMode
		cur.mode = modeDouyin
	}
	a.changeMainMode(modeDouyin, false)
	a.query = q
	a.search(q)
	return true
}
