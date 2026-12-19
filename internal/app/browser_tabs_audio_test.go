package app

import (
	"testing"
	"time"

	"douyin/internal/bili"
	"douyin/internal/dy"
	"douyin/internal/fq"
	"douyin/internal/hg"
	livepkg "douyin/internal/live"
	"douyin/internal/rr"
	"douyin/internal/tvbox"
	"douyin/internal/xm"
	"douyin/internal/yt"
)

func TestBrowserTabsSimultaneousPlaybackAndVisualDetach(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	baseNow := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return baseNow }
	a.volume = 0.75
	a.setBrowserMode(true)

	// Mount a Live tab with an active room and verify switching away detaches ONLY visuals
	// without setting modeSuspended or closing the cell's player.
	liveTab := a.openModeBrowserTab(modeLive, false)
	liveFP := &fakeHGVideoPlayer{playing: true}
	cell := newLiveCell(0)
	cell.platform = livepkg.PlatformBili
	cell.roomID = "10086"
	cell.title = "测试直播间"
	cell.coverURL = "https://example.com/live.jpg"
	cell.volume = 1.0
	cell.pl.vp = liveFP
	liveTab.ml.cells[0] = cell
	liveTab.ml.focusedSlot = 0
	liveTab.ml.modeSuspended = false
	a.web.layout = true
	a.ttWeb.layout = true

	// Open a Bilibili tab and verify liveTab keeps playing in the background.
	biliTab := a.openModeBrowserTab(modeBili, false)
	if liveFP.closed {
		t.Fatal("switching away from Live tab must not close its player")
	}
	if liveTab.ml.modeSuspended {
		t.Fatal("switching away from Live tab must not set modeSuspended=true")
	}
	if a.web.layout || a.ttWeb.layout {
		t.Fatal("switching tabs must hide web/ttWeb layout overlays")
	}
	if !a.browserTabPlaying(liveTab) {
		t.Fatal("expected background Live tab to report playing=true")
	}

	// Start Bili playback and switch back to Live: Bili keeps playing, Live does not re-suspend.
	biliFP := &fakeHGVideoPlayer{playing: true, pos: 30 * time.Second, dur: 180 * time.Second}
	biliTab.bili.player = &biliPlayer{
		video: bili.Video{BVID: "BV1LIVE", Title: "后台B站", Cover: "https://example.com/bili.jpg"},
		pl:    players{vp: biliFP},
	}
	biliTab.bili.stack = []*biliPage{{kind: biliPagePlayer, video: biliTab.bili.player.video}}

	a.activateBrowserTab(liveTab.id)
	if biliFP.closed || !a.browserTabPlaying(biliTab) {
		t.Fatal("expected Bili tab to keep playing in background after switching back to Live")
	}
	if liveTab.ml.modeSuspended || liveFP.closed {
		t.Fatal("expected returning to live Live tab to keep its player running")
	}
	if a.ml != liveTab.ml {
		t.Fatal("expected liveTab.ml mounted as active")
	}
}

func TestBrowserTabsAutoPipHandoff(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	a.setBrowserMode(true)
	a.browser.autoPip = true

	b1 := a.openModeBrowserTab(modeBili, false)
	biliFP := &fakeHGVideoPlayer{playing: true, pos: 10 * time.Second, dur: 100 * time.Second}
	b1.bili.player = &biliPlayer{
		video: bili.Video{BVID: "BV1PIP", Title: "AutoPiP Video"},
		pl:    players{vp: biliFP},
	}
	b1.bili.stack = []*biliPage{{kind: biliPagePlayer, video: b1.bili.player.video}}

	// Leaving actively playing Bilibili tab triggers Auto-PiP and records autoPipTabID.
	y1 := a.openModeBrowserTab(modeYouTube, false)
	if !a.pipOn || a.browser.autoPipTabID != b1.id {
		t.Fatalf("expected auto-PiP enabled for b1: pipOn=%v autoPipTabID=%d want=%d", a.pipOn, a.browser.autoPipTabID, b1.id)
	}
	if biliFP.closed {
		t.Fatal("auto-PiP handoff must keep b1's player alive")
	}

	// Returning to b1 automatically closes PiP and clears autoPipTabID.
	a.activateBrowserTab(b1.id)
	if a.pipOn || a.browser.autoPipTabID != 0 {
		t.Fatalf("expected returning to autoPipTabID to close PiP: pipOn=%v autoPipTabID=%d", a.pipOn, a.browser.autoPipTabID)
	}

	// Trigger again, then sleep b1 -> PiP closes cleanly.
	a.activateBrowserTab(y1.id)
	if !a.pipOn || a.browser.autoPipTabID != b1.id {
		t.Fatalf("expected auto-PiP re-triggered: pipOn=%v autoPipTabID=%d", a.pipOn, a.browser.autoPipTabID)
	}
	a.sleepBrowserTab(b1.id)
	if a.pipOn || a.browser.autoPipTabID != 0 {
		t.Fatalf("expected sleeping autoPip tab to close PiP: pipOn=%v autoPipTabID=%d", a.pipOn, a.browser.autoPipTabID)
	}
}

