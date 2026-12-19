package app

import (
	"cmp"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
	"douyin/internal/dy"
	"douyin/internal/fq"
	"douyin/internal/hg"
	"douyin/internal/yt"
)

// browser_tabs_open.go owns browser-style background/foreground link opening
// (middle-click, Cmd/Ctrl+click, context menu "在后台新标签页打开") and Omnibox
// URL routing across Douyin, TikTok, Bilibili, YouTube, Hongguo, Fanqie, and plugins.

var (
	browserURLRe          = regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\x00-\x1f]+`)
	browserBiliAVRe       = regexp.MustCompile(`(?i)(?:^|[\s/])av(\d+)(?:$|[/?#\s])`)
	browserDouyinLiveRe   = regexp.MustCompile(`(?i)live\.douyin\.com/([A-Za-z0-9_.\-]+)`)
	browserTikTokVideoRe  = regexp.MustCompile(`(?i)/video/(\d{6,})`)
	browserTikTokUserRe   = regexp.MustCompile(`(?i)/@([A-Za-z0-9_.\-]+)`)
	browserFanqieBookRe   = regexp.MustCompile(`(?i)(?:/page/|[?&]book_id=)(\d{4,})`)
	browserHongguoIDRe    = regexp.MustCompile(`(?i)(?:[?&](?:series_id|book_id)=|/detail/)(\d{4,})`)
	browserBareURLHostRe  = regexp.MustCompile(`(?i)^(?:www\.|m\.|v\.|vm\.|vt\.|live\.|space\.)?(?:bilibili\.com|b23\.tv|youtube\.com|youtu\.be|douyin\.com|iesdouyin\.com|tiktok\.com|fanqienovel\.com|hongguoduanju\.com|xiaohongshu\.com|xhslink\.com)/`)
)

// browserCardInput attaches the middle-click new-tab gesture to el when Browser
// Tab Mode is active. In classic mode it does nothing. Cmd/Ctrl+Click is handled
// via browserHandleCardClick on el.Clicked() so the button's ClickModifiers are
// preserved and the normal same-tab click does not also fire.
func (a *app) browserCardInput(el ui.Element, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		return
	}
	el.HandleInput(func(ev ui.InputEvent) bool {
		if !a.browser.on {
			return false
		}
		if ev.Kind == ui.InputPointerDown && ev.Button == 2 {
			a.autoScroll.stop()
			openInTab(true)
			return true
		}
		return false
	})
}

// browserHandleCardClick intercepts Cmd/Ctrl+Click (background) and
// Cmd/Ctrl+Shift+Click (foreground) on a clicked card button when Browser Mode
// is active, returning true when it opened a new tab.
func (a *app) browserHandleCardClick(el ui.Element, openInTab func(background bool)) bool {
	if !a.browser.on || openInTab == nil {
		return false
	}
	mods := el.ClickModifiers()
	if mods&ui.Cmd == 0 {
		return false
	}
	openInTab(mods&ui.Shift == 0)
	return true
}

func (a *app) browserAddTabMenuItems(m *ui.Menu, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		return
	}
	if m.Item(tl("在后台新标签页打开")).Chosen() {
		openInTab(true)
	}
	if m.Item(tl("在新标签页打开")).Chosen() {
		openInTab(false)
	}
}

// browserCardGesture adds middle-click, Cmd/Ctrl+click, and a right-click tab
// menu to cards/links that do not already have a ContextMenu.
func (a *app) browserCardGesture(el ui.Element, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		return
	}
	a.browserCardInput(el, openInTab)
	el.ContextMenu(func(m *ui.Menu) {
		a.browserAddTabMenuItems(m, openInTab)
	})
}

// browserCardWithCoverMenu preserves classic coverMenu when Browser Mode is off
// and merges the new-tab items alongside 下载封面 when Browser Mode is on.
func (a *app) browserCardWithCoverMenu(el ui.Element, im *images, cover, prefix, title, id string, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		a.coverMenu(el, im, cover, prefix, title, id)
		return
	}
	a.browserCardInput(el, openInTab)
	hasCover := im != nil && strings.TrimSpace(cover) != ""
	el.ContextMenu(func(m *ui.Menu) {
		a.browserAddTabMenuItems(m, openInTab)
		if hasCover {
			m.Separator()
			if m.Item(tl("下载封面")).Chosen() {
				a.downloadCover(cover, prefix, title, id, im.fetch)
			}
		}
	})
}

