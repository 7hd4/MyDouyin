package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	browserTopBarHeight      float32 = 42
	browserSideBarWidth      float32 = 220
	browserMaxClosedTabs     int     = 20
	browserEdgePeekZone      float32 = 14
	browserEdgePeekLinger            = 260 * time.Millisecond
)

type browserTabLayout string

const (
	browserTabsTop  browserTabLayout = "top"
	browserTabsSide browserTabLayout = "side"
)

func normalizeBrowserTabLayout(raw string) browserTabLayout {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(browserTabsSide), "vertical", "left", "arc":
		return browserTabsSide
	default:
		return browserTabsTop
	}
}

type browserTabKind uint8

const (
	browserTabMode browserTabKind = iota
	browserTabNew
)

// shortTabSession holds isolated per-tab browsing and playback state for
// Douyin and TikTok while sharing the underlying platform client, account, and
// cover cache on app.
type shortTabSession struct {
	mode        appMode
	pages       []*page
	stacks      map[*page][]*page
	query       string
	paused      bool
	held        *slot
	sheet       *sheet
	picks       *page
	feed        *page
	home        *page
	orbitPicks  *page
	follow      *page
	friends     *page
	live        *page
	drama       *page
	mine        map[string]*page
	mineTab     string
	mineFrom    []*page
	tab         int
	tabPages    map[int]*page
	liveChat    *liveRoomView
	theater     bool
	theaterPrev bool
}

// browserTab represents a single browser-like tab in desktop Browser Mode.
type browserTab struct {
	id          uint64
	kind        browserTabKind
	mode        appMode
	pluginID    string
	pinned      bool
	muted       bool
	savedMuted  bool // previous global mute state before this muted tab mounted
	customTitle string
	omnibox     string
	omniboxBox  ui.Handle
	focusOmni   bool
	stage       modeMemory

	short  *shortTabSession
	bili   *biliApp
	yt     *ytApp
	hg     *hgApp
	fq     *fqApp
	rr     *rrApp
	tv     *tvApp
	ml     *liveApp
	xm     *xmApp
	plugin *pluginApp
}

// browserWorkspace owns the desktop multi-tab browser mode state. When on is
// false, the application runs in classic single-surface mode with zero
// behavioral change.
type browserWorkspace struct {
	on            bool
	layout        browserTabLayout
	sideCollapsed bool
	sideAutoHide  bool

	topPeek    bool
	topPeekAt  time.Time
	sidePeek   bool
	sidePeekAt time.Time

	tabs         []*browserTab
	activeID     uint64
	hoveredTabID uint64
	nextID       uint64
	closed       []*browserTab
	switching    bool

	// Shared canonical mode instances whose backend Service, Store, and cover
	// cache are reused across sibling tabs of the same platform.
	sharedBili    *biliApp
	sharedYT      *ytApp
	sharedHG      *hgApp
	sharedFQ      *fqApp
	sharedRR      *rrApp
	sharedTV      *tvApp
	sharedML      *liveApp
	sharedXM      *xmApp
	sharedPlugins map[string]*pluginApp
}

func (a *app) browserLayout() browserTabLayout {
	return normalizeBrowserTabLayout(string(a.browser.layout))
}

func (a *app) browserSideAutoHideValue() bool {
	return a.browser.sideAutoHide
}

func (a *app) browserActiveTab() *browserTab {
	if !a.browser.on {
		return nil
	}
	for _, t := range a.browser.tabs {
		if t != nil && t.id == a.browser.activeID {
			return t
		}
	}
	if len(a.browser.tabs) > 0 {
		return a.browser.tabs[0]
	}
	return nil
}

func (a *app) browserActiveIndex() int {
	for i, t := range a.browser.tabs {
		if t != nil && t.id == a.browser.activeID {
			return i
		}
	}
	if len(a.browser.tabs) > 0 {
		return 0
	}
	return -1
}

func (a *app) browserActiveIsNewTab() bool {
	t := a.browserActiveTab()
	return a.browser.on && t != nil && t.kind == browserTabNew
}