func TestBrowserTabsIndependentVolumeAndMuteAllModes(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	a.volume = 1.5
	a.volumeBoost = true
	a.muted = false
	a.setBrowserMode(true)

	dyTab := a.browser.tabs[0]
	dyFP := &fakeHGVideoPlayer{playing: true}
	a.feed.list = []*slot{{v: dy.Video{ID: "dy1"}, players: players{vp: dyFP}}}
	a.feed.idx = 0
	a.pages = []*page{a.feed}

	bTab := a.openModeBrowserTab(modeBili, false)
	bFP := &fakeHGVideoPlayer{playing: true}
	bTab.bili.player = &biliPlayer{video: bili.Video{BVID: "BV_VOL"}, pl: players{vp: bFP}}

	yTab := a.openModeBrowserTab(modeYouTube, false)
	yFP := &fakeHGVideoPlayer{playing: true}
	yTab.yt.player = &ytPlayer{video: yt.Video{ID: "YT_VOL"}, pl: players{vp: yFP}}

	// Apply volumes to all tabs: all receive boost gain 1.5 unmuted.
	a.browserApplyAllBackgroundVolumes()
	for name, fp := range map[string]*fakeHGVideoPlayer{"dy": dyFP, "bili": bFP, "yt": yFP} {
		if fp.muted || fp.volume != 1.5 {
			t.Fatalf("%s expected muted=false vol=1.5, got muted=%v vol=%v", name, fp.muted, fp.volume)
		}
	}

	// Mute only bTab (background tab): only bFP is muted; active tab stays yTab; global a.muted stays false.
	a.toggleMuteBrowserTab(bTab.id)
	if a.browser.activeID != yTab.id || a.muted {
		t.Fatalf("muting background tab corrupted active/global state: active=%d a.muted=%v", a.browser.activeID, a.muted)
	}
	if !bFP.muted || bFP.volume != 0 {
		t.Fatalf("bTab expected muted=true vol=0, got muted=%v vol=%v", bFP.muted, bFP.volume)
	}
	if yFP.muted || yFP.volume != 1.5 || dyFP.muted || dyFP.volume != 1.5 {
		t.Fatal("muting bTab must not affect sibling tabs")
	}

	// muteOtherBrowserTabs(yTab.id) mutes dyTab and bTab while keeping yTab unmuted.
	a.muteOtherBrowserTabs(yTab.id)
	if !dyTab.muted || !dyFP.muted || dyFP.volume != 0 {
		t.Fatalf("expected dyTab muted by muteOtherBrowserTabs: tab=%v fpMuted=%v fpVol=%v", dyTab.muted, dyFP.muted, dyFP.volume)
	}
	if yTab.muted || yFP.muted || yFP.volume != 1.5 {
		t.Fatalf("expected yTab to remain unmuted: tab=%v fpMuted=%v fpVol=%v", yTab.muted, yFP.muted, yFP.volume)
	}

	// Global mute silences yTab too without flipping yTab.muted.
	a.globalMute = true
	a.browserApplyAllBackgroundVolumes()
	if yTab.muted || !yFP.muted || yFP.volume != 0 {
		t.Fatalf("expected globalMute to silence yFP while keeping yTab.muted=false: tab=%v fpMuted=%v fpVol=%v", yTab.muted, yFP.muted, yFP.volume)
	}
}