// browserYTCardMenu preserves classic ytCardMenu when Browser Mode is off and
// appends YouTube's existing cover/hide/history items to the tab context menu
// when Browser Mode is on.
func (a *app) browserYTCardMenu(el ui.Element, y *ytApp, v yt.Video, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		a.ytCardMenu(el, y, v)
		return
	}
	a.browserCardInput(el, openInTab)
	_, canHide := y.svc.(ytHiding)
	history := y.showingHistory()
	hasCover := y.img != nil && strings.TrimSpace(v.Cover) != ""
	hasYTActions := hasCover || (canHide && v.ID != "")
	el.ContextMenu(func(m *ui.Menu) {
		a.browserAddTabMenuItems(m, openInTab)
		if !hasYTActions {
			return
		}
		m.Separator()
		if hasCover && m.Item(tl("下载封面")).Chosen() {
			a.downloadCover(v.Cover, "YouTube", v.Title, v.ID, y.img.fetch)
		}
		if !canHide || v.ID == "" {
			return
		}
		if history {
			if m.Item(tl("从观看记录中移除")).Chosen() {
				a.ytRemoveFromHistory(v)
			}
			return
		}
		if m.Item(tl("不感兴趣")).Chosen() {
			a.ytNotInterested(v)
		}
		if v.ChannelID != "" && m.Item(tl("不看此频道")).Chosen() {
			a.ytBlockChannel(v)
		}
	})
}

// browserDyCardMenu preserves classic dyCoverMenu when Browser Mode is off and
// attaches new-tab gestures plus a combined context menu when Browser Mode is on.
func (a *app) browserDyCardMenu(el ui.Element, p *page, s *slot, cover string, openInTab func(background bool)) {
	if !a.browser.on || openInTab == nil {
		a.dyCoverMenu(el, p, s, cover)
		return
	}
	a.browserCardInput(el, openInTab)
	v := s.v
	previewable := a.dyPreviewable(v)
	cov := cmp.Or(cover, v.Poster, v.WideCover)
	hasCover := strings.TrimSpace(cov) != ""
	el.ContextMenu(func(m *ui.Menu) {
		a.browserAddTabMenuItems(m, openInTab)
		if previewable || hasCover {
			m.Separator()
		}
		if previewable && m.Item(tl("快速预览")).Chosen() {
			a.openDyPreview(p, s)
		}
		if hasCover && m.Item(tl("下载封面")).Chosen() {
			a.downloadDyCover(v, cov)
		}
	})
}

func browserSingleLineTitle(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}

func (a *app) biliUPLineWithTab(c *ui.Context, owner bili.Author, after string) {
	if !a.browser.on || owner.MID <= 0 || owner.Name == "" {
		biliUPLine(c, owner.Name, after, a.biliSpaceOpener(owner))
		return
	}
	ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
		up := ui.ButtonBase(c.Key("up")).Row().Gap(5).AlignItems(ui.Center).Shrink(1).MinWidth(0).Radius(3).
			Cursor(ui.CursorPointer).Label(tl("查看 " + owner.Name + " 的主页"))
		openSpace := func(bg bool) {
			a.browserOpenBiliSpaceTabWithAvatar(owner.MID, owner.Name, owner.Avatar, bg)
		}
		a.browserCardGesture(up, openSpace)
		up.Children(func() {
			biliUPBadge(c)
			ui.Text(c, tl(owner.Name)).FontSize(12).TextColor(onOff(up.Hovered(), pal.accent, pal.muted)).SingleLine().Shrink(1).MinWidth(0)
		})
		if up.Clicked() && !a.browserHandleCardClick(up, openSpace) {
			a.biliOpenSpace(owner.MID, owner.Name, owner.Avatar)
		}
		if after != "" {
			ui.Text(c, tl("· "+after)).FontSize(12).TextColor(pal.faint).SingleLine().Shrink(1).MinWidth(0)
		}
	})
}

// --- Target tab openers ---

func (a *app) browserOpenBiliVideoTab(v bili.Video, background bool) *browserTab {
	if strings.TrimSpace(v.BVID) == "" && v.EPID <= 0 {
		return nil
	}
	t := a.openModeBrowserTab(modeBili, background)
	t.customTitle = browserSingleLineTitle(biliFirstNonEmpty(v.Title, v.BVID))
	a.browserRunInTab(t, func() {
		if v.EPID > 0 {
			a.biliOpenPGCInMain(0, v.EPID, v.Title, v.Cover, 0)
			return
		}
		a.biliOpenVideoInMain(v, 0, nil, false)
	})
	return t
}

