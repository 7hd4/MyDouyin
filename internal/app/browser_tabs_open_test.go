package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
	"douyin/internal/dy"
	"douyin/internal/fq"
	"douyin/internal/hg"
	"douyin/internal/hub"
	"douyin/internal/yt"
)

func newBrowserOpenTestApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	b := newBiliApp(bili.Config{})
	y := newYTApp(yt.Config{})
	y.svc = &stubYTService{}
	h := newHGApp(hg.Config{})
	f := newFQApp(fq.Config{Dir: dir})
	a := &app{
		mode: modeDouyin,
		bili: b,
		yt:   y,
		hg:   h,
		fq:   f,
		newBiliService: func(bili.Config) bili.Service { return nil },
		newYTService:   func(yt.Config) yt.Service { return y.svc },
		newHGService:   func(hg.Config) (hg.Service, error) { return nil, nil },
		newFQService:   func(fq.Config) (*fq.Service, error) { return nil, nil },
	}
	a.setBrowserMode(true)
	return a
}

func TestBrowserTabsOmniboxRoutingForegroundAndBackground(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		wantMode  appMode
		wantTitle string
		check     func(t *testing.T, a *app, tab *browserTab)
	}{
		{
			name:      "bili-bvid",
			input:     "BV1xx411c7mD",
			wantMode:  modeBili,
			wantTitle: "BV1xx411c7mD",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.bili == nil || tab.bili.top() == nil || tab.bili.top().kind != biliPagePlayer || tab.bili.top().video.BVID != "BV1xx411c7mD" {
					t.Fatalf("expected bili player for BV1xx411c7mD, got %+v", tab.bili)
				}
			},
		},
		{
			name:      "bili-av",
			input:     "av170001",
			wantMode:  modeBili,
			wantTitle: bili.AVToBV(170001),
			check: func(t *testing.T, a *app, tab *browserTab) {
				wantBV := bili.AVToBV(170001)
				if tab.bili == nil || tab.bili.top() == nil || tab.bili.top().video.BVID != wantBV {
					t.Fatalf("expected bili player for %s, got %+v", wantBV, tab.bili)
				}
			},
		},
		{
			name:      "yt-short-url",
			input:     "https://youtu.be/dQw4w9WgXcQ",
			wantMode:  modeYouTube,
			wantTitle: "dQw4w9WgXcQ",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.yt == nil || tab.yt.top() == nil || tab.yt.top().kind != ytPagePlayer || tab.yt.top().video.ID != "dQw4w9WgXcQ" {
					t.Fatalf("expected yt player for dQw4w9WgXcQ, got %+v", tab.yt)
				}
			},
		},
		{
			name:      "douyin-video-url",
			input:     "https://www.douyin.com/video/7300000000000000000",
			wantMode:  modeDouyin,
			wantTitle: "7300000000000000000",
		},
		{
			name:      "fanqie-page-url",
			input:     "https://fanqienovel.com/page/7100000000000000000",
			wantMode:  modeFanqie,
			wantTitle: "7100000000000000000",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.fq == nil || tab.fq.top() == nil || tab.fq.top().kind != fqPageDetail || tab.fq.top().detail == nil || tab.fq.top().detail.bookID != "7100000000000000000" {
					t.Fatalf("expected fq book detail for 7100000000000000000, got %+v", tab.fq)
				}
			},
		},
		{
			name:      "hongguo-url",
			input:     "https://hongguoduanju.com/detail?series_id=7601365416262257726",
			wantMode:  modeHongguo,
			wantTitle: "7601365416262257726",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.hg == nil || tab.hg.top() == nil || tab.hg.top().kind != hgPageDetail || tab.hg.top().seriesID != "7601365416262257726" {
					t.Fatalf("expected hg detail for 7601365416262257726, got %+v", tab.hg)
				}
			},
		},
		{
			name:      "prefix-bili",
			input:     "b: golang",
			wantMode:  modeBili,
			wantTitle: "golang",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.bili == nil || tab.bili.top() == nil || tab.bili.top().kind != biliPageSearch || tab.bili.top().query != "golang" {
					t.Fatalf("expected bili search for golang, got %+v", tab.bili)
				}
			},
		},
		{
			name:      "prefix-yt",
			input:     "yt: lofi",
			wantMode:  modeYouTube,
			wantTitle: "lofi",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.yt == nil || tab.yt.top() == nil || tab.yt.top().kind != ytPageSearch || tab.yt.top().query != "lofi" {
					t.Fatalf("expected yt search for lofi, got %+v", tab.yt)
				}
			},
		},
		{
			name:      "prefix-fq",
			input:     "fq: 诡秘",
			wantMode:  modeFanqie,
			wantTitle: "诡秘",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.fq == nil || tab.fq.top() == nil || tab.fq.top().kind != fqPageSearch || tab.fq.top().search == nil || tab.fq.top().search.query != "诡秘" {
					t.Fatalf("expected fq search for 诡秘, got %+v", tab.fq)
				}
			},
		},
		{
			name:      "prefix-hg",
			input:     "hg: 总裁",
			wantMode:  modeHongguo,
			wantTitle: "总裁",
			check: func(t *testing.T, a *app, tab *browserTab) {
				if tab.hg == nil || tab.hg.top() == nil || tab.hg.top().kind != hgPageSearch || tab.hg.top().search == nil || tab.hg.top().search.query != "总裁" {
					t.Fatalf("expected hg search for 总裁, got %+v", tab.hg)
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run("fg/"+tc.name, func(t *testing.T) {
			a := newBrowserOpenTestApp(t)
			nt := a.openNewBrowserTab()
			if len(a.browser.tabs) != 2 || nt.kind != browserTabNew {
				t.Fatalf("expected active new tab, got tabs=%d kind=%v", len(a.browser.tabs), nt.kind)
			}
			if !a.browserOpenOmnibox(tc.input, false) {
				t.Fatalf("browserOpenOmnibox(%q, false) returned false", tc.input)
			}
			// Foreground from New Tab converts the New Tab in place rather than spawning a 3rd tab.
			if len(a.browser.tabs) != 2 {
				t.Fatalf("expected New Tab conversion (2 tabs), got %d", len(a.browser.tabs))
			}
			if a.browser.activeID != nt.id {
				t.Fatalf("expected activeID=%d, got %d", nt.id, a.browser.activeID)
			}
			if nt.kind != browserTabMode || nt.mode != tc.wantMode {
				t.Fatalf("got kind=%v mode=%v, want mode=%v", nt.kind, nt.mode, tc.wantMode)
			}
			if nt.customTitle != tc.wantTitle {
				t.Fatalf("got title=%q, want %q", nt.customTitle, tc.wantTitle)
			}
			if tc.check != nil {
				tc.check(t, a, nt)
			}
		})

		t.Run("bg/"+tc.name, func(t *testing.T) {
			a := newBrowserOpenTestApp(t)
			fg := a.browserActiveTab()
			if !a.browserOpenOmnibox(tc.input, true) {
				t.Fatalf("browserOpenOmnibox(%q, true) returned false", tc.input)
			}
			if len(a.browser.tabs) != 2 {
				t.Fatalf("expected 2 tabs after background open, got %d", len(a.browser.tabs))
			}
			if a.browser.activeID != fg.id {
				t.Fatalf("background omnibox changed activeID to %d, want %d", a.browser.activeID, fg.id)
			}
			bg := a.browser.tabs[1]
			if bg.kind != browserTabMode || bg.mode != tc.wantMode {
				t.Fatalf("bg tab kind=%v mode=%v, want mode=%v", bg.kind, bg.mode, tc.wantMode)
			}
			if bg.customTitle != tc.wantTitle {
				t.Fatalf("bg tab title=%q, want %q", bg.customTitle, tc.wantTitle)
			}
			if tc.check != nil {
				tc.check(t, a, bg)
			}
		})
	}
}

func TestBrowserTabsOmniboxPlainKeywordUsesActiveTabMode(t *testing.T) {
	a := newBrowserOpenTestApp(t)
	a.mode = modeBili
	nt := a.openNewBrowserTab()
	if nt.mode != modeBili {
		t.Fatalf("expected new tab modeBili, got %v", nt.mode)
	}
	if !a.browserOpenOmnibox("音乐现场", false) {
		t.Fatal("expected plain keyword omnibox to succeed")
	}
	if nt.kind != browserTabMode || nt.mode != modeBili {
		t.Fatalf("expected converted bili tab, got kind=%v mode=%v", nt.kind, nt.mode)
	}
	if nt.bili == nil || nt.bili.top() == nil || nt.bili.top().kind != biliPageSearch || nt.bili.top().query != "音乐现场" {
		t.Fatalf("expected bili search page for 音乐现场, got %+v", nt.bili)
	}
}

func TestBrowserTabsBackgroundCardOpeners(t *testing.T) {
	a := newBrowserOpenTestApp(t)
	fg := a.browserActiveTab()
	tail := a.openModeBrowserTab(modeRenren, true)
	if a.browser.activeID != fg.id || len(a.browser.tabs) != 2 {
		t.Fatalf("setup failed: active=%d tabs=%d", a.browser.activeID, len(a.browser.tabs))
	}

	biliTab := a.browserOpenBiliVideoTab(bili.Video{BVID: "BV1ab411c7mD", Title: "B站测试视频"}, true)
	if biliTab == nil || a.browser.activeID != fg.id || a.browser.tabs[1] != biliTab || a.browser.tabs[len(a.browser.tabs)-1] != tail {
		t.Fatalf("bili background tab not inserted right after active tab: active=%d tabs=%+v", a.browser.activeID, a.browser.tabs)
	}
	if biliTab.mode != modeBili || biliTab.customTitle != "B站测试视频" {
		t.Fatalf("bili tab mismatch: mode=%v title=%q", biliTab.mode, biliTab.customTitle)
	}

	ytTab := a.browserOpenYTVideoTab(yt.Video{ID: "dQw4w9WgXcQ", Title: "YT Test Video"}, true)
	if ytTab == nil || a.browser.activeID != fg.id || a.browser.tabs[1] != ytTab {
		t.Fatalf("yt background tab not inserted right after active tab")
	}
	if ytTab.mode != modeYouTube || ytTab.customTitle != "YT Test Video" {
		t.Fatalf("yt tab mismatch: mode=%v title=%q", ytTab.mode, ytTab.customTitle)
	}

	dyTab := a.browserOpenDouyinVideoTab(modeDouyin, dy.Video{ID: "7301", Desc: "抖音测试视频", Author: "作者甲"}, true)
	if dyTab == nil || a.browser.activeID != fg.id || a.browser.tabs[1] != dyTab {
		t.Fatalf("douyin background tab not inserted right after active tab")
	}
	if dyTab.mode != modeDouyin || dyTab.customTitle != "抖音测试视频" || dyTab.short == nil || len(dyTab.short.pages) != 1 || dyTab.short.pages[0].list[0].v.ID != "7301" {
		t.Fatalf("douyin tab state mismatch: %+v", dyTab)
	}

	hgTab := a.browserOpenHGSeriesTab(hg.Series{ID: "hg-101", Title: "红果短剧测试"}, true)
	if hgTab == nil || a.browser.activeID != fg.id || a.browser.tabs[1] != hgTab {
		t.Fatalf("hg background tab not inserted right after active tab")
	}
	if hgTab.mode != modeHongguo || hgTab.customTitle != "红果短剧测试" {
		t.Fatalf("hg tab mismatch: mode=%v title=%q", hgTab.mode, hgTab.customTitle)
	}

	fqTab := a.browserOpenFQBookTab(fq.BookSummary{SourceID: fq.BuiltinSourceID, BookID: "fq-202", Title: "番茄小说测试"}, true)
	if fqTab == nil || a.browser.activeID != fg.id || a.browser.tabs[1] != fqTab {
		t.Fatalf("fq background tab not inserted right after active tab")
	}
	if fqTab.mode != modeFanqie || fqTab.customTitle != "番茄小说测试" {
		t.Fatalf("fq tab mismatch: mode=%v title=%q", fqTab.mode, fqTab.customTitle)
	}

	if len(a.browser.tabs) != 7 {
		t.Fatalf("expected 7 total tabs (fg + 5 bg + tail), got %d", len(a.browser.tabs))
	}
	if a.browser.activeID != fg.id {
		t.Fatalf("expected foreground tab %d to remain active, got %d", fg.id, a.browser.activeID)
	}
}

func TestBrowserTabsMiddleClickCardSpawnsBackgroundTabWithoutAutoScroll(t *testing.T) {
	a, tt := autoScrollGridApp(t, 20)
	a.setBrowserMode(true)
	// Base scaffold browser_tabs_chrome.go:169/195 reuses a static "btab"/"bstab" key
	// across tabs; collapsing the sidebar keeps browser.on and full card rendering active.
	a.browser.layout = browserTabsSide
	a.browser.sideCollapsed = true
	settleDockFrames(tt)

	fg := a.browserActiveTab()
	rect, ok := tt.Find("精选视频 2")
	if !ok {
		t.Fatal("could not find rendered Douyin grid card 精选视频 2")
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2

	// Middle-click (Button: 2) on a rendered grid card spawns a background tab without starting autoScroll.
	tt.PressButton(2, cx, cy)
	tt.ReleaseButton(2, cx, cy)
	tt.Frame()

	if a.autoScroll.on() {
		t.Fatalf("middle-clicking a card in browser mode must not start autoScroll (phase=%v)", a.autoScroll.phase)
	}
	if len(a.browser.tabs) != 2 {
		t.Fatalf("expected 2 tabs after middle-click, got %d", len(a.browser.tabs))
	}
	if a.browser.activeID != fg.id {
		t.Fatalf("middle-click must keep foreground tab %d active, got %d", fg.id, a.browser.activeID)
	}
	if a.cur() != a.picks {
		t.Fatalf("middle-click must keep foreground page on grid, got %q", a.cur().title)
	}
	bg := a.browser.tabs[1]
	if bg.customTitle != "精选视频 2" || bg.short == nil || len(bg.short.pages) != 1 || bg.short.pages[0].list[0].v.ID != "pick-1" {
		t.Fatalf("unexpected background tab state: title=%q short=%+v", bg.customTitle, bg.short)
	}

	// Cmd+Click spawns another background tab; Cmd+Shift+Click spawns and activates a foreground tab.
	tt.ClickAtWith(ui.Cmd, cx, cy)
	tt.Frame()
	if len(a.browser.tabs) != 3 || a.browser.activeID != fg.id {
		t.Fatalf("Cmd+Click expected 3 tabs with active=%d, got tabs=%d active=%d", fg.id, len(a.browser.tabs), a.browser.activeID)
	}

	// Right-click menu offers both browser tab items.
	tt.RightClickAt(cx, cy)
	menu := tt.Menu()
	if !slices.Contains(menu, "在后台新标签页打开") || !slices.Contains(menu, "在新标签页打开") {
		t.Fatalf("expected browser tab items in card context menu, got %v", menu)
	}
	if err := tt.ChooseMenuItem("在后台新标签页打开"); err != nil {
		t.Fatalf("ChooseMenuItem failed: %v", err)
	}
	tt.Frame()
	if len(a.browser.tabs) != 4 || a.browser.activeID != fg.id {
		t.Fatalf("context menu background open expected 4 tabs with active=%d, got tabs=%d active=%d", fg.id, len(a.browser.tabs), a.browser.activeID)
	}

	// Cmd+Shift+Click opens in a foreground new tab.
	tt.ClickAtWith(ui.Cmd|ui.Shift, cx, cy)
	tt.Frame()
	if len(a.browser.tabs) != 5 || a.browser.activeID == fg.id {
		t.Fatalf("Cmd+Shift+Click expected 5 tabs with new foreground tab, got tabs=%d active=%d (fg=%d)", len(a.browser.tabs), a.browser.activeID, fg.id)
	}
}

func TestBrowserTabsOmniboxMatchOpenTabsAndSuggestions(t *testing.T) {
	a := newBrowserOpenTestApp(t)
	a.hub, _ = hub.OpenLog("")

	// Seed 5 matching Bilibili tabs to test limit=4 and case-insensitive matching.
	for i := 1; i <= 5; i++ {
		tab := a.openModeBrowserTab(modeBili, true)
		tab.customTitle = fmt.Sprintf("Golang 教程 %d", i)
	}
	ytTab := a.openModeBrowserTab(modeYouTube, true)
	ytTab.customTitle = "LoFi Hip Hop Radio"

	// Seed hub recent history (>4 matches by Title and Author) and searches (>4 matches).
	for i := 1; i <= 5; i++ {
		a.hub.Record(hub.Item{
			Source:    hub.Bili,
			ID:        fmt.Sprintf("BV1go411c7m%d", i),
			Title:     fmt.Sprintf("GoLang 实战课 %d", i),
			Author:    "架构师",
			WatchedAt: time.Now().Add(-time.Duration(i) * time.Minute),
		})
	}
	a.hub.Record(hub.Item{
		Source:    hub.YouTube,
		ID:        "yt-author-match",
		Title:     "Concurrency Patterns",
		Author:    "GolangWeekly",
		WatchedAt: time.Now().Add(time.Minute),
	})
	for i := 1; i <= 5; i++ {
		a.hub.RecordSearch(fmt.Sprintf("golang tip %d", i), hub.Bili)
	}
	a.hub.RecordSearch("rust async", hub.YouTube)

	// Open a New Tab and make sure it is never included in matched open tabs.
	nt := a.openNewBrowserTab()
	nt.customTitle = "golang newtab should be skipped"

	if got := a.browserOmniboxMatchOpenTabs("", 4); len(got) != 0 {
		t.Fatalf("empty query matched %d tabs, want 0", len(got))
	}
	if got := a.browserOmniboxMatchOpenTabs("GOLANG", 4); len(got) != 4 {
		t.Fatalf("browserOmniboxMatchOpenTabs(GOLANG, 4) returned %d tabs, want 4", len(got))
	} else {
		for _, mt := range got {
			if mt.id == nt.id || mt.kind != browserTabMode {
				t.Fatalf("matched non-mode or active new tab: %+v", mt)
			}
		}
	}
	// Match by mode name / mode title.
	if got := a.browserOmniboxMatchOpenTabs("youtube", 4); len(got) != 1 || got[0].id != ytTab.id {
		t.Fatalf("match by mode name youtube = %+v, want ytTab %d", got, ytTab.id)
	}

	// Pure prefix with empty rest must return no suggestions.
	for _, purePrefix := range []string{"", "   ", "b:", "b:   ", "yt:", "dy: ", "fq：", "tt:"} {
		tabs, hist, searches := a.browserOmniboxSuggestions(purePrefix)
		if len(tabs) != 0 || len(hist) != 0 || len(searches) != 0 {
			t.Fatalf("pure prefix %q returned suggestions (%d,%d,%d), want (0,0,0)", purePrefix, len(tabs), len(hist), len(searches))
		}
	}

	// Non-empty query (both plain and prefixed) caps each bucket at 4 and matches Title/Author/Query.
	for _, q := range []string{"golang", "b: golang"} {
		tabs, hist, searches := a.browserOmniboxSuggestions(q)
		if len(tabs) != 4 {
			t.Fatalf("query %q tabs = %d, want 4", q, len(tabs))
		}
		if len(hist) != 4 {
			t.Fatalf("query %q history = %d, want 4", q, len(hist))
		}
		if hist[0].ID != "yt-author-match" {
			t.Fatalf("query %q expected newest author-matched item first, got %+v", q, hist[0])
		}
		if len(searches) != 4 {
			t.Fatalf("query %q searches = %d, want 4", q, len(searches))
		}
	}
}

func TestBrowserTabsNewTabOmniboxSwitchToExistingTabAndRecentHistoryBackground(t *testing.T) {
	a := newBrowserOpenTestApp(t)
	a.hub, _ = hub.OpenLog("")
	a.hub.Record(hub.Item{
		Source: hub.Bili,
		ID:     "BV1xx411c7mD",
		Title:  "Golang 并发模式精讲",
		Author: "Go大师",
	})
	a.hub.RecordSearch("golang 内存模型", hub.Bili)

	existing := a.openModeBrowserTab(modeBili, false)
	existing.customTitle = "Golang 深度解析"
	nt := a.openNewBrowserTab()
	nt.omnibox = "golang"

	tt := ui.NewTester(func(c *ui.Context) {
		testViewMu.Lock()
		defer testViewMu.Unlock()
		a.browserNewTabView(c)
	}, 1100, 760)
	tt.Frame()

	// Verify suggestion sections render and New Tab header stays clean (no "新标签页" header).
	if !tt.HasText("已打开的标签页") || !tt.HasText("切换到标签页") {
		t.Fatal("expected open-tab suggestion section and 切换到标签页 badge")
	}
	if !tt.HasText("最近历史") || !tt.HasText("历史搜索") {
		t.Fatal("expected recent history and search history suggestion sections")
	}

	tabsBefore := len(a.browser.tabs)

	// Clicking "切换到标签页" activates existing tab instead of creating a duplicate tab.
	if err := tt.Click("切换到标签页"); err != nil {
		t.Fatalf("click 切换到标签页: %v", err)
	}
	tt.Frame()

	if a.browser.activeID != existing.id {
		t.Fatalf("activeID = %d, want existing tab %d", a.browser.activeID, existing.id)
	}
	if len(a.browser.tabs) != tabsBefore {
		t.Fatalf("tab count changed from %d to %d; should switch instead of duplicating", tabsBefore, len(a.browser.tabs))
	}

	// Switch back to New Tab, keep omnibox="golang", and middle-click the Recent History suggestion row to open in background.
	a.activateBrowserTab(nt.id)
	tt.Frame()
	if histRect, ok := tt.Find("Golang 并发模式精讲"); ok {
		hx, hy := histRect.X+histRect.W/2, histRect.Y+histRect.H/2
		tt.PressButton(2, hx, hy)
		tt.ReleaseButton(2, hx, hy)
		tt.Frame()
		if a.browser.activeID != nt.id || len(a.browser.tabs) != tabsBefore+1 {
			t.Fatalf("middle-click omnibox history row expected active=%d tabs=%d, got active=%d tabs=%d", nt.id, tabsBefore+1, a.browser.activeID, len(a.browser.tabs))
		}
		tabsBefore = len(a.browser.tabs)
	} else {
		t.Fatal("expected Golang 并发模式精讲 in omnibox recent history suggestions")
	}

	// Clicking a past search suggestion row executes browserOpenOmnibox in foreground.
	if err := tt.Click("golang 内存模型"); err != nil {
		t.Fatalf("click past search suggestion: %v", err)
	}
	tt.Frame()
	if nt.kind != browserTabMode || nt.customTitle != "golang 内存模型" {
		t.Fatalf("clicking search suggestion expected converted tab with title golang 内存模型, got kind=%v title=%q", nt.kind, nt.customTitle)
	}

	// Open a fresh New Tab with empty omnibox and verify Recent History cards support middle-click and right-click background open.
	nt2 := a.openNewBrowserTab()
	tabsBefore = len(a.browser.tabs)
	tt.Frame()

	recRect, ok := tt.Find("Golang 并发模式精讲")
	if !ok {
		t.Fatal("expected recent history card Golang 并发模式精讲 on New Tab Page")
	}
	rx, ry := recRect.X+recRect.W/2, recRect.Y+recRect.H/2

	// Middle-click spawns a background Bilibili tab while keeping New Tab active.
	tt.PressButton(2, rx, ry)
	tt.ReleaseButton(2, rx, ry)
	tt.Frame()

	if a.browser.activeID != nt2.id {
		t.Fatalf("middle-click recent card changed active tab to %d, want %d", a.browser.activeID, nt2.id)
	}
	if len(a.browser.tabs) != tabsBefore+1 {
		t.Fatalf("middle-click recent card expected %d tabs, got %d", tabsBefore+1, len(a.browser.tabs))
	}
	bgTab := a.browser.tabs[a.browserActiveIndex()+1]
	if bgTab.mode != modeBili || bgTab.customTitle != "Golang 并发模式精讲" || bgTab.lastActiveAt.IsZero() {
		t.Fatalf("unexpected background history tab: mode=%v title=%q lastActiveAt=%v", bgTab.mode, bgTab.customTitle, bgTab.lastActiveAt)
	}

	// Right-click menu offers 在后台新标签页打开 on Recent History cards.
	tt.RightClickAt(rx, ry)
	menu := tt.Menu()
	if !slices.Contains(menu, "在后台新标签页打开") {
		t.Fatalf("expected 在后台新标签页打开 in recent card context menu, got %v", menu)
	}
	if err := tt.ChooseMenuItem("在后台新标签页打开"); err != nil {
		t.Fatalf("ChooseMenuItem failed: %v", err)
	}
	tt.Frame()

	if a.browser.activeID != nt2.id || len(a.browser.tabs) != tabsBefore+2 {
		t.Fatalf("right-click background open expected %d tabs with active=%d, got tabs=%d active=%d", tabsBefore+2, nt2.id, len(a.browser.tabs), a.browser.activeID)
	}
}

func TestBrowserTabsMatchClipboardURL(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantCand string
		wantPlat string
		wantOK   bool
	}{
		{
			name:     "bili-bare-bv",
			raw:      "BV1xx411c7mD",
			wantCand: "BV1xx411c7mD",
			wantPlat: "哔哩哔哩",
			wantOK:   true,
		},
		{
			name:     "bili-lowercase-bv-in-copy",
			raw:      "强烈推荐看看 bv1xx411c7mD 太好看了",
			wantCand: "BV1xx411c7mD",
			wantPlat: "哔哩哔哩",
			wantOK:   true,
		},
		{
			name:     "bili-video-url",
			raw:      "https://www.bilibili.com/video/BV1xx411c7mD/?spm_id_from=333",
			wantCand: "https://www.bilibili.com/video/BV1xx411c7mD/?spm_id_from=333",
			wantPlat: "哔哩哔哩",
			wantOK:   true,
		},
		{
			name:     "bili-b23-short",
			raw:      "【测试】 https://b23.tv/abc1234",
			wantCand: "https://b23.tv/abc1234",
			wantPlat: "哔哩哔哩",
			wantOK:   true,
		},
		{
			name:     "bili-bare-host",
			raw:      "www.bilibili.com/video/BV1xx411c7mD",
			wantCand: "https://www.bilibili.com/video/BV1xx411c7mD",
			wantPlat: "哔哩哔哩",
			wantOK:   true,
		},
		{
			name:     "youtube-watch",
			raw:      "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantCand: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantPlat: "YouTube",
			wantOK:   true,
		},
		{
			name:     "youtube-short",
			raw:      "https://youtu.be/dQw4w9WgXcQ",
			wantCand: "https://youtu.be/dQw4w9WgXcQ",
			wantPlat: "YouTube",
			wantOK:   true,
		},
		{
			name:     "douyin-share-copy",
			raw:      "5.38 复制打开抖音，看看作品 https://v.douyin.com/iRNBho6u/ 03/11",
			wantCand: "https://v.douyin.com/iRNBho6u/",
			wantPlat: "抖音",
			wantOK:   true,
		},
		{
			name:     "iesdouyin",
			raw:      "https://www.iesdouyin.com/share/video/7300000000000000000/",
			wantCand: "https://www.iesdouyin.com/share/video/7300000000000000000/",
			wantPlat: "抖音",
			wantOK:   true,
		},
		{
			name:     "tiktok",
			raw:      "https://www.tiktok.com/@creator/video/7300000000000000000",
			wantCand: "https://www.tiktok.com/@creator/video/7300000000000000000",
			wantPlat: "TikTok",
			wantOK:   true,
		},
		{
			name:     "fanqie",
			raw:      "https://fanqienovel.com/page/7100000000000000000",
			wantCand: "https://fanqienovel.com/page/7100000000000000000",
			wantPlat: "番茄小说",
			wantOK:   true,
		},
		{
			name:     "hongguo",
			raw:      "https://hongguoduanju.com/detail?series_id=7601365416262257726",
			wantCand: "https://hongguoduanju.com/detail?series_id=7601365416262257726",
			wantPlat: "红果短剧",
			wantOK:   true,
		},
		{
			name:     "xiaohongshu",
			raw:      "https://www.xiaohongshu.com/explore/65a1b2c3d4e5",
			wantCand: "https://www.xiaohongshu.com/explore/65a1b2c3d4e5",
			wantPlat: "小红书",
			wantOK:   true,
		},
		{
			name:     "xhslink",
			raw:      "小红书笔记 http://xhslink.com/a/abc123",
			wantCand: "http://xhslink.com/a/abc123",
			wantPlat: "小红书",
			wantOK:   true,
		},
		{
			name:   "reject-empty",
			raw:    "   ",
			wantOK: false,
		},
		{
			name:   "reject-plain-text",
			raw:    "just some regular clipboard text without media links",
			wantOK: false,
		},
		{
			name:   "reject-unrelated-url",
			raw:    "https://github.com/egoist/mygo/issues/1",
			wantOK: false,
		},
		{
			name:   "reject-unrelated-url-with-bv-like-path",
			raw:    "https://example.com/BV1xx411c7mD",
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cand, plat, ok := browserMatchClipboardURL(tc.raw)
			if ok != tc.wantOK || cand != tc.wantCand || plat != tc.wantPlat {
				t.Fatalf("browserMatchClipboardURL(%q) = (%q, %q, %v), want (%q, %q, %v)",
					tc.raw, cand, plat, ok, tc.wantCand, tc.wantPlat, tc.wantOK)
			}
		})
	}
}