func TestBrowserTabsBackgroundTickAndIdleAutoSleep(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	now := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	a.setBrowserMode(true)
	a.browser.sleepMinutes = 5

	idleTab := a.openModeBrowserTab(modeBili, false)
	idleFP := &fakeHGVideoPlayer{playing: false, pos: 12 * time.Second, dur: 60 * time.Second}
	idleTab.bili.player = &biliPlayer{
		video:  bili.Video{BVID: "BV_IDLE"},
		paused: true,
		pl:     players{vp: idleFP},
	}

	playingTab := a.openModeBrowserTab(modeYouTube, false)
	playFP := &fakeHGVideoPlayer{playing: true, pos: 20 * time.Second, dur: 120 * time.Second}
	playingTab.yt.player = &ytPlayer{
		video: yt.Video{ID: "YT_PLAY"},
		pl:    players{vp: playFP},
	}

	pinnedTab := a.openModeBrowserTab(modeHongguo, false)
	pinnedFP := &fakeHGVideoPlayer{playing: false, pos: 5 * time.Second, dur: 60 * time.Second}
	pinnedTab.hg.player = &hgPlayer{
		series: hg.Series{ID: "hg1", Title: "置顶短剧"},
		paused: true,
		pl:     players{vp: pinnedFP},
	}
	a.togglePinBrowserTab(pinnedTab.id)

	// Switch to a fourth active tab so idleTab, playingTab, and pinnedTab are all background.
	activeTab := a.openNewBrowserTab()

	// Refusing to sleep active tab or New Tab.
	a.sleepBrowserTab(activeTab.id)
	if activeTab.sleeping {
		t.Fatal("active/New Tab must not sleep")
	}

	// First tick at +1m: not idle long enough yet.
	now = now.Add(1 * time.Minute)
	a.browserTickBackgroundTabs(now)
	if idleTab.sleeping || playingTab.sleeping || pinnedTab.sleeping {
		t.Fatal("no tab should auto-sleep before sleepMinutes elapses")
	}

	// Throttled tick at +1m + 100ms (< 250ms): ignored.
	lastTick := a.browser.lastBgTick
	a.browserTickBackgroundTabs(now.Add(100 * time.Millisecond))
	if !a.browser.lastBgTick.Equal(lastTick) {
		t.Fatal("expected browserTickBackgroundTabs to throttle within browserBgTickInterval")
	}

	// Tick at +6m (>= 5m): ONLY idleTab sleeps; playingTab and pinnedTab stay awake!
	now = now.Add(5 * time.Minute)
	a.browserTickBackgroundTabs(now)
	if !idleTab.sleeping || !idleFP.closed || idleTab.bili.player.pl.vp != nil {
		t.Fatalf("expected idle paused background tab to auto-sleep: sleeping=%v closed=%v", idleTab.sleeping, idleFP.closed)
	}
	if idleTab.bili.player.resume != 12*time.Second {
		t.Fatalf("expected auto-slept tab resume=12s, got %v", idleTab.bili.player.resume)
	}
	if playingTab.sleeping || playFP.closed {
		t.Fatal("actively playing background tab must NOT auto-sleep")
	}
	if pinnedTab.sleeping || pinnedFP.closed {
		t.Fatal("pinned background tab must NOT auto-sleep")
	}

	// Waking idleTab (explicit wakeBrowserTab or activating it) clears sleeping.
	a.wakeBrowserTab(idleTab.id)
	if idleTab.sleeping {
		t.Fatal("expected wakeBrowserTab to clear sleeping flag")
	}
	a.sleepBrowserTab(idleTab.id)
	if !idleTab.sleeping {
		t.Fatal("expected sleepBrowserTab to sleep idleTab again")
	}
	a.activateBrowserTab(idleTab.id)
	if idleTab.sleeping || a.browser.activeID != idleTab.id {
		t.Fatalf("expected activating sleeping tab to wake it: sleeping=%v active=%d", idleTab.sleeping, a.browser.activeID)
	}
}