func (a *app) browserOpenBiliLiveTab(room bili.LiveRoom, background bool) *browserTab {
	if room.RoomID <= 0 {
		return nil
	}
	t := a.openModeBrowserTab(modeBili, background)
	t.customTitle = browserSingleLineTitle(biliFirstNonEmpty(room.Title, room.UName, fmt.Sprintf("直播间 %d", room.RoomID)))
	a.browserRunInTab(t, func() {
		a.biliOpenLive(room)
	})
	return t
}

func (a *app) browserOpenBiliSpaceTab(mid int64, name string, background bool) *browserTab {
	return a.browserOpenBiliSpaceTabWithAvatar(mid, name, "", background)
}

func (a *app) browserOpenBiliSpaceTabWithAvatar(mid int64, name, avatar string, background bool) *browserTab {
	if mid <= 0 {
		return nil
	}
	t := a.openModeBrowserTab(modeBili, background)
	t.customTitle = browserSingleLineTitle(biliFirstNonEmpty(name, fmt.Sprintf("UP 主 %d", mid)))
	a.browserRunInTab(t, func() {
		a.biliOpenSpace(mid, name, avatar)
	})
	return t
}

func (a *app) browserOpenYTVideoTab(v yt.Video, background bool) *browserTab {
	if strings.TrimSpace(v.ID) == "" {
		return nil
	}
	t := a.openModeBrowserTab(modeYouTube, background)
	t.customTitle = browserSingleLineTitle(ytFirstNonEmpty(v.Title, v.ID))
	a.browserRunInTab(t, func() {
		a.ytOpenVideo(v)
	})
	return t
}

func (a *app) browserOpenYTChannelTab(channelID, name, avatar string, background bool) *browserTab {
	if strings.TrimSpace(channelID) == "" {
		return nil
	}
	t := a.openModeBrowserTab(modeYouTube, background)
	t.customTitle = browserSingleLineTitle(ytFirstNonEmpty(name, channelID))
	a.browserRunInTab(t, func() {
		a.ytOpenChannel(channelID, name, avatar)
	})
	return t
}

func (a *app) browserOpenDouyinVideoTab(mode appMode, v dy.Video, background bool) *browserTab {
	if mode != modeTikTok {
		mode = modeDouyin
	}
	title := browserSingleLineTitle(cmp.Or(v.Desc, v.Author, "视频"))
	prevTab := a.browserActiveTab()
	var prevPages []*page
	if background && prevTab != nil && prevTab.kind == browserTabMode && prevTab.mode == mode {
		prevPages = a.pages
	}
	t := a.openModeBrowserTab(mode, background)
	t.customTitle = title
	a.browserRunInTab(t, func() {
		s := &slot{v: v}
		p := &page{title: title, done: true, list: []*slot{s}}
		if !background && len(a.pages) > 0 {
			a.open(p)
			return
		}
		a.pages = []*page{p}
		a.paused = background
		a.sheet = nil
		if !background {
			a.fill()
		}
	})
	if background && prevPages != nil && len(a.pages) == 1 && (len(prevPages) == 0 || a.pages[0] != prevPages[0]) {
		a.pages = prevPages
	}
	return t
}