func TestBrowserTabsNewTabClipboardBannerRenderClickAndDismiss(t *testing.T) {
	origRead := browserReadClipboard
	t.Cleanup(func() {
		browserReadClipboard = origRead
		browserResetClipboardCache()
	})
	browserResetClipboardCache()

	clipText := "https://youtu.be/dQw4w9WgXcQ"
	readCount := 0
	browserReadClipboard = func() string {
		readCount++
		return clipText
	}

	a := newBrowserOpenTestApp(t)
	nt := a.openNewBrowserTab()

	tt := ui.NewTester(func(c *ui.Context) {
		testViewMu.Lock()
		defer testViewMu.Unlock()
		a.browserNewTabView(c)
	}, 1100, 760)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	// Clipboard should be cached rather than polled on every single frame.
	if readCount != 1 {
		t.Fatalf("expected clipboard to be read once across back-to-back frames, got %d", readCount)
	}
	if !tt.HasText("从剪贴板打开链接") || !tt.HasText("YouTube") {
		t.Fatal("expected clipboard banner with 从剪贴板打开链接 and YouTube platform badge")
	}

	// Middle-click on banner opens the link in a background tab without leaving New Tab.
	bannerRect, ok := tt.Find("从剪贴板打开链接")
	if !ok {
		t.Fatal("could not find 从剪贴板打开链接 banner")
	}
	bx, by := bannerRect.X+bannerRect.W/2, bannerRect.Y+bannerRect.H/2
	tt.PressButton(2, bx, by)
	tt.ReleaseButton(2, bx, by)
	tt.Frame()

	if a.browser.activeID != nt.id {
		t.Fatalf("middle-click clipboard banner changed active tab to %d, want %d", a.browser.activeID, nt.id)
	}
	if len(a.browser.tabs) != 3 {
		t.Fatalf("expected 3 tabs after middle-clicking clipboard banner, got %d", len(a.browser.tabs))
	}
	bgYT := a.browser.tabs[a.browserActiveIndex()+1]
	if bgYT.mode != modeYouTube || bgYT.customTitle != "dQw4w9WgXcQ" {
		t.Fatalf("unexpected background clipboard tab: mode=%v title=%q", bgYT.mode, bgYT.customTitle)
	}

	// Dismissing hides the banner for the dismissed link.
	if err := tt.Click("忽略剪贴板链接"); err != nil {
		t.Fatalf("click dismiss clipboard banner: %v", err)
	}
	tt.Frame()
	if tt.HasText("从剪贴板打开链接") {
		t.Fatal("expected clipboard banner to hide after dismiss")
	}

	// New link on clipboard re-shows the banner, and left-clicking opens it in foreground.
	clipText = "BV1xx411c7mD"
	browserClipCache.checkedAt = time.Time{} // force next poll
	tt.Frame()
	if !tt.HasText("从剪贴板打开链接") || !tt.HasText("哔哩哔哩") {
		t.Fatal("expected clipboard banner to reappear for new Bilibili BV link")
	}
	if err := tt.Click("从剪贴板打开链接"); err != nil {
		t.Fatalf("click clipboard banner open: %v", err)
	}
	tt.Frame()

	if nt.kind != browserTabMode || nt.mode != modeBili || nt.customTitle != "BV1xx411c7mD" {
		t.Fatalf("expected foreground open from clipboard banner to convert New Tab into Bili BV1xx411c7mD, got kind=%v mode=%v title=%q",
			nt.kind, nt.mode, nt.customTitle)
	}
}