func TestBrowserTabsPreviewSnapshotAcrossModes(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	a.setBrowserMode(true)

	bTab := a.openModeBrowserTab(modeBili, false)
	bTab.bili.player = &biliPlayer{
		video: bili.Video{BVID: "BV_PREV", Title: "预览测试", Cover: "https://example.com/b.jpg"},
		pl:    players{vp: &fakeHGVideoPlayer{playing: true, pos: 33 * time.Second, dur: 120 * time.Second}},
	}
	bTab.bili.stack = []*biliPage{{kind: biliPagePlayer, video: bTab.bili.player.video}}

	info := a.browserTabPreview(bTab)
	if info.title != "预览测试" || !info.playing || info.status != tl("播放中") {
		t.Fatalf("unexpected playing preview: %+v", info)
	}
	if !info.hasProg || info.at != 33*time.Second || info.dur != 120*time.Second {
		t.Fatalf("unexpected preview progress: %+v", info)
	}
	if info.coverURL != "https://example.com/b.jpg" || info.coverImg != bTab.bili.img {
		t.Fatalf("unexpected preview cover: url=%q img=%v", info.coverURL, info.coverImg)
	}

	// Muted status takes precedence over playing.
	a.toggleMuteBrowserTab(bTab.id)
	if info := a.browserTabPreview(bTab); info.status != tl("已静音") || !info.muted {
		t.Fatalf("expected muted preview status, got %+v", info)
	}
	a.toggleMuteBrowserTab(bTab.id)

	// Paused status when player is paused.
	bTab.bili.player.paused = true
	if info := a.browserTabPreview(bTab); info.status != tl("暂停") || info.playing {
		t.Fatalf("expected paused preview status, got %+v", info)
	}

	// Sleeping status when tab sleeps.
	_ = a.openNewBrowserTab()
	a.sleepBrowserTab(bTab.id)
	if info := a.browserTabPreview(bTab); info.status != tl("已休眠") || !info.sleeping {
		t.Fatalf("expected sleeping preview status, got %+v", info)
	}

	// Also verify preview cover & progress for Ximalaya, Fanqie, Renren, TVBox.
	xmTab := &browserTab{
		id: 501, kind: browserTabMode, mode: modeXimalaya,
		xm: &xmApp{
			player: xmPlayerState{
				active:  true,
				paused:  true,
				lastPos: 45 * time.Second,
				lastDur: 300 * time.Second,
				track:   xm.Track{Title: "有声书", CoverURL: "https://example.com/xm.jpg"},
			},
		},
	}
	xmInfo := a.browserTabPreview(xmTab)
	if xmInfo.coverURL != "https://example.com/xm.jpg" || !xmInfo.hasProg || xmInfo.status != tl("暂停") {
		t.Fatalf("unexpected xm preview: %+v", xmInfo)
	}

	fqTab := &browserTab{
		id: 502, kind: browserTabMode, mode: modeFanqie,
		fq: &fqApp{
			stack: []*fqPage{{kind: fqPageDetail, detail: &fqDetailState{summary: fq.BookSummary{Title: "小说", CoverURL: "https://example.com/fq.jpg"}}}},
		},
	}
	if fqInfo := a.browserTabPreview(fqTab); fqInfo.coverURL != "https://example.com/fq.jpg" {
		t.Fatalf("unexpected fq preview cover: %+v", fqInfo)
	}

	rrTab := &browserTab{
		id: 503, kind: browserTabMode, mode: modeRenren,
		rr: &rrApp{player: &rrPlayer{drama: rr.Drama{Title: "美剧", CoverURL: "https://example.com/rr.jpg"}, paused: true}},
	}
	if rrInfo := a.browserTabPreview(rrTab); rrInfo.coverURL != "https://example.com/rr.jpg" || rrInfo.status != tl("暂停") {
		t.Fatalf("unexpected rr preview: %+v", rrInfo)
	}

	tvTab := &browserTab{
		id: 504, kind: browserTabMode, mode: modeTVBox,
		tv: &tvApp{player: &tvPlayer{vod: tvbox.Vod{Title: "电影", CoverURL: "https://example.com/tv.jpg"}, paused: true}},
	}
	if tvInfo := a.browserTabPreview(tvTab); tvInfo.coverURL != "https://example.com/tv.jpg" || tvInfo.status != tl("暂停") {
		t.Fatalf("unexpected tv preview: %+v", tvInfo)
	}
}

