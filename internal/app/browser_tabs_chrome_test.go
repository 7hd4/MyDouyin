package app

import (
	"testing"
	"time"

	"douyin/internal/hub"
	"github.com/egoist/mygo/ui"
)

func newBrowserChromeTestApp() *app {
	a := &app{
		mode:  modeDouyin,
		pages: []*page{stub("推荐", 2)},
	}
	a.feed = a.pages[0]
	a.picks = stub("精选", 2)
	a.picks.grid = true
	a.home = &page{title: "引力场", grid: true}
	return a
}

func TestBrowserTabsChromeTopBarToggleAndNewTabLaunch(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.hub, _ = hub.OpenLog("")
	a.hub.Record(hub.Item{
		Source: hub.Bili,
		ID:     "BV1xx411c7mD",
		Title:  "测试最近观看视频",
		Author: "测试UP",
	})

	var lastInsetW, lastInsetH, lastRoomW, lastRoomH float32
	tt := ui.NewTester(func(c *ui.Context) {
		testViewMu.Lock()
		defer testViewMu.Unlock()
		a.view(c)
		lastInsetW, lastInsetH = a.browserChromeInset(c)
		lastRoomW, lastRoomH = a.roomSize(c)
	}, 1100, 760)
	tt.Frame()

	if a.browser.on {
		t.Fatal("browser mode should start disabled")
	}
	if lastInsetW != 0 || lastInsetH != 0 {
		t.Fatalf("classic mode inset = (%v, %v), want (0, 0)", lastInsetW, lastInsetH)
	}

	// 1. Click top-right toggle button to enable Browser Mode.
	if err := tt.Click("开启标签页模式"); err != nil {
		t.Fatalf("click enable browser mode: %v", err)
	}
	tt.Frame()

	if !a.browser.on || len(a.browser.tabs) != 1 {
		t.Fatalf("expected browser mode on with 1 tab, got on=%v tabs=%d", a.browser.on, len(a.browser.tabs))
	}
	if lastInsetW != 0 || lastInsetH != browserTopBarHeight {
		t.Fatalf("top bar inset = (%v, %v), want (0, %v)", lastInsetW, lastInsetH, browserTopBarHeight)
	}
	if lastRoomW != 1100 || lastRoomH != 760-browserTopBarHeight {
		t.Fatalf("top bar roomSize = (%v, %v), want (1100, %v)", lastRoomW, lastRoomH, 760-browserTopBarHeight)
	}
	plusRect, ok := tt.Find("新建标签页")
	if !ok {
		t.Fatal("expected '+' new tab button in top tab bar")
	}
	closeRect, ok := tt.Find("关闭标签页")
	if !ok {
		t.Fatal("expected '×' close tab button in top tab bar")
	}
	if diff := (plusRect.Y + plusRect.H/2) - (closeRect.Y + closeRect.H/2); diff < -0.1 || diff > 0.1 {
		t.Fatalf("close button center Y (%v) != plus button center Y (%v)", closeRect.Y+closeRect.H/2, plusRect.Y+plusRect.H/2)
	}

	// 2. Click '+' to open Omnibox New Tab Page.
	if err := tt.Click("新建标签页"); err != nil {
		t.Fatalf("click '+' new tab: %v", err)
	}
	tt.Frame()

	if !a.browserActiveIsNewTab() || len(a.browser.tabs) != 2 {
		t.Fatalf("expected active new tab with 2 tabs, got newTab=%v tabs=%d", a.browserActiveIsNewTab(), len(a.browser.tabs))
	}
	if !tt.HasText("快速启动") {
		t.Fatal("expected Quick Launch section on New Tab Page")
	}
	if !tt.HasText("最近观看与阅读") || !tt.HasText("测试最近观看视频") {
		t.Fatal("expected recent history strip with recorded hub item on New Tab Page")
	}

	// 3. Click Omnibox prefix chip to prefill target prefix.
	if err := tt.Click("B站 b:"); err != nil {
		t.Fatalf("click B站 b: chip: %v", err)
	}
	tt.Frame()
	if cur := a.browserActiveTab(); cur == nil || cur.omnibox != "b: " {
		t.Fatalf("omnibox after chip click = %q, want %q", cur.omnibox, "b: ")
	}

	// 4. Middle-click a platform card to open it in a background tab.
	ytRect, ok := tt.Find("MyYouTube")
	if !ok {
		t.Fatal("expected MyYouTube quick-launch card on New Tab Page")
	}
	tt.PressButton(2, ytRect.X+ytRect.W/2, ytRect.Y+ytRect.H/2)
	tt.ReleaseButton(2, ytRect.X+ytRect.W/2, ytRect.Y+ytRect.H/2)
	tt.Frame()

	if len(a.browser.tabs) != 3 {
		t.Fatalf("expected 3 tabs after middle-click background open, got %d", len(a.browser.tabs))
	}
	if !a.browserActiveIsNewTab() {
		t.Fatal("middle-clicking platform card should keep New Tab active")
	}

	// 5. Left-click MyBili quick-launch card to launch it in current tab.
	if err := tt.Click("MyBili"); err != nil {
		t.Fatalf("click MyBili card: %v", err)
	}
	tt.Frame()

	cur := a.browserActiveTab()
	if cur == nil || cur.kind != browserTabMode || cur.mode != modeBili || a.mode != modeBili {
		t.Fatalf("expected active tab in modeBili, got tab=%+v app.mode=%v", cur, a.mode)
	}

	// 6. Cmd+T opens New Tab, Cmd+W closes it, Cmd+Shift+T reopens closed mode tab.
	tt.Key(ui.Cmd, ui.KeyT)
	tt.Frame()
	if !a.browserActiveIsNewTab() || len(a.browser.tabs) != 4 {
		t.Fatalf("expected Cmd+T to open 4th tab as New Tab, got newTab=%v len=%d", a.browserActiveIsNewTab(), len(a.browser.tabs))
	}

	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if len(a.browser.tabs) != 3 || a.browserActiveIsNewTab() {
		t.Fatalf("expected Cmd+W to close New Tab, got len=%d newTab=%v", len(a.browser.tabs), a.browserActiveIsNewTab())
	}

	// Close the active mode tab and reopen with Cmd+Shift+T.
	closedMode := a.browserActiveTab().mode
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()
	if len(a.browser.tabs) != 2 || len(a.browser.closed) != 1 {
		t.Fatalf("expected 2 tabs and 1 closed after Cmd+W, got tabs=%d closed=%d", len(a.browser.tabs), len(a.browser.closed))
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyT)
	tt.Frame()
	if len(a.browser.tabs) != 3 || a.browserActiveTab().mode != closedMode {
		t.Fatalf("expected Cmd+Shift+T to reopen %v, got tabs=%d mode=%v", closedMode, len(a.browser.tabs), a.browserActiveTab().mode)
	}
}