func (a *app) browserOpenDouyinAuthorTab(mode appMode, name, id, handle string, background bool) *browserTab {
	if strings.TrimSpace(id) == "" {
		return nil
	}
	if mode != modeTikTok {
		mode = modeDouyin
	}
	title := browserSingleLineTitle(cmp.Or(name, handle, id))
	if title != "" && !strings.HasPrefix(title, "@") {
		title = "@" + title
	}
	prevTab := a.browserActiveTab()
	var prevPages []*page
	if background && prevTab != nil && prevTab.kind == browserTabMode && prevTab.mode == mode {
		prevPages = a.pages
	}
	t := a.openModeBrowserTab(mode, background)
	t.customTitle = title
	a.browserRunInTab(t, func() {
		if len(a.pages) == 0 {
			a.pages = []*page{{title: title, authorID: id, grid: true, covers: portraitCovers}}
			if a.openAuthorFn != nil {
				a.openAuthorFn(&page{}, name, id)
				return
			}
		}
		if !background {
			a.openAuthorHandle(a.cur(), name, id, handle)
			return
		}
		q := &page{title: title, authorID: id, grid: true, covers: portraitCovers}
		if mode == modeTikTok && a.tt != nil {
			q.next = a.tt.Posts(id)
			go func() {
				if u, err := a.tt.ProfileWithHandle(id, handle); err == nil {
					a.post(func() { q.user = &u })
				}
			}()
		} else if mode == modeDouyin && a.c != nil {
			q.next = a.c.Posts(id)
			go func() {
				if u, err := a.c.Profile(id); err == nil {
					a.post(func() { q.user = &u })
				}
			}()
		}
		a.pages = []*page{q}
	})
	if background && prevPages != nil && len(a.pages) == 1 && (len(prevPages) == 0 || a.pages[0] != prevPages[0]) {
		a.pages = prevPages
	}
	return t
}

func (a *app) browserOpenHGSeriesTab(s hg.Series, background bool) *browserTab {
	if strings.TrimSpace(s.ID) == "" {
		return nil
	}
	t := a.openModeBrowserTab(modeHongguo, background)
	t.customTitle = browserSingleLineTitle(hgFirstNonEmpty(s.Title, s.ID))
	a.browserRunInTab(t, func() {
		a.hgOpenDetail(s)
	})
	return t
}

func (a *app) browserOpenFQBookTab(b fq.BookSummary, background bool) *browserTab {
	if strings.TrimSpace(b.BookID) == "" {
		return nil
	}
	t := a.openModeBrowserTab(modeFanqie, background)
	t.customTitle = browserSingleLineTitle(fqFirstNonEmpty(b.Title, b.BookID))
	a.browserRunInTab(t, func() {
		a.fqOpenBook(b)
	})
	return t
}

func (a *app) browserOpenSearchTab(mode appMode, query string, background bool) *browserTab {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	t := a.openModeBrowserTab(mode, background)
	t.customTitle = browserSingleLineTitle(q)
	a.browserRunSearchInTab(t, mode, q, background)
	return t
}

// --- Smart Omnibox URL & Prefix Router ---

func (a *app) browserTargetTab(mode appMode, customTitle string, background bool) *browserTab {
	if !a.browser.on {
		a.setBrowserMode(true)
	}
	title := browserSingleLineTitle(customTitle)
	if background {
		t := a.openModeBrowserTab(mode, true)
		if title != "" {
			t.customTitle = title
		}
		return t
	}
	if cur := a.browserActiveTab(); cur != nil && cur.kind == browserTabNew {
		cur.kind = browserTabMode
		cur.mode = mode
		if mode.isPlugin() {
			cur.pluginID = a.resolvePluginID(mode)
		} else {
			cur.pluginID = ""
		}
		if title != "" {
			cur.customTitle = title
		}
		a.browser.switching = true
		a.changeMainMode(mode, false)
		a.browser.switching = false
		a.redraw()
		return cur
	}
	if cur := a.browserActiveTab(); cur != nil && cur.mode == mode && (!mode.isPlugin() || cur.pluginID == a.resolvePluginID(mode)) {
		if title != "" {
			cur.customTitle = title
		}
		return cur
	}
	t := a.openModeBrowserTab(mode, false)
	if title != "" {
		t.customTitle = title
	}
	return t
}

func (a *app) browserRunSearchInTab(t *browserTab, mode appMode, q string, background bool) {
	prevTab := a.browserActiveTab()
	prevQuery := a.query
	var prevPages []*page
	if background && prevTab != nil && prevTab.kind == browserTabMode && prevTab.mode == mode && (mode == modeDouyin || mode == modeTikTok) {
		prevPages = a.pages
	}
	a.browserRunInTab(t, func() {
		a.browserRunModeSearch(mode, q)
	})
	if background && prevTab != nil && prevTab.kind == browserTabMode && prevTab.mode == mode && (mode == modeDouyin || mode == modeTikTok) {
		a.query = prevQuery
		if prevPages != nil && len(a.pages) > 0 && (len(prevPages) == 0 || a.pages[0] != prevPages[0]) {
			a.pages = prevPages
		}
	}
}

