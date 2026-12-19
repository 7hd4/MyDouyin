package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
	"douyin/internal/dy"
	"douyin/internal/fq"
	"douyin/internal/hg"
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