func TestBrowserTabsChromeVerticalSidebarCollapseAndPeek(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.setBrowserMode(true)
	a.openModeBrowserTab(modeBili, false)

	var lastInsetW, lastInsetH, lastRoomW, lastRoomH float32
	tt := ui.NewTester(func(c *ui.Context) {
		testViewMu.Lock()
		defer testViewMu.Unlock()
		a.view(c)
		lastInsetW, lastInsetH = a.browserChromeInset(c)
		lastRoomW, lastRoomH = a.roomSize(c)
	}, 1100, 760)
	tt.Frame()

	// Switch from top horizontal bar to Arc-style left vertical sidebar.
	if err := tt.Click("切换左侧竖向标签栏"); err != nil {
		t.Fatalf("click switch to vertical sidebar: %v", err)
	}
	tt.Frame()

	if a.browserLayout() != browserTabsSide {
		t.Fatalf("layout = %q, want %q", a.browserLayout(), browserTabsSide)
	}
	if lastInsetW != browserSideBarWidth || lastInsetH != 0 {
		t.Fatalf("vertical sidebar inset = (%v, %v), want (%v, 0)", lastInsetW, lastInsetH, browserSideBarWidth)
	}
	if lastRoomW != 1100-browserSideBarWidth || lastRoomH != 760 {
		t.Fatalf("vertical sidebar roomSize = (%v, %v), want (%v, 760)", lastRoomW, lastRoomH, 1100-browserSideBarWidth)
	}
	if !tt.HasText("新建标签页 / 搜索") {
		t.Fatal("expected vertical sidebar omnibox action button")
	}

	// Collapse sidebar -> inset becomes zero, video gets full width, and a visible
	// expand button stays accessible so the user is never locked out.
	if err := tt.Click("收起侧边标签栏"); err != nil {
		t.Fatalf("click collapse sidebar: %v", err)
	}
	tt.Frame()

	if !a.browser.sideCollapsed {
		t.Fatal("expected sideCollapsed=true")
	}
	if lastInsetW != 0 || lastInsetH != 0 {
		t.Fatalf("collapsed sidebar inset = (%v, %v), want (0, 0)", lastInsetW, lastInsetH)
	}
	if lastRoomW != 1100 {
		t.Fatalf("collapsed roomW = %v, want 1100", lastRoomW)
	}
	if _, ok := tt.Find("展开侧边标签栏"); !ok {
		t.Fatal("expected visible 展开侧边标签栏 button while sidebar is collapsed")
	}

	// Hover left edge (below expand button) -> floating sidebar peeks over stage.
	tt.Move(4, 240)
	tt.Frame()
	if !a.browser.sidePeek {
		t.Fatal("expected left-edge hover to trigger sidePeek")
	}
	if !tt.HasText("新建标签页 / 搜索") {
		t.Fatal("expected floating sidebar content while peeking")
	}

	// Move pointer away and advance past linger -> floating sidebar hides.
	tt.Move(600, 240)
	tt.Frame()
	tt.Advance(browserEdgePeekLinger + 40*time.Millisecond)
	tt.Frame()
	if a.browser.sidePeek {
		t.Fatal("expected sidePeek to close after linger timeout")
	}

	// Clicking the visible expand button permanently restores the docked sidebar.
	if err := tt.Click("展开侧边标签栏"); err != nil {
		t.Fatalf("click expand sidebar button: %v", err)
	}
	tt.Frame()
	if a.browser.sideCollapsed || lastInsetW != browserSideBarWidth {
		t.Fatalf("after clicking expand: collapsed=%v insetW=%v, want false/%v", a.browser.sideCollapsed, lastInsetW, browserSideBarWidth)
	}

	// Cmd+\ toggles vertical sidebar collapse and expand cleanly.
	tt.Key(ui.Cmd, ui.KeyBackslash)
	tt.Frame()
	if !a.browser.sideCollapsed || lastInsetW != 0 {
		t.Fatalf("Cmd+\\ collapse failed: collapsed=%v insetW=%v", a.browser.sideCollapsed, lastInsetW)
	}
	tt.Key(ui.Cmd, ui.KeyBackslash)
	tt.Frame()
	if a.browser.sideCollapsed || lastInsetW != browserSideBarWidth {
		t.Fatalf("Cmd+\\ expand failed: collapsed=%v insetW=%v", a.browser.sideCollapsed, lastInsetW)
	}

	// Starting video playback must NOT auto-collapse the sidebar behind the user's back.
	a.activateBrowserTab(a.browser.tabs[0].id) // switch back to Douyin tab
	ready(t, a.pages[0].list[0])
	a.paused = false
	tt.Frame()

	if lastInsetW != browserSideBarWidth {
		t.Fatalf("playing video auto-hid sidebar: insetW = %v, want %v", lastInsetW, browserSideBarWidth)
	}
	if a.browser.sideCollapsed {
		t.Fatal("playing video must not flip sideCollapsed")
	}
}