func (a *app) browserRunModeSearch(mode appMode, q string) {
	q = strings.TrimSpace(q)
	if q == "" {
		return
	}
	switch mode {
	case modeDouyin:
		a.query = q
		if a.c == nil {
			return
		}
		if len(a.pages) > 0 {
			a.search(q)
		} else {
			p := a.searchPage(q)
			a.pages = []*page{p}
		}
	case modeTikTok:
		a.query = q
		if a.tt == nil {
			return
		}
		if len(a.pages) > 0 {
			a.search(q)
		} else {
			a.pages = []*page{{title: "搜索：" + q, next: a.tt.Search(q), grid: true}}
		}
	case modeBili:
		a.biliSearch(q)
	case modeYouTube:
		a.ytSearch(q)
	case modeHongguo:
		a.hgSearch(q)
	case modeFanqie:
		a.fqSearch(q)
	case modeRenren:
		a.rrSearch(q)
	case modeTVBox:
		a.tvSearch(q)
	case modeXimalaya:
		a.xmSearch(q)
	case modeLive:
		a.liveRunSearch(q)
	default:
		if mode.isPlugin() {
			if id := a.resolvePluginID(mode); id != "" {
				a.pluginSearch(id, q)
			}
		}
	}
}

func parseBrowserOmniboxPrefix(raw string) (appMode, string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(strings.ToLower(s), "http://") || strings.HasPrefix(strings.ToLower(s), "https://") {
		return modeNone, "", false
	}
	sepIdx := -1
	sepLen := 1
	for i, r := range s {
		if r == ':' {
			sepIdx = i
			sepLen = 1
			break
		}
		if r == '：' {
			sepIdx = i
			sepLen = len("：")
			break
		}
		if r == ' ' || r == '\t' || r == '/' {
			return modeNone, "", false
		}
	}
	if sepIdx <= 0 {
		return modeNone, "", false
	}
	prefix := strings.ToLower(strings.TrimSpace(s[:sepIdx]))
	rest := strings.TrimSpace(s[sepIdx+sepLen:])
	if rest == "" {
		return modeNone, "", false
	}
	switch prefix {
	case "b", "bili", "bilibili":
		return modeBili, rest, true
	case "yt", "youtube":
		return modeYouTube, rest, true
	case "dy", "douyin":
		return modeDouyin, rest, true
	case "tt", "tiktok":
		return modeTikTok, rest, true
	case "hg", "hongguo":
		return modeHongguo, rest, true
	case "fq", "fanqie":
		return modeFanqie, rest, true
	case "rr", "renren":
		return modeRenren, rest, true
	case "tv", "tvbox":
		return modeTVBox, rest, true
	case "xm", "ximalaya":
		return modeXimalaya, rest, true
	case "live":
		return modeLive, rest, true
	default:
		return modeNone, "", false
	}
}

func extractBrowserCandidateURL(raw string) string {
	s := strings.TrimSpace(raw)
	if m := browserURLRe.FindString(s); m != "" {
		return strings.TrimRight(m, ".,;!?)]}'\"，。！？；）】》")
	}
	if browserBareURLHostRe.MatchString(s) {
		tok := strings.Fields(s)[0]
		return "https://" + strings.TrimRight(tok, ".,;!?)]}'\"，。！？；）】》")
	}
	return ""
}

func hostMatchesDomain(host, domain string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	return host == domain || strings.HasSuffix(host, "."+domain)
}

func (a *app) findXHSPluginID(candidate string) string {
	if a.pluginReg != nil {
		for _, m := range a.pluginReg.Manifests() {
			if _, _, _, ok := m.MatchOpen(candidate); ok {
				return m.ID
			}
		}
		for _, id := range []string{"xhs", "myxhs"} {
			if _, ok := a.pluginReg.Manifest(id); ok {
				return id
			}
		}
	}
	for _, id := range []string{"xhs", "myxhs"} {
		if _, ok := knownPluginManifest(id); ok {
			return id
		}
	}
	return ""
}

