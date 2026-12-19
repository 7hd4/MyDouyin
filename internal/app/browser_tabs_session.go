package app

// browser_tabs_session.go owns multi-instance tab creation, active-tab mounting,
// background tab suspension (Instant Suspend releasing hardware decoders while
// preserving resume positions), duplicate/pin/mute, and closed-tab restoration.

func (a *app) nextBrowserTabID() uint64 {
	a.browser.nextID++
	return a.browser.nextID
}

// setBrowserMode toggles desktop Browser Tab Mode on or off without losing the
// active session.
func (a *app) setBrowserMode(on bool) {
	if a.browser.on == on {
		if on && len(a.browser.tabs) == 0 {
			a.browserBootstrapInitialTab()
		}
		return
	}
	if on {
		a.browser.on = true
		if a.browser.layout == "" {
			a.browser.layout = browserTabsTop
		}
		if len(a.browser.tabs) == 0 {
			a.browserBootstrapInitialTab()
		}
	} else {
		a.browserTeardownToClassic()
		a.browser.on = false
	}
	a.saveSettings()
	a.redraw()
}

func (a *app) toggleBrowserMode() {
	a.setBrowserMode(!a.browser.on)
}

func (a *app) setBrowserTabLayout(layout browserTabLayout) {
	a.browser.layout = normalizeBrowserTabLayout(string(layout))
	a.saveSettings()
	a.redraw()
}

func (a *app) browserBootstrapInitialTab() {
	id := a.nextBrowserTabID()
	tab := &browserTab{
		id:       id,
		kind:     browserTabMode,
		mode:     a.mode,
		pluginID: a.activePluginID,
	}
	a.browserCaptureCurrentIntoTab(tab)
	a.browser.tabs = []*browserTab{tab}
	a.browser.activeID = id
}

func (a *app) browserCaptureCurrentIntoTab(t *browserTab) {
	if t == nil || t.kind == browserTabNew {
		return
	}
	t.mode = a.mode
	t.pluginID = a.activePluginID
	switch a.mode {
	case modeBili:
		t.bili = a.bili
		if a.browser.sharedBili == nil && a.bili != nil {
			a.browser.sharedBili = a.bili
		}
	case modeYouTube:
		t.yt = a.yt
		if a.browser.sharedYT == nil && a.yt != nil {
			a.browser.sharedYT = a.yt
		}
	case modeHongguo:
		t.hg = a.hg
		if a.browser.sharedHG == nil && a.hg != nil {
			a.browser.sharedHG = a.hg
		}
	case modeFanqie:
		t.fq = a.fq
		if a.browser.sharedFQ == nil && a.fq != nil {
			a.browser.sharedFQ = a.fq
		}
	case modeRenren:
		t.rr = a.rr
		if a.browser.sharedRR == nil && a.rr != nil {
			a.browser.sharedRR = a.rr
		}
	case modeTVBox:
		t.tv = a.tv
		if a.browser.sharedTV == nil && a.tv != nil {
			a.browser.sharedTV = a.tv
		}
	case modeLive:
		t.ml = a.ml
		if a.browser.sharedML == nil && a.ml != nil {
			a.browser.sharedML = a.ml
		}
	case modeXimalaya:
		t.xm = a.xm
		if a.browser.sharedXM == nil && a.xm != nil {
			a.browser.sharedXM = a.xm
		}
	case modeDouyin, modeTikTok:
		t.short = &shortTabSession{
			mode:        a.mode,
			pages:       a.pages,
			stacks:      a.stacks,
			query:       a.query,
			paused:      a.paused,
			held:        a.held,
			sheet:       a.sheet,
			picks:       a.picks,
			feed:        a.feed,
			home:        a.home,
			orbitPicks:  a.orbitPicks,
			follow:      a.follow,
			friends:     a.friends,
			live:        a.live,
			drama:       a.drama,
			mine:        a.mine,
			mineTab:     a.mineTab,
			mineFrom:    a.mineFrom,
			tab:         a.tab,
			tabPages:    a.tabPages,
			liveChat:    a.liveChat,
			theater:     a.theater,
			theaterPrev: a.theaterPrev,
		}
	default:
		if a.mode.isPlugin() {
			t.plugin = a.activePlugin()
		}
	}
}

func (a *app) browserTeardownToClassic() {
	if cur := a.browserActiveTab(); cur != nil && cur.kind == browserTabNew {
		for _, t := range a.browser.tabs {
			if t != nil && t.kind == browserTabMode {
				a.activateBrowserTab(t.id)
				break
			}
		}
	}
	a.browser.tabs = nil
	a.browser.activeID = 0
}