func TestBrowserTabsChromeShortcutsContextMenuAndMiddleClickClose(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.setBrowserMode(true)
	t1 := a.browser.tabs[0]
	t2 := a.openModeBrowserTab(modeBili, true)
	t3 := a.openModeBrowserTab(modeYouTube, true)

	tt := newTester(a)
	tt.Frame()

	// Background tabs insert immediately after active tab t1: order is [t1, t3, t2].
	// Cmd+Shift+] and Cmd+Shift+[ cycle tabs without modifying seeThrough.
	a.seeThrough = 0
	tt.Key(ui.Cmd|ui.Shift, ui.KeyBracketRight)
	tt.Frame()
	if a.browser.activeID != t3.id {
		t.Fatalf("Cmd+Shift+] activeID = %d, want %d", a.browser.activeID, t3.id)
	}
	if a.seeThrough != 0 {
		t.Fatalf("Cmd+Shift+] modified seeThrough to %v while browser mode is on", a.seeThrough)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyBracketLeft)
	tt.Frame()
	if a.browser.activeID != t1.id {
		t.Fatalf("Cmd+Shift+[ activeID = %d, want %d", a.browser.activeID, t1.id)
	}

	// Cmd+9 jumps to rightmost tab (t2), Cmd+1 jumps to first tab (t1).
	tt.Key(ui.Cmd, ui.Key9)
	tt.Frame()
	if a.browser.activeID != t2.id {
		t.Fatalf("Cmd+9 activeID = %d, want %d", a.browser.activeID, t2.id)
	}
	tt.Key(ui.Cmd, ui.Key1)
	tt.Frame()
	if a.browser.activeID != t1.id {
		t.Fatalf("Cmd+1 activeID = %d, want %d", a.browser.activeID, t1.id)
	}

	// Cmd+L opens New Tab with focused Omnibox.
	tt.Key(ui.Cmd, ui.KeyL)
	tt.Frame()
	if !a.browserActiveIsNewTab() {
		t.Fatal("Cmd+L from mode tab should open New Tab")
	}
	if !tt.Focused("地址与搜索栏") {
		t.Fatal("Cmd+L should focus the Omnibox")
	}
	// Close the New Tab so we have [t1, t2, t3] again.
	tt.Key(ui.Cmd, ui.KeyW)
	tt.Frame()

	// Right-click tab t1 and pin it via ContextMenu.
	t1Title := a.browserTabTitle(t1)
	if err := tt.RightClick(t1Title); err != nil {
		t.Fatalf("right-click t1 tab (%q): %v", t1Title, err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("固定标签页"); err != nil {
		t.Fatalf("choose 固定标签页: %v", err)
	}
	tt.Frame()
	if !t1.pinned {
		t.Fatal("expected t1 to be pinned via context menu")
	}

	// Middle-click unpinned tab t2 (MyBili) closes it without starting autoScroll.
	t2Title := a.browserTabTitle(t2)
	biliRect, ok := tt.Find(t2Title)
	if !ok {
		t.Fatalf("expected t2 tab (%q) in top bar", t2Title)
	}
	tt.PressButton(2, biliRect.X+biliRect.W/2, biliRect.Y+biliRect.H/2)
	tt.ReleaseButton(2, biliRect.X+biliRect.W/2, biliRect.Y+biliRect.H/2)
	tt.Frame()

	if len(a.browser.tabs) != 2 {
		t.Fatalf("expected 2 tabs after middle-click close, got %d", len(a.browser.tabs))
	}
	if a.autoScroll.on() {
		t.Fatal("middle-clicking tab should not activate autoScroll")
	}

	// Cmd+Shift+B toggles Browser Mode off and back on.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tt.Frame()
	if a.browser.on {
		t.Fatal("expected Cmd+Shift+B to disable Browser Mode")
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyB)
	tt.Frame()
	if !a.browser.on {
		t.Fatal("expected second Cmd+Shift+B to re-enable Browser Mode")
	}
}

func TestBrowserTabsChromeSettingsPanelControls(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.openSettings(settingsLook)

	tt := newTester(a)
	tt.Frame()

	clickScrolled(t, tt, "启用浏览器标签页模式开关")
	tt.Frame()
	if !a.browser.on {
		t.Fatal("expected settings switch to enable browser mode")
	}

	clickScrolled(t, tt, "左侧竖向标签栏")
	tt.Frame()
	if a.browserLayout() != browserTabsSide {
		t.Fatalf("layout = %q, want %q", a.browserLayout(), browserTabsSide)
	}

	clickScrolled(t, tt, "收起左侧竖向标签栏开关")
	tt.Frame()
	if !a.browser.sideCollapsed {
		t.Fatal("expected settings switch to enable sideCollapsed")
	}
}

func TestBrowserTabsSwitchFromNonShortToDouyinAndCloseNonLastTab(t *testing.T) {
	a := newBrowserChromeTestApp()
	// Start on a non-short-video mode (matches user starting in Hongguo/Bili).
	a.mode = modeHongguo
	a.ensureHG()
	a.setBrowserMode(true)
	tHG := a.browser.tabs[0]
	tDY := a.openModeBrowserTab(modeDouyin, true)
	tBili := a.openModeBrowserTab(modeBili, true)
	// Order is [tHG (active), tBili, tDY].

	tt := newTester(a)
	tt.Frame()

	// Clicking the Douyin tab in the top bar switches from modeHongguo (p == nil)
	// to modeDouyin before content() runs in the same frame; must not nil-panic.
	dyTitle := a.browserTabTitle(tDY)
	if err := tt.Click(dyTitle); err != nil {
		t.Fatalf("click Douyin tab (%q): %v", dyTitle, err)
	}
	tt.Frame()
	if a.browser.activeID != tDY.id || a.mode != modeDouyin {
		t.Fatalf("after clicking Douyin tab: active=%d mode=%v, want %d/%v", a.browser.activeID, a.mode, tDY.id, modeDouyin)
	}

	// Switch back to Hongguo, then middle-click the FIRST tab (tHG) while 3 tabs
	// exist: mutating a.browser.tabs mid-loop must not panic with index out of range.
	hgTitle := a.browserTabTitle(tHG)
	if err := tt.Click(hgTitle); err != nil {
		t.Fatalf("click Hongguo tab (%q): %v", hgTitle, err)
	}
	tt.Frame()
	if a.browser.activeID != tHG.id || a.mode != modeHongguo {
		t.Fatalf("after clicking Hongguo tab: active=%d mode=%v", a.browser.activeID, a.mode)
	}

	// Closing the middle tab (tBili) via close button while another tab follows it
	// also shrinks a.browser.tabs mid-loop; must not panic in either layout.
	biliTitle := a.browserTabTitle(tBili)
	biliRect, ok := tt.Find(biliTitle)
	if !ok {
		t.Fatalf("expected Bili tab (%q) in top bar", biliTitle)
	}
	tt.PressButton(2, biliRect.X+biliRect.W/2, biliRect.Y+biliRect.H/2)
	tt.ReleaseButton(2, biliRect.X+biliRect.W/2, biliRect.Y+biliRect.H/2)
	tt.Frame()
	if len(a.browser.tabs) != 2 {
		t.Fatalf("after middle-closing middle tab: len=%d, want 2", len(a.browser.tabs))
	}

	// Now close active tHG (index 0) while tDY (index 1) is next: activates Douyin
	// from modeHongguo in the same frame AND shrinks tabs mid-loop.
	hgRect, ok := tt.Find(hgTitle)
	if !ok {
		t.Fatalf("expected Hongguo tab (%q) in top bar", hgTitle)
	}
	tt.PressButton(2, hgRect.X+hgRect.W/2, hgRect.Y+hgRect.H/2)
	tt.ReleaseButton(2, hgRect.X+hgRect.W/2, hgRect.Y+hgRect.H/2)
	tt.Frame()
	if a.browser.activeID != tDY.id || a.mode != modeDouyin {
		t.Fatalf("after closing Hongguo tab: active=%d mode=%v, want %d/%v", a.browser.activeID, a.mode, tDY.id, modeDouyin)
	}

	// Repeat close-non-last-tab and non-short -> Douyin switch in vertical sidebar.
	a.setBrowserTabLayout(browserTabsSide)
	tHG2 := a.openModeBrowserTab(modeHongguo, false)
	_ = a.openModeBrowserTab(modeYouTube, true)
	tt.Frame()
	if err := tt.Click(a.browserTabTitle(tDY)); err != nil {
		t.Fatalf("sidebar click Douyin tab: %v", err)
	}
	tt.Frame()
	if a.browser.activeID != tDY.id || a.mode != modeDouyin {
		t.Fatalf("sidebar switch to Douyin failed: active=%d mode=%v", a.browser.activeID, a.mode)
	}
	// Middle-close tHG2 (not the last tab in sidebar).
	hg2Rect, ok := tt.Find(a.browserTabTitle(tHG2))
	if !ok {
		t.Fatalf("expected tHG2 in sidebar")
	}
	tt.PressButton(2, hg2Rect.X+hg2Rect.W/2, hg2Rect.Y+hg2Rect.H/2)
	tt.ReleaseButton(2, hg2Rect.X+hg2Rect.W/2, hg2Rect.Y+hg2Rect.H/2)
	tt.Frame()
	if len(a.browser.tabs) != 2 {
		t.Fatalf("sidebar after middle-close: len=%d, want 2", len(a.browser.tabs))
	}
}

func TestBrowserTabsHongguoPlusNewTabLaunchDouyinAndCloseFirstViaButton(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.mode = modeHongguo
	a.ensureHG()
	a.setBrowserMode(true)
	tHG := a.browser.tabs[0]

	tt := newTester(a)
	tt.Frame()

	// Click '+' to add a new tab while on Hongguo.
	if err := tt.Click("新建标签页"); err != nil {
		t.Fatalf("click + new tab: %v", err)
	}
	tt.Frame()
	if !a.browserActiveIsNewTab() || len(a.browser.tabs) != 2 {
		t.Fatalf("after +: activeIsNew=%v len=%d", a.browserActiveIsNewTab(), len(a.browser.tabs))
	}

	// Launch Douyin inside the new tab via its quick-launch card.
	if err := tt.Click(a.modeTitle(modeDouyin)); err != nil {
		t.Fatalf("click %s card on new tab: %v", a.modeTitle(modeDouyin), err)
	}
	tt.Frame()
	tDY := a.browserActiveTab()
	if tDY == nil || tDY.mode != modeDouyin || a.mode != modeDouyin {
		t.Fatalf("after clicking 抖音 card: tab=%+v mode=%v", tDY, a.mode)
	}

	// Switch back to Hongguo tab, then click '+' again, then switch directly to Douyin tab.
	if err := tt.Click(a.browserTabTitle(tHG)); err != nil {
		t.Fatalf("click Hongguo tab: %v", err)
	}
	tt.Frame()
	if err := tt.Click("新建标签页"); err != nil {
		t.Fatalf("click + second new tab: %v", err)
	}
	tt.Frame()
	if len(a.browser.tabs) != 3 {
		t.Fatalf("expected 3 tabs, got %d", len(a.browser.tabs))
	}
	if err := tt.Click(a.browserTabTitle(tDY)); err != nil {
		t.Fatalf("click Douyin tab from New Tab (a.mode=%v): %v", a.mode, err)
	}
	tt.Frame()
	if a.browser.activeID != tDY.id || a.mode != modeDouyin {
		t.Fatalf("expected active Douyin tab, got id=%d mode=%v", a.browser.activeID, a.mode)
	}

	// Click the first tab's '×' close button directly while 2 more tabs follow it.
	closeRect, ok := tt.Find("关闭标签页")
	if !ok {
		t.Fatal("expected 关闭标签页 button in top bar")
	}
	tt.ClickAt(closeRect.X+closeRect.W/2, closeRect.Y+closeRect.H/2)
	tt.Frame()
	if len(a.browser.tabs) != 2 {
		t.Fatalf("expected 2 tabs after clicking first × button, got %d", len(a.browser.tabs))
	}
}

func TestBrowserTabsOmniboxFromNewTabIsolatesSiblingSession(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.mode = modeBili
	a.ensureBili()
	a.setBrowserMode(true)
	t1 := a.browser.tabs[0]
	b1 := a.bili
	if b1 == nil {
		t.Fatal("expected initial bili instance")
	}

	a.openNewBrowserTab()
	if !a.browserOpenOmnibox("b: golang", false) {
		t.Fatal("expected omnibox b: prefix to succeed")
	}
	t2 := a.browserActiveTab()
	if t2 == nil || t2.id == t1.id || t2.kind != browserTabMode || t2.mode != modeBili {
		t.Fatalf("unexpected active tab after omnibox: %+v", t2)
	}
	if t2.bili == nil || t2.bili == b1 || t1.bili != b1 {
		t.Fatalf("expected isolated bili session for new tab: t1.bili=%p t2.bili=%p b1=%p", t1.bili, t2.bili, b1)
	}
}

func TestBrowserTabsTopBarAlignmentAndSleepingTooltip(t *testing.T) {
	a := newBrowserChromeTestApp()
	a.setBrowserMode(true)
	t2 := a.openModeBrowserTab(modeBili, true)
	t2.muted = true
	t2.sleeping = true

	tt := newTester(a)
	tt.Frame()

	wantY := float32(24.0)
	for _, label := range []string{"全部标签页", "取消静音标签页", "关闭标签页", "新建标签页", "切换左侧竖向标签栏", "退出标签页模式"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("expected top bar control %q", label)
		}
		midY := r.Y + r.H/2
		if diff := midY - wantY; diff < -0.1 || diff > 0.1 {
			t.Fatalf("top bar control %q center Y = %v, want %v (rect=%+v)", label, midY, wantY, r)
		}
	}

	if got := a.browserTabTooltip(t2, "MyBili"); got != "MyBili (休眠)" {
		t.Fatalf("sleeping tab tooltip = %q, want %q", got, "MyBili (休眠)")
	}
}