func (a *app) browserOpenOmnibox(raw string, background bool) bool {
	q := strings.TrimSpace(raw)
	if q == "" {
		return false
	}

	// 1. Platform search prefixes (b:, yt:, dy:, tt:, hg:, fq:, rr:, tv:, xm:, live:).
	if mode, rest, ok := parseBrowserOmniboxPrefix(q); ok {
		t := a.browserTargetTab(mode, rest, background)
		a.browserRunSearchInTab(t, mode, rest, background)
		return true
	}

	// 2. Bare Bilibili BV1... or av12345 ID (or inside pasted text/URL).
	if bvid := bili.ExtractBVID(q); bvid != "" {
		t := a.browserTargetTab(modeBili, bvid, background)
		a.browserRunInTab(t, func() {
			a.biliOpenVideoInMain(bili.Video{BVID: bvid, Title: bvid}, 0, nil, false)
		})
		return true
	}
	if m := browserBiliAVRe.FindStringSubmatch(q); len(m) == 2 {
		if aid, err := strconv.ParseInt(m[1], 10, 64); err == nil && aid > 0 {
			bvid := bili.AVToBV(aid)
			if bvid != "" {
				t := a.browserTargetTab(modeBili, bvid, background)
				a.browserRunInTab(t, func() {
					a.biliOpenVideoInMain(bili.Video{AID: aid, BVID: bvid, Title: bvid}, 0, nil, false)
				})
				return true
			}
		}
	}

	// 3. URLs (direct or embedded inside share copy).
	if candidate := extractBrowserCandidateURL(q); candidate != "" {
		if u, err := url.Parse(candidate); err == nil && u.Hostname() != "" {
			host := strings.ToLower(u.Hostname())
			switch {
			// Bilibili: live, space, b23.tv short link, or any bilibili.com URL.
			case host == "b23.tv" || strings.HasSuffix(host, ".b23.tv") || bili.IsShortLink(candidate):
				t := a.browserTargetTab(modeBili, "哔哩哔哩", background)
				a.browserRunInTab(t, func() {
					if b := a.ensureBili(); b != nil && b.svc != nil {
						a.biliFollowLink(candidate)
					}
				})
				return true
			case hostMatchesDomain(host, "bilibili.com"):
				if m := biliLivePattern.FindStringSubmatch(candidate); len(m) == 2 {
					if rid, err := strconv.ParseInt(m[1], 10, 64); err == nil && rid > 0 {
						title := fmt.Sprintf("直播间 %d", rid)
						t := a.browserTargetTab(modeBili, title, background)
						a.browserRunInTab(t, func() {
							a.biliOpenLive(bili.LiveRoom{RoomID: rid, Title: title})
						})
						return true
					}
				}
				if m := biliSpacePattern.FindStringSubmatch(candidate); len(m) == 2 {
					if mid, err := strconv.ParseInt(m[1], 10, 64); err == nil && mid > 0 {
						title := fmt.Sprintf("UP 主 %d", mid)
						t := a.browserTargetTab(modeBili, title, background)
						a.browserRunInTab(t, func() {
							a.biliOpenSpace(mid, "", "")
						})
						return true
					}
				}
				t := a.browserTargetTab(modeBili, "哔哩哔哩", background)
				a.browserRunInTab(t, func() {
					if !a.biliOpenLink(candidate) {
						a.biliSearch(candidate)
					}
				})
				return true

			// YouTube: watch, youtu.be, shorts, live, embed, or general youtube.com URL.
			case hostMatchesDomain(host, "youtube.com") || host == "youtu.be" || hostMatchesDomain(host, "youtube-nocookie.com"):
				if vid := yt.ExtractVideoID(candidate); vid != "" {
					t := a.browserTargetTab(modeYouTube, vid, background)
					a.browserRunInTab(t, func() {
						a.ytOpenVideo(yt.Video{ID: vid, Title: vid})
					})
					return true
				}
				t := a.browserTargetTab(modeYouTube, "YouTube", background)
				a.browserRunInTab(t, func() {
					a.ytSearch(candidate)
				})
				return true

			// Douyin: video, note, user, live.douyin.com, v.douyin.com short links.
			case hostMatchesDomain(host, "douyin.com") || hostMatchesDomain(host, "iesdouyin.com"):
				if dy.IsShortLink(candidate) {
					t := a.browserTargetTab(modeDouyin, "抖音", background)
					a.browserRunInTab(t, func() {
						if a.c != nil {
							a.followDouyinShort(candidate)
						}
					})
					return true
				}
				if m := browserDouyinLiveRe.FindStringSubmatch(candidate); len(m) == 2 {
					t := a.browserTargetTab(modeDouyin, m[1], background)
					a.browserRunSearchInTab(t, modeDouyin, m[1], background)
					return true
				}
				title := "抖音"
				if m := dyVideoLink.FindStringSubmatch(u.Path + "?" + u.RawQuery); len(m) == 2 {
					title = m[1]
					t := a.browserTargetTab(modeDouyin, title, background)
					a.browserRunInTab(t, func() {
						a.openDouyinLink(candidate)
					})
					return true
				}
				if m := dyUserLink.FindStringSubmatch(u.Path); len(m) == 2 && m[1] != "self" {
					t := a.browserTargetTab(modeDouyin, m[1], background)
					a.browserRunInTab(t, func() {
						if len(a.pages) > 0 {
							a.openDouyinLink(candidate)
						} else if a.c != nil {
							a.pages = []*page{{title: "@" + m[1], authorID: m[1], next: a.c.Posts(m[1]), grid: true, covers: portraitCovers}}
						}
					})
					return true
				}
				t := a.browserTargetTab(modeDouyin, title, background)
				a.browserRunSearchInTab(t, modeDouyin, candidate, background)
				return true

			// TikTok: tiktok.com, vm.tiktok.com, vt.tiktok.com.
			case hostMatchesDomain(host, "tiktok.com"):
				title := "TikTok"
				if m := browserTikTokVideoRe.FindStringSubmatch(u.Path); len(m) == 2 {
					title = m[1]
					t := a.browserTargetTab(modeTikTok, title, background)
					a.browserRunInTab(t, func() {
						if a.tt != nil {
							a.openVideoByID(m[1], a.tt.Video)
						}
					})
					return true
				}
				if m := browserTikTokUserRe.FindStringSubmatch(u.Path); len(m) == 2 {
					title = "@" + m[1]
					t := a.browserTargetTab(modeTikTok, title, background)
					a.browserRunSearchInTab(t, modeTikTok, m[1], background)
					return true
				}
				t := a.browserTargetTab(modeTikTok, title, background)
				a.browserRunSearchInTab(t, modeTikTok, candidate, background)
				return true

			// Fanqie: fanqienovel.com/page/<bookID> or general fanqienovel.com URL.
			case hostMatchesDomain(host, "fanqienovel.com"):
				if m := browserFanqieBookRe.FindStringSubmatch(u.Path + "?" + u.RawQuery); len(m) == 2 {
					bookID := m[1]
					t := a.browserTargetTab(modeFanqie, bookID, background)
					a.browserRunInTab(t, func() {
						a.fqOpenBook(fq.BookSummary{SourceID: fq.BuiltinSourceID, BookID: bookID})
					})
					return true
				}
				t := a.browserTargetTab(modeFanqie, "番茄小说", background)
				a.browserRunInTab(t, func() {
					a.fqSearch(candidate)
				})
				return true

			// Hongguo: hongguoduanju.com / *hongguo* URLs.
			case strings.Contains(host, "hongguo"):
				if m := browserHongguoIDRe.FindStringSubmatch(u.Path + "?" + u.RawQuery); len(m) == 2 {
					seriesID := m[1]
					t := a.browserTargetTab(modeHongguo, seriesID, background)
					a.browserRunInTab(t, func() {
						a.hgOpenDetail(hg.Series{ID: seriesID})
					})
					return true
				}
				t := a.browserTargetTab(modeHongguo, "红果短剧", background)
				a.browserRunInTab(t, func() {
					a.hgSearch(candidate)
				})
				return true

			// Xiaohongshu: xiaohongshu.com / xhslink.com -> xhs plugin if registered, else search.
			case hostMatchesDomain(host, "xiaohongshu.com") || hostMatchesDomain(host, "xhslink.com"):
				if id := a.findXHSPluginID(candidate); id != "" {
					pm := pluginMode(id)
					t := a.browserTargetTab(pm, "小红书", background)
					a.browserRunInTab(t, func() {
						a.pluginSearch(id, candidate)
					})
					return true
				}
			}
		}
	}

	// 4. Plain keywords without prefix: search in active tab's mode.
	targetMode := a.mode
	if cur := a.browserActiveTab(); cur != nil && cur.mode != modeNone {
		targetMode = cur.mode
	}
	if targetMode == modeNone {
		targetMode = modeDouyin
	}
	t := a.browserTargetTab(targetMode, q, background)
	a.browserRunSearchInTab(t, targetMode, q, background)
	return true
}