func (a *app) openNewBrowserTab() *browserTab {
	if !a.browser.on {
		a.setBrowserMode(true)
	}
	tab := &browserTab{
		id:        a.nextBrowserTabID(),
		kind:      browserTabNew,
		mode:      a.mode,
		focusOmni: true,
	}
	a.insertBrowserTabAfterActive(tab)
	a.activateBrowserTab(tab.id)
	return tab
}

func (a *app) insertBrowserTabAfterActive(tab *browserTab) {
	if tab == nil {
		return
	}
	idx := a.browserActiveIndex()
	if idx < 0 || idx >= len(a.browser.tabs)-1 {
		a.browser.tabs = append(a.browser.tabs, tab)
		return
	}
	pos := idx + 1
	a.browser.tabs = append(a.browser.tabs, nil)
	copy(a.browser.tabs[pos+1:], a.browser.tabs[pos:])
	a.browser.tabs[pos] = tab
}

func (a *app) openModeBrowserTab(m appMode, background bool) *browserTab {
	if !a.browser.on {
		a.setBrowserMode(true)
	}
	tab := &browserTab{
		id:   a.nextBrowserTabID(),
		kind: browserTabMode,
		mode: m,
	}
	if m.isPlugin() {
		tab.pluginID = a.resolvePluginID(m)
	}
	a.insertBrowserTabAfterActive(tab)
	if !background {
		a.activateBrowserTab(tab.id)
	} else {
		a.redraw()
	}
	return tab
}

func (a *app) activateBrowserTab(id uint64) {
	if !a.browser.on || a.browser.activeID == id {
		return
	}
	var next *browserTab
	for _, t := range a.browser.tabs {
		if t != nil && t.id == id {
			next = t
			break
		}
	}
	if next == nil {
		return
	}
	if cur := a.browserActiveTab(); cur != nil && cur.kind == browserTabMode {
		a.browserCaptureCurrentIntoTab(cur)
		a.suspendMode(cur.mode)
	}
	a.browser.activeID = next.id
	if next.kind == browserTabMode {
		a.browser.switching = true
		if next.mode != a.mode || (next.mode.isPlugin() && next.pluginID != a.activePluginID) {
			a.changeMainMode(next.mode, true)
		}
		a.browser.switching = false
	}
	a.redraw()
}