func TestBrowserTabsBackgroundOpenersPreserveActiveStateAndSetLastActiveAt(t *testing.T) {
	a := newBrowserOpenTestApp(t)
	fixedNow := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return fixedNow }

	// Active Douyin tab with explicit page stack, theater=false, paused=false, query="keep-me".
	rootPage := stub("推荐", 2)
	a.pages = []*page{rootPage}
	a.query = "keep-me"
	a.theater = false
	a.paused = false
	a.ytTheater = true // verifies YouTube background open does not leak theater=true into foreground!
	fg := a.browserActiveTab()

	opened := []*browserTab{
		a.browserOpenBiliVideoTab(bili.Video{BVID: "BV1ab411c7mD", Title: "B站后台"}, true),
		a.browserOpenYTVideoTab(yt.Video{ID: "dQw4w9WgXcQ", Title: "YT后台"}, true),
		a.browserOpenDouyinVideoTab(modeDouyin, dy.Video{ID: "7309", Desc: "抖音后台"}, true),
		a.browserOpenHGSeriesTab(hg.Series{ID: "hg-9", Title: "红果后台"}, true),
		a.browserOpenFQBookTab(fq.BookSummary{SourceID: fq.BuiltinSourceID, BookID: "fq-9", Title: "番茄后台"}, true),
		a.browserOpenSearchTab(modeBili, "后台搜索", true),
	}
	if !a.browserOpenOmnibox("https://www.douyin.com/video/7300000000000000000", true) {
		t.Fatal("background omnibox douyin video returned false")
	}
	opened = append(opened, a.browser.tabs[a.browserActiveIndex()+1])

	for i, tab := range opened {
		if tab == nil {
			t.Fatalf("opened[%d] is nil", i)
		}
		if !tab.lastActiveAt.Equal(fixedNow) {
			t.Fatalf("opened[%d] (%q) lastActiveAt = %v, want %v", i, tab.customTitle, tab.lastActiveAt, fixedNow)
		}
	}

	if a.browser.activeID != fg.id || a.mode != modeDouyin {
		t.Fatalf("active tab disrupted: activeID=%d (want %d) mode=%v", a.browser.activeID, fg.id, a.mode)
	}
	if len(a.pages) != 1 || a.pages[0] != rootPage {
		t.Fatalf("foreground page stack disrupted: got %d pages", len(a.pages))
	}
	if a.theater {
		t.Fatal("background YouTube open leaked a.theater=true into active tab")
	}
	if a.paused {
		t.Fatal("background opener paused active tab")
	}
	if a.query != "keep-me" {
		t.Fatalf("background opener overwrote foreground query: got %q, want %q", a.query, "keep-me")
	}
}