func TestBrowserTabsGroupsCRUD(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	a.volume = 0.8
	a.setBrowserMode(true)
	t1 := a.browser.tabs[0]
	t2 := a.openModeBrowserTab(modeBili, false)
	t3 := a.openModeBrowserTab(modeYouTube, false)

	// Pin t2 first; adding t2 to a group must unpin it cleanly.
	a.togglePinBrowserTab(t2.id)
	if !t2.pinned {
		t.Fatal("expected t2 pinned")
	}

	g1 := a.createBrowserTabGroup("", "", t2.id)
	if g1 == nil || g1.id == 0 || g1.name != tl("新分组") || g1.colorHex != browserGroupColorPresets[0].hex {
		t.Fatalf("unexpected default group: %+v", g1)
	}
	if t2.pinned || t2.groupID != g1.id {
		t.Fatalf("expected t2 unpinned and attached to g1: pinned=%v groupID=%d", t2.pinned, t2.groupID)
	}
	if a.browserGroupByID(g1.id) != g1 {
		t.Fatal("browserGroupByID did not find g1")
	}

	a.setBrowserTabGroup(t3.id, g1.id)
	if t3.groupID != g1.id {
		t.Fatalf("expected t3 in g1, got %d", t3.groupID)
	}

	a.renameBrowserTabGroup(g1.id, "学习资料")
	a.recolorBrowserTabGroup(g1.id, "#22c55e")
	a.toggleBrowserTabGroupCollapsed(g1.id)
	if g1.name != "学习资料" || g1.colorHex != "#22c55e" || !g1.collapsed {
		t.Fatalf("group mutations failed: %+v", g1)
	}

	// Mute whole group applies directly to member players.
	bFP := &fakeHGVideoPlayer{playing: true, volume: 0.8}
	yFP := &fakeHGVideoPlayer{playing: true, volume: 0.8}
	t2.bili.player = &biliPlayer{video: bili.Video{BVID: "BV_G"}, pl: players{vp: bFP}}
	t3.yt.player = &ytPlayer{video: yt.Video{ID: "YT_G"}, pl: players{vp: yFP}}
	a.muteBrowserTabGroup(g1.id, true)
	if !t2.muted || !t3.muted || !bFP.muted || !yFP.muted || t1.muted {
		t.Fatalf("muteBrowserTabGroup failed: t1=%v t2=%v t3=%v bFP=%v yFP=%v", t1.muted, t2.muted, t3.muted, bFP.muted, yFP.muted)
	}

	// Removing last tabs from g1 automatically prunes empty group.
	a.setBrowserTabGroup(t2.id, 0)
	if a.browserGroupByID(g1.id) == nil {
		t.Fatal("g1 still has t3 and should not be pruned yet")
	}
	a.setBrowserTabGroup(t3.id, 0)
	if a.browserGroupByID(g1.id) != nil {
		t.Fatal("empty group g1 should have been pruned when last tab left")
	}

	// Ungroup preserves tabs and removes group.
	g2 := a.createBrowserTabGroup("临时", "#ec4899", t2.id)
	a.setBrowserTabGroup(t3.id, g2.id)
	a.ungroupBrowserTabGroup(g2.id)
	if a.browserGroupByID(g2.id) != nil || t2.groupID != 0 || t3.groupID != 0 {
		t.Fatal("ungroupBrowserTabGroup failed")
	}

	// Close group closes all non-pinned tabs in group and removes group.
	g3 := a.createBrowserTabGroup("待关闭", "", t2.id)
	a.setBrowserTabGroup(t3.id, g3.id)
	a.closeBrowserTabGroup(g3.id)
	if a.browserGroupByID(g3.id) != nil || a.browserTabByID(t2.id) != nil || a.browserTabByID(t3.id) != nil {
		t.Fatal("closeBrowserTabGroup did not close member tabs and remove group")
	}
	if a.browserTabByID(t1.id) == nil {
		t.Fatal("closeBrowserTabGroup must not close unrelated tabs")
	}
}

