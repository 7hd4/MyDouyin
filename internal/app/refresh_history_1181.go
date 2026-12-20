package app

// Refresh history keeps the list state that a refresh replaced. It is attached
// to the page, so classic mode and each browser tab naturally use the same
// history without serializing live player state.

func (a *app) captureRefreshSnapshot(p *page) pageRefreshSnapshot {
	return pageRefreshSnapshot{
		list:         p.list,
		next:         p.next,
		idx:          p.idx,
		gridList:     p.gridList,
		playing:      p.playing,
		done:         p.done,
		msg:          p.msg,
		loadedAt:     p.loadedAt,
		emptyBatches: p.emptyBatches,
		skipRun:      p.skipRun,
		paused:       p.paused,
	}
}

func (a *app) refreshSnapshotReferenced(p *page, wanted *slot) bool {
	if p != nil {
		if anySlot(p.list, wanted) {
			return true
		}
		for _, snapshot := range p.refreshBack {
			if snapshot.contains(wanted) {
				return true
			}
		}
		for _, snapshot := range p.refreshForward {
			if snapshot.contains(wanted) {
				return true
			}
		}
	}
	return false
}

func anySlot(slots []*slot, wanted *slot) bool {
	for _, s := range slots {
		if s == wanted {
			return true
		}
	}
	return false
}

func (a *app) releaseRefreshSnapshot(p *page, snapshot pageRefreshSnapshot) {
	for _, s := range snapshot.list {
		if s == nil || a.refreshSnapshotReferenced(p, s) {
			continue
		}
		a.release(s)
	}
}

func (a *app) pushRefreshSnapshot(p *page) {
	if p == nil || !a.refreshSavesProgress || len(p.list) == 0 {
		return
	}
	p.refreshBack = append(p.refreshBack, a.captureRefreshSnapshot(p))
	p.refreshForward = nil
	if len(p.refreshBack) > maxRefreshSnapshots {
		old := p.refreshBack[0]
		p.refreshBack = p.refreshBack[1:]
		a.releaseRefreshSnapshot(p, old)
	}
	p.refreshKeepList = true
}

func (a *app) restoreRefreshSnapshot(p *page, snapshot pageRefreshSnapshot) {
	p.list = snapshot.list
	p.next = snapshot.next
	p.idx = snapshot.idx
	p.gridList = snapshot.gridList
	p.playing = snapshot.playing
	p.done = snapshot.done
	p.msg = snapshot.msg
	p.loadedAt = snapshot.loadedAt
	p.emptyBatches = snapshot.emptyBatches
	p.skipRun = snapshot.skipRun
	p.paused = snapshot.paused
}

func (a *app) refreshHistoryPage() *page {
	if len(a.pages) == 0 {
		return nil
	}
	p := a.cur()
	if p == nil || len(p.refreshBack) == 0 {
		return nil
	}
	return p
}

func (a *app) refreshHistoryGoBack() bool {
	p := a.refreshHistoryPage()
	if p == nil {
		return false
	}
	current := a.captureRefreshSnapshot(p)
	last := len(p.refreshBack) - 1
	restored := p.refreshBack[last]
	p.refreshBack = p.refreshBack[:last]
	p.refreshForward = append(p.refreshForward, current)
	a.restoreRefreshSnapshot(p, restored)
	a.sheet = nil
	a.paused = p.paused
	a.fill()
	a.redraw()
	return true
}

func (a *app) refreshHistoryGoForward() bool {
	if len(a.pages) == 0 {
		return false
	}
	p := a.cur()
	if p == nil || len(p.refreshForward) == 0 {
		return false
	}
	current := a.captureRefreshSnapshot(p)
	last := len(p.refreshForward) - 1
	restored := p.refreshForward[last]
	p.refreshForward = p.refreshForward[:last]
	p.refreshBack = append(p.refreshBack, current)
	if len(p.refreshBack) > maxRefreshSnapshots {
		old := p.refreshBack[0]
		p.refreshBack = p.refreshBack[1:]
		a.releaseRefreshSnapshot(p, old)
	}
	a.restoreRefreshSnapshot(p, restored)
	a.sheet = nil
	a.paused = p.paused
	a.fill()
	a.redraw()
	return true
}

func (a *app) clearRefreshHistories() {
	seen := map[*page]bool{}
	var clear func(*page)
	clear = func(p *page) {
		if p == nil || seen[p] {
			return
		}
		seen[p] = true
		a.clearRefreshHistory(p)
	}
	for _, p := range a.pages {
		clear(p)
	}
	for root, stack := range a.stacks {
		clear(root)
		for _, p := range stack {
			clear(p)
		}
	}
}

func (a *app) clearRefreshHistory(p *page) {
	if p == nil {
		return
	}
	all := append(append([]pageRefreshSnapshot(nil), p.refreshBack...), p.refreshForward...)
	p.refreshBack = nil
	p.refreshForward = nil
	released := map[*slot]bool{}
	for _, snapshot := range all {
		for _, s := range snapshot.list {
			if s == nil || released[s] || anySlot(p.list, s) {
				continue
			}
			released[s] = true
			a.release(s)
		}
	}
}