func (a *app) closeBrowserTab(id uint64) {
	idx := -1
	for i, t := range a.browser.tabs {
		if t != nil && t.id == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	closing := a.browser.tabs[idx]
	if closing.pinned {
		return
	}
	if closing.id == a.browser.activeID && closing.kind == browserTabMode {
		a.browserCaptureCurrentIntoTab(closing)
		a.suspendMode(closing.mode)
	}
	if closing.kind == browserTabMode {
		a.browser.closed = append(a.browser.closed, closing)
		if len(a.browser.closed) > browserMaxClosedTabs {
			a.browser.closed = a.browser.closed[len(a.browser.closed)-browserMaxClosedTabs:]
		}
	}
	a.browser.tabs = append(a.browser.tabs[:idx], a.browser.tabs[idx+1:]...)
	if len(a.browser.tabs) == 0 {
		nt := &browserTab{id: a.nextBrowserTabID(), kind: browserTabNew, mode: a.mode, focusOmni: true}
		a.browser.tabs = []*browserTab{nt}
		a.browser.activeID = nt.id
		a.redraw()
		return
	}
	if closing.id == a.browser.activeID {
		nextIdx := min(idx, len(a.browser.tabs)-1)
		a.browser.activeID = 0
		a.activateBrowserTab(a.browser.tabs[nextIdx].id)
	} else {
		a.redraw()
	}
}

func (a *app) reopenClosedBrowserTab() *browserTab {
	n := len(a.browser.closed)
	if n == 0 {
		return nil
	}
	tab := a.browser.closed[n-1]
	a.browser.closed = a.browser.closed[:n-1]
	a.insertBrowserTabAfterActive(tab)
	a.activateBrowserTab(tab.id)
	return tab
}

func (a *app) cycleBrowserTab(delta int) {
	n := len(a.browser.tabs)
	if n <= 1 {
		return
	}
	idx := a.browserActiveIndex()
	if idx < 0 {
		idx = 0
	}
	next := ((idx + delta) % n + n) % n
	a.activateBrowserTab(a.browser.tabs[next].id)
}

func (a *app) jumpBrowserTabIndex(i int) {
	n := len(a.browser.tabs)
	if n == 0 || i < 0 {
		return
	}
	if i == 8 { // ⌘9 / Ctrl+9 selects the rightmost tab, matching browsers
		a.activateBrowserTab(a.browser.tabs[n-1].id)
		return
	}
	if i < n {
		a.activateBrowserTab(a.browser.tabs[i].id)
	}
}

func (a *app) browserTabTitle(t *browserTab) string {
	if t == nil || t.kind == browserTabNew {
		return tl("新标签页")
	}
	if t.customTitle != "" {
		return t.customTitle
	}
	return tl(a.modeTitle(t.mode))
}

func (a *app) browserTabPlaying(t *browserTab) bool {
	if t == nil || t.kind == browserTabNew {
		return false
	}
	if a.browser.activeID == t.id {
		_, playing := a.playback(t.mode)
		return playing
	}
	return false
}

func (a *app) duplicateBrowserTab(id uint64) *browserTab {
	var src *browserTab
	for _, t := range a.browser.tabs {
		if t != nil && t.id == id {
			src = t
			break
		}
	}
	if src == nil {
		return nil
	}
	if src.kind == browserTabNew {
		return a.openNewBrowserTab()
	}
	return a.openModeBrowserTab(src.mode, false)
}

func (a *app) togglePinBrowserTab(id uint64) {
	idx := -1
	for i, t := range a.browser.tabs {
		if t != nil && t.id == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	t := a.browser.tabs[idx]
	t.pinned = !t.pinned
	a.browser.tabs = append(a.browser.tabs[:idx], a.browser.tabs[idx+1:]...)
	insertAt := 0
	for insertAt < len(a.browser.tabs) && a.browser.tabs[insertAt].pinned {
		insertAt++
	}
	a.browser.tabs = append(a.browser.tabs, nil)
	copy(a.browser.tabs[insertAt+1:], a.browser.tabs[insertAt:])
	a.browser.tabs[insertAt] = t
	a.redraw()
}

func (a *app) toggleMuteBrowserTab(id uint64) {
	for _, t := range a.browser.tabs {
		if t != nil && t.id == id {
			t.muted = !t.muted
			if t.id == a.browser.activeID {
				a.setVolume(a.volume, a.muted || t.muted)
			}
			a.redraw()
			return
		}
	}
}

func (a *app) closeOtherBrowserTabs(keepID uint64) {
	var ids []uint64
	for _, t := range a.browser.tabs {
		if t != nil && t.id != keepID && !t.pinned {
			ids = append(ids, t.id)
		}
	}
	for _, id := range ids {
		a.closeBrowserTab(id)
	}
}

func (a *app) closeBrowserTabsToRight(id uint64) {
	seen := false
	var ids []uint64
	for _, t := range a.browser.tabs {
		if t == nil {
			continue
		}
		if t.id == id {
			seen = true
			continue
		}
		if seen && !t.pinned {
			ids = append(ids, t.id)
		}
	}
	for _, rid := range ids {
		a.closeBrowserTab(rid)
	}
}

func (a *app) moveBrowserTab(fromIdx, toIdx int) {
	n := len(a.browser.tabs)
	if fromIdx < 0 || fromIdx >= n || toIdx < 0 || toIdx >= n || fromIdx == toIdx {
		return
	}
	if a.browser.tabs[fromIdx].pinned != a.browser.tabs[toIdx].pinned {
		return
	}
	t := a.browser.tabs[fromIdx]
	a.browser.tabs = append(a.browser.tabs[:fromIdx], a.browser.tabs[fromIdx+1:]...)
	a.browser.tabs = append(a.browser.tabs, nil)
	copy(a.browser.tabs[toIdx+1:], a.browser.tabs[toIdx:])
	a.browser.tabs[toIdx] = t
	a.redraw()
}

// browserRunInTab executes fn against tab t's isolated mode state. When t is a
// background tab, foreground state and active playback are preserved.
func (a *app) browserRunInTab(t *browserTab, fn func()) {
	if t == nil || fn == nil {
		return
	}
	if t.id == a.browser.activeID {
		fn()
		a.browserCaptureCurrentIntoTab(t)
		return
	}
	prev := a.browser.activeID
	a.activateBrowserTab(t.id)
	fn()
	a.browserCaptureCurrentIntoTab(t)
	if prev != 0 {
		a.activateBrowserTab(prev)
	}
}

func (a *app) browserHandleModeSwitch(next appMode, returning bool) bool {
	if !a.browser.on || a.browser.switching {
		return false
	}
	cur := a.browserActiveTab()
	if cur == nil {
		return false
	}
	if cur.kind == browserTabNew {
		cur.kind = browserTabMode
		cur.mode = next
		if next.isPlugin() {
			cur.pluginID = a.resolvePluginID(next)
		} else {
			cur.pluginID = ""
		}
	}
	return false
}