func TestBrowserTabsBackForwardReloadDetachAndCloseShortcut(t *testing.T) {
	a, _, _ := newTestBrowserApp()
	a.setBrowserMode(true)
	dyTab := a.browser.tabs[0]

	// Douyin back/forward.
	if a.browserTabCanGoBack(dyTab) || a.browserTabCanGoForward(dyTab) {
		t.Fatal("fresh Douyin tab should have neither back nor forward")
	}
	p2 := &page{title: "搜索：测试", grid: true, query: "测试"}
	a.pages = append(a.pages, p2)
	if !a.browserTabCanGoBack(dyTab) {
		t.Fatal("expected Douyin tab to support back")
	}
	if !a.browserTabGoBack() || len(a.pages) != 1 || !a.browserTabCanGoForward(dyTab) {
		t.Fatalf("Douyin back failed: pages=%d canFwd=%v", len(a.pages), a.browserTabCanGoForward(dyTab))
	}
	if !a.browserTabGoForward() || len(a.pages) != 2 || a.cur() != p2 || a.browserTabCanGoForward(dyTab) {
		t.Fatalf("Douyin forward failed: pages=%d cur=%v", len(a.pages), a.cur())
	}

	// Bilibili back/forward + reload only active tab.
	b1 := a.openModeBrowserTab(modeBili, false)
	searchPage := &biliPage{kind: biliPageSearch, title: "搜索：go", query: "go", results: newBiliVideoList()}
	b1.bili.stack = []*biliPage{searchPage}
	if !a.browserTabCanGoBack(b1) || !a.browserTabGoBack() || len(b1.bili.stack) != 0 {
		t.Fatal("Bili back failed")
	}
	if !a.browserTabCanGoForward(b1) || !a.browserTabGoForward() || len(b1.bili.stack) != 1 || b1.bili.top().query != "go" {
		t.Fatal("Bili forward failed")
	}
	if !a.browserReloadActiveTab() {
		t.Fatal("expected browserReloadActiveTab to succeed on active Bili tab")
	}

	// Detach Bili tab with active video to standalone biliWindow.
	b1.bili.player = &biliPlayer{
		video: bili.Video{BVID: "BV1DETACH", Title: "独立窗口视频"},
		pl:    players{vp: &fakeHGVideoPlayer{playing: true, pos: 25 * time.Second}},
	}
	if !a.detachBrowserTabToWindow(b1.id) {
		t.Fatal("expected Bili tab with video to detach into standalone biliWindow")
	}
	if !a.biliHasWindows() {
		t.Fatal("expected standalone biliWindow created on detach")
	}
	if a.browserTabByID(b1.id) != nil {
		t.Fatal("expected unpinned detached Bili tab to close from tab strip")
	}

	// Detach YouTube (sideable) tab to detached split window without suspending its player.
	y1 := a.openModeBrowserTab(modeYouTube, false)
	ytFP := &fakeHGVideoPlayer{playing: true, pos: 15 * time.Second}
	y1.yt.player = &ytPlayer{video: yt.Video{ID: "YT_DETACH", Title: "Split YT"}, pl: players{vp: ytFP}}
	if !a.detachBrowserTabToWindow(y1.id) {
		t.Fatal("expected YouTube tab to detach to split window")
	}
	if !a.split.on || !a.split.detached || a.split.side != modeYouTube {
		t.Fatalf("expected detached split window on YouTube: on=%v detached=%v side=%v", a.split.on, a.split.detached, a.split.side)
	}
	if ytFP.closed {
		t.Fatal("detaching tab to split window must not suspend its live player")
	}

	// Detach Live tab with an active room into a standalone liveWindow.
	lTab := a.openModeBrowserTab(modeLive, false)
	liveFP := &fakeHGVideoPlayer{playing: true}
	cell := newLiveCell(0)
	cell.platform = livepkg.PlatformBili
	cell.roomID = "99999"
	cell.title = "弹出直播间"
	cell.pl.vp = liveFP
	lTab.ml.cells[0] = cell
	lTab.ml.focusedSlot = 0
	if !a.detachBrowserTabToWindow(lTab.id) {
		t.Fatal("expected Live tab with active room to detach into standalone liveWindow")
	}
	if len(lTab.ml.windows) != 1 || liveFP.closed {
		t.Fatalf("expected liveWindow created with live player intact: wins=%d closed=%v", len(lTab.ml.windows), liveFP.closed)
	}
	if a.browserTabByID(lTab.id) != nil {
		t.Fatal("expected emptied unpinned Live tab to close after pop-out")
	}

	// Non-detachable tabs (Douyin, New Tab) return false.
	if a.detachBrowserTabToWindow(dyTab.id) {
		t.Fatal("Douyin tab is not sideable/detachable and must return false")
	}
	nt := a.openNewBrowserTab()
	if a.detachBrowserTabToWindow(nt.id) {
		t.Fatal("New Tab must not detach")
	}

	// Cmd+W shortcut closes active tab until only a single New Tab remains, then returns false.
	if !a.browserHandleCloseShortcut(nil) {
		t.Fatal("expected Cmd+W to close active tab when multiple tabs exist")
	}
	// Close remaining dyTab -> leaves sole New Tab.
	if !a.browserHandleCloseShortcut(nil) {
		t.Fatal("expected Cmd+W to close last mode tab and spawn sole New Tab")
	}
	if len(a.browser.tabs) != 1 || a.browser.tabs[0].kind != browserTabNew {
		t.Fatalf("expected sole New Tab remaining, got %d tabs", len(a.browser.tabs))
	}
	if a.browserHandleCloseShortcut(nil) {
		t.Fatal("expected Cmd+W on sole remaining New Tab to return false so window closes")
	}
}
