package app

import (
	"fmt"
	"runtime"
	"time"

	"github.com/egoist/mygo/ui"
)

// browser_tabs_chrome.go owns the top horizontal browser tab bar, the left
// vertical Arc-style collapsible and auto-hiding tab sidebar, window keyboard
// shortcuts, the top-right Browser Mode toggle button, and layout insets.

var (
	iconBrowserTabs     = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/><path d="M9 4v5"/><path d="M15 4v5"/>`)
	iconBrowserSidebar  = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/><path d="M5.5 8.5h1.5"/><path d="M5.5 12h1.5"/>`)
	iconBrowserTopbar   = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/><path d="M8 4v5"/>`)
	iconBrowserCollapse = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9 4v16"/><path d="m16 9-3 3 3 3"/>`)
	iconBrowserExit     = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/><path d="m10 12.5 4 4"/><path d="m14 12.5-4 4"/>`)
	iconBrowserGo       = strokeIcon(`<path d="M5 12h14"/><path d="m13 6 6 6-6 6"/>`)
)

func (a *app) browserChromeAutoHidden() bool {
	if !a.browser.on {
		return true
	}
	if a.browserActiveIsNewTab() {
		return false
	}
	full := a.winFS
	if a.win != nil && a.win.IsFullScreen() {
		full = true
	}
	return full || a.theater || a.clear
}

func (a *app) browserActiveVideoPlaying() bool {
	t := a.browserActiveTab()
	if t == nil || t.kind == browserTabNew {
		return false
	}
	if sp, ok := a.playback(t.mode); ok {
		return !sp.paused
	}
	if a.isShortVideo() && a.showsPlayer() && !a.paused {
		if s := a.shownVideo(); s != nil && s.vp != nil {
			return true
		}
	}
	return false
}

func (a *app) browserSideAutoHidden() bool {
	return a.browser.sideAutoHide && !a.browserActiveIsNewTab() && a.browserActiveVideoPlaying()
}

func (a *app) browserTopBarVisible(_ *ui.Context) bool {
	return a.browser.on && a.browserLayout() == browserTabsTop && !a.browserChromeAutoHidden()
}

func (a *app) browserSideBarDocked(_ *ui.Context) bool {
	return a.browser.on && a.browserLayout() == browserTabsSide &&
		!a.browser.sideCollapsed && !a.browserChromeAutoHidden() && !a.browserSideAutoHidden()
}

func (a *app) browserChromeInset(c *ui.Context) (w, h float32) {
	if !a.browser.on {
		return 0, 0
	}
	if a.browserTopBarVisible(c) {
		return 0, browserTopBarHeight
	}
	if a.browserSideBarDocked(c) {
		return browserSideBarWidth, 0
	}
	return 0, 0
}

func (a *app) browserAbsorbsWindowCaption(c *ui.Context) bool {
	return a.browserTopBarVisible(c)
}

func (a *app) browserTopRightButton(c *ui.Context) {
	active := a.browser.on
	label := onOff(active, "退出标签页模式", "开启标签页模式")
	btn := iconButton(c.Key("browser-mode-toggle"), iconBrowserTabs, 16, onOff(active, pal.accent, pal.muted), label).
		Tooltip(tl(label))
	btn.ContextMenu(func(m *ui.Menu) {
		if m.Item(tl(label)).Chosen() {
			a.toggleBrowserMode()
		}
		m.Separator()
		if m.Item(tl("顶部水平标签栏")).Radio(a.browserLayout() == browserTabsTop).Chosen() {
			a.setBrowserTabLayout(browserTabsTop)
			if !a.browser.on {
				a.setBrowserMode(true)
			}
		}
		if m.Item(tl("左侧竖向标签栏")).Radio(a.browserLayout() == browserTabsSide).Chosen() {
			a.setBrowserTabLayout(browserTabsSide)
			if !a.browser.on {
				a.setBrowserMode(true)
			}
		}
		if active {
			m.Separator()
			if m.Item(tl("新建标签页")).Shortcut(ui.Cmd, ui.KeyT).Chosen() {
				a.openNewBrowserTab()
			}
			if a.browserLayout() == browserTabsSide {
				if m.Item(tl(onOff(a.browser.sideCollapsed, "展开侧边标签栏", "收起侧边标签栏"))).Chosen() {
					a.browser.sideCollapsed = !a.browser.sideCollapsed
					a.saveSettings()
					a.redraw()
				}
			}
		}
	})
	if btn.Clicked() {
		a.toggleBrowserMode()
	}
}

func (a *app) browserFocusOrOpenOmnibox(c *ui.Context) {
	if cur := a.browserActiveTab(); cur != nil && cur.kind == browserTabNew {
		cur.focusOmni = true
		c.Resolve(cur.omniboxBox).Focus()
		a.redraw()
		return
	}
	a.openNewBrowserTab()
}

func (a *app) browserWindowKeys(c *ui.Context, modalOpen, _ bool) {
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyB, func() {
		if !c.ShortcutRepeated() {
			a.toggleBrowserMode()
		}
	})
	if !a.browser.on || modalOpen {
		return
	}
	c.OnWindowShortcut(ui.Cmd, ui.KeyT, func() {
		if !c.ShortcutRepeated() {
			a.openNewBrowserTab()
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyW, func() {
		if !c.ShortcutRepeated() {
			if cur := a.browserActiveTab(); cur != nil {
				a.closeBrowserTab(cur.id)
			}
		}
	})
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyT, func() {
		if !c.ShortcutRepeated() {
			a.reopenClosedBrowserTab()
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyL, func() {
		if !c.ShortcutRepeated() {
			a.browserFocusOrOpenOmnibox(c)
		}
	})
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyBracketLeft, func() {
		if !c.ShortcutRepeated() {
			a.cycleBrowserTab(-1)
		}
	})
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyBracketRight, func() {
		if !c.ShortcutRepeated() {
			a.cycleBrowserTab(1)
		}
	})
}

func (a *app) browserTabKeys(c *ui.Context, _ bool) {
	if !a.browser.on {
		return
	}
	for idx := range 9 {
		i := idx
		c.OnShortcut(ui.Cmd, ui.Key1+ui.Key(i), func() {
			if !c.ShortcutRepeated() {
				a.jumpBrowserTabIndex(i)
			}
		})
	}
	c.OnShortcut(ui.Cmd|ui.Alt, ui.KeyLeft, func() {
		if !c.ShortcutRepeated() {
			a.cycleBrowserTab(-1)
		}
	})
	c.OnShortcut(ui.Cmd|ui.Alt, ui.KeyRight, func() {
		if !c.ShortcutRepeated() {
			a.cycleBrowserTab(1)
		}
	})
}

func (a *app) browserUpdateEdgePeek(c *ui.Context, px, py float32, over, canTopPeek, canSidePeek bool) {
	now := c.Now()
	linger := func(at *time.Time) bool {
		if at.IsZero() {
			*at = now
		}
		left := browserEdgePeekLinger - now.Sub(*at)
		if left > 0 {
			c.After(left)
			return true
		}
		return false
	}

	if !canTopPeek {
		a.browser.topPeek = false
		a.browser.topPeekAt = time.Time{}
	} else {
		switch {
		case over && py >= 0 && py < browserEdgePeekZone:
			a.browser.topPeek = true
			a.browser.topPeekAt = time.Time{}
		case a.browser.topPeek && over && py >= 0 && py <= browserTopBarHeight+8:
			a.browser.topPeekAt = time.Time{}
		case a.browser.topPeek:
			if !linger(&a.browser.topPeekAt) {
				a.browser.topPeek = false
				a.browser.topPeekAt = time.Time{}
			}
		}
	}

	if !canSidePeek {
		a.browser.sidePeek = false
		a.browser.sidePeekAt = time.Time{}
	} else {
		switch {
		case over && px >= 0 && px < browserEdgePeekZone:
			a.browser.sidePeek = true
			a.browser.sidePeekAt = time.Time{}
		case a.browser.sidePeek && over && px >= 0 && px <= browserSideBarWidth+8:
			a.browser.sidePeekAt = time.Time{}
		case a.browser.sidePeek:
			if !linger(&a.browser.sidePeekAt) {
				a.browser.sidePeek = false
				a.browser.sidePeekAt = time.Time{}
			}
		}
	}
}

func (a *app) browserWrapContent(c *ui.Context, inner func()) {
	if !a.browser.on {
		inner()
		return
	}
	if len(a.browser.tabs) == 0 {
		a.browserBootstrapInitialTab()
	}

	topDocked := a.browserTopBarVisible(c)
	sideDocked := a.browserSideBarDocked(c)
	layout := a.browserLayout()
	canTopPeek := layout == browserTabsTop && !topDocked
	canSidePeek := layout == browserTabsSide && !sideDocked

	shell := ui.Box(c.Key("browser-shell")).Fill()
	px, py, over := shell.PointerPosition()
	a.browserUpdateEdgePeek(c, px, py, over, canTopPeek, canSidePeek)

	shell.Children(func() {
		switch {
		case topDocked:
			ui.Column(c.Key("browser-shell-top")).Fill().Children(func() {
				a.browserTopTabBar(c, false)
				ui.Box(c.Key("browser-stage")).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(inner)
			})
		case sideDocked:
			ui.Row(c.Key("browser-shell-side")).Fill().AlignItems(ui.Stretch).Children(func() {
				a.browserSideTabBar(c, false)
				ui.Box(c.Key("browser-stage")).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(inner)
			})
		default:
			ui.Box(c.Key("browser-stage")).Fill().Clip().Children(inner)
		}

		if canTopPeek && a.browser.topPeek {
			ui.Box(c.Key("browser-top-peek")).Absolute().Top(0).Left(0).Right(0).ZIndex(85).
				Shadow(0, 8, 24, -6, pal.cardShadow).Children(func() {
				a.browserTopTabBar(c, true)
			})
		}
		if canSidePeek && a.browser.sidePeek {
			ui.Box(c.Key("browser-side-peek")).Absolute().Top(0).Bottom(0).Left(0).ZIndex(85).
				Shadow(8, 0, 28, -6, pal.cardShadow).Children(func() {
				a.browserSideTabBar(c, true)
			})
		}
	})
}

func (a *app) browserTabIcon(c *ui.Context, t *browserTab, size float32, active bool) {
	if t != nil && t.kind == browserTabMode {
		if bmp := a.modeLogo(t.mode); bmp != nil {
			ui.Image(c, bmp).Size(size, size).Radius(4).Fit(ui.Contain).Shrink(0)
			return
		}
	}
	ui.Icon(c, iconCompass).Size(size, size).TextColor(onOff(active, pal.accent, pal.muted)).Shrink(0)
}

func (a *app) browserTabContextMenu(m *ui.Menu, t *browserTab, idx int) {
	if t == nil {
		return
	}
	if m.Item(tl("新建标签页")).Shortcut(ui.Cmd, ui.KeyT).Chosen() {
		a.openNewBrowserTab()
	}
	if m.Item(tl("复制标签页")).Chosen() {
		a.duplicateBrowserTab(t.id)
	}
	m.Separator()
	if m.Item(tl(onOff(t.pinned, "取消固定标签页", "固定标签页"))).Chosen() {
		a.togglePinBrowserTab(t.id)
	}
	if m.Item(tl(onOff(t.muted, "取消静音标签页", "静音标签页"))).Chosen() {
		a.toggleMuteBrowserTab(t.id)
	}
	m.Separator()
	canMoveLeft := idx > 0 && idx < len(a.browser.tabs) && a.browser.tabs[idx-1] != nil && a.browser.tabs[idx-1].pinned == t.pinned
	canMoveRight := idx >= 0 && idx+1 < len(a.browser.tabs) && a.browser.tabs[idx+1] != nil && a.browser.tabs[idx+1].pinned == t.pinned
	if m.Item(tl("向左移动")).Disabled(!canMoveLeft).Chosen() {
		a.moveBrowserTab(idx, idx-1)
	}
	if m.Item(tl("向右移动")).Disabled(!canMoveRight).Chosen() {
		a.moveBrowserTab(idx, idx+1)
	}
	m.Separator()
	if m.Item(tl("关闭标签页")).Disabled(t.pinned).Shortcut(ui.Cmd, ui.KeyW).Chosen() {
		a.closeBrowserTab(t.id)
	}
	hasOther, hasRight := false, false
	seen := false
	for _, other := range a.browser.tabs {
		if other == nil {
			continue
		}
		if other.id == t.id {
			seen = true
			continue
		}
		if !other.pinned {
			hasOther = true
			if seen {
				hasRight = true
			}
		}
	}
	if m.Item(tl("关闭其他标签页")).Disabled(!hasOther).Chosen() {
		a.closeOtherBrowserTabs(t.id)
	}
	if m.Item(tl("关闭右侧标签页")).Disabled(!hasRight).Chosen() {
		a.closeBrowserTabsToRight(t.id)
	}
	if m.Item(tl("恢复刚关闭的标签页")).Disabled(len(a.browser.closed) == 0).Shortcut(ui.Cmd|ui.Shift, ui.KeyT).Chosen() {
		a.reopenClosedBrowserTab()
	}
}

func (a *app) browserMiddleCloseHandler(tabID uint64) func(ui.InputEvent) bool {
	return func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 2 {
			a.autoScroll.stop()
			a.closeBrowserTab(tabID)
			return true
		}
		return false
	}
}

func (a *app) browserTopTabBar(c *ui.Context, floating bool) {
	rightPad := windowTitleBarRight(c) + 10
	leftPad := brandBarLeft()

	var pinnedIdx, unpinnedIdx []int
	for i, tab := range a.browser.tabs {
		if tab == nil {
			continue
		}
		if tab.pinned {
			pinnedIdx = append(pinnedIdx, i)
		} else {
			unpinnedIdx = append(unpinnedIdx, i)
		}
	}

	winW, _ := c.Size()
	pinnedW := float32(len(pinnedIdx)) * 38
	if len(pinnedIdx) > 0 && len(unpinnedIdx) > 0 {
		pinnedW += 10
	}
	const trailingW float32 = 112
	availW := winW - leftPad - rightPad - pinnedW - trailingW - 18
	tabW := float32(180)
	if len(unpinnedIdx) > 0 {
		tabW = max(128, min(200, availW/float32(len(unpinnedIdx))-4))
	}

	bar := ui.Row(c.Key("browser-topbar")).FillWidth().Height(browserTopBarHeight).
		Padding(0, rightPad, 0, leftPad).Gap(6).
		AlignItems(ui.Center).
		Background(onOff(floating, pal.popover, pal.raised)).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.hairline).
		DragWindow()

	bar.Children(func() {
		if len(pinnedIdx) > 0 {
			ui.Row(c.Key("browser-top-pinned")).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
				for _, idx := range pinnedIdx {
					i := idx
					t := a.browser.tabs[i]
					active := t.id == a.browser.activeID
					playing := a.browserTabPlaying(t)
					title := a.browserTabTitle(t)

					pill := ui.ButtonBase(c.Key(fmt.Sprintf("btab-pin-%d", t.id))).Size(34, 30).Radius(8).Center().
						FocusRing(false).Label(rawStr(title)).Tooltip(rawStr(title))
					bg := ui.Transparent
					if active {
						bg = pal.bg
					} else if pill.Hovered() {
						bg = pal.hover
					}
					pill.Background(bg)
					if active {
						pill.Border(1, pal.hairline)
					}
					pill.ContextMenu(func(m *ui.Menu) { a.browserTabContextMenu(m, t, i) })
					pill.Children(func() {
						a.browserTabIcon(c, t, 16, active)
						if active {
							ui.Box(c).Absolute().Bottom(2).Width(12).Height(2).Radius(1).Background(pal.accent).
								HitTest(func(float32, float32, ui.Rect) bool { return false })
						}
						if playing || t.muted {
							ui.Box(c).Absolute().Top(4).Right(4).Size(6, 6).Radius(3).
								Background(onOff(t.muted, pal.muted, pal.accent)).
								HitTest(func(float32, float32, ui.Rect) bool { return false })
						}
					})
					if pill.Clicked() {
						a.activateBrowserTab(t.id)
					}
				}
			})
			if len(unpinnedIdx) > 0 {
				ui.Box(c).Width(1).Height(18).Background(pal.hairline).Shrink(0)
			}
		}

		ui.ScrollHorizontal(c.Key("browser-top-scroll")).Grow(1).Shrink(1).MinWidth(0).Height(browserTopBarHeight).
			Gap(4).AlignItems(ui.Center).Children(func() {
			for _, idx := range unpinnedIdx {
				i := idx
				t := a.browser.tabs[i]
				active := t.id == a.browser.activeID
				playing := a.browserTabPlaying(t)
				title := a.browserTabTitle(t)

				pill := ui.Row(c.Key(fmt.Sprintf("btab-%d", t.id))).Width(tabW).Height(31).
					Padding(0, 6, 0, 8).Gap(4).Radius(9).AlignItems(ui.Center).Shrink(0).
					Cursor(ui.CursorPointer)
				hovered := pill.Hovered()
				switch {
				case active:
					pill.Background(pal.bg).Border(1, pal.hairline)
				case hovered:
					pill.Background(pal.hover)
				default:
					pill.Background(ui.Transparent)
				}
				midClose := a.browserMiddleCloseHandler(t.id)
				pill.HandleInput(midClose)
				pill.ContextMenu(func(m *ui.Menu) { a.browserTabContextMenu(m, t, i) })

				pill.Children(func() {
					act := ui.ButtonBase(c.Key(fmt.Sprintf("btab-act-%d", t.id))).Row().
						Grow(1).Shrink(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Gap(6).
						FocusRing(false).Label(rawStr(title)).HandleInput(midClose)
					act.Children(func() {
						a.browserTabIcon(c, t, 15, active)
						ui.Text(c, rawStr(title)).FontSize(12.5).
							FontWeight(onOff(active, 600, 500)).
							TextColor(onOff(active, pal.strong, onOff(hovered, pal.text, pal.muted))).
							SingleLine().Grow(1).Shrink(1).MinWidth(0)
					})
					if act.Clicked() {
						a.activateBrowserTab(t.id)
					}

					if playing || t.muted {
						muteLabel := onOff(t.muted, "取消静音标签页", "静音标签页")
						mb := ui.ButtonBase(c.Key(fmt.Sprintf("btab-mute-%d", t.id))).Size(20, 20).Center().Radius(6).
							FocusRing(false).Label(tl(muteLabel)).Tooltip(tl(muteLabel))
						if mb.Hovered() {
							mb.Background(pal.press)
						}
						mb.Children(func() {
							ui.Icon(c, onOff(t.muted, iconMuted, iconVolume)).Size(12, 12).
								TextColor(onOff(t.muted, pal.muted, pal.accent))
						})
						if mb.Clicked() {
							a.toggleMuteBrowserTab(t.id)
						}
					}

					cb := ui.ButtonBase(c.Key(fmt.Sprintf("btab-close-%d", t.id))).Size(18, 18).Center().Radius(5).
						FocusRing(false).Label(tl("关闭标签页")).Tooltip(tl("关闭标签页"))
					if cb.Hovered() {
						cb.Background(pal.press)
					}
					cb.Children(func() {
						ui.Icon(c, iconClose).Size(10, 10).
							TextColor(onOff(cb.Hovered(), pal.strong, onOff(active || hovered, pal.muted, pal.faint)))
					})
					if cb.Clicked() {
						a.closeBrowserTab(t.id)
					}
				})
			}
		})

		ui.Row(c.Key("browser-top-actions")).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
			if iconButton(c.Key("browser-new-tab"), iconPlus, 14, pal.muted, "新建标签页").Tooltip(tl("新建标签页")).Clicked() {
				a.openNewBrowserTab()
			}
			ui.Box(c).Width(1).Height(16).Background(pal.hairline).Margin(0, 2)
			if iconButton(c.Key("browser-switch-side"), iconBrowserSidebar, 14, pal.muted, "切换左侧竖向标签栏").Tooltip(tl("切换左侧竖向标签栏")).Clicked() {
				a.setBrowserTabLayout(browserTabsSide)
			}
			if iconButton(c.Key("browser-exit-mode"), iconBrowserExit, 14, pal.muted, "退出标签页模式").Tooltip(tl("退出标签页模式")).Clicked() {
				a.setBrowserMode(false)
			}
		})
	})
}

func (a *app) browserSideTabBar(c *ui.Context, floating bool) {
	topPad := onOff(runtime.GOOS == "darwin", float32(38), 10)

	var pinnedIdx, unpinnedIdx []int
	for i, tab := range a.browser.tabs {
		if tab == nil {
			continue
		}
		if tab.pinned {
			pinnedIdx = append(pinnedIdx, i)
		} else {
			unpinnedIdx = append(unpinnedIdx, i)
		}
	}

	bar := ui.Column(c.Key("browser-sidebar")).Width(browserSideBarWidth).FillHeight().
		Padding(topPad, 10, 10, 10).Gap(8).
		Background(onOff(floating, pal.popover, pal.raised)).
		BorderWidth(0, 1, 0, 0).BorderColor(pal.hairline)

	bar.Children(func() {
		ui.Row(c.Key("browser-side-header")).Height(28).AlignItems(ui.Center).Gap(6).DragWindow().Children(func() {
			ui.Text(c, tl("标签页")).FontSize(12.5).FontWeight(600).TextColor(pal.strong)
			ui.Box(c).Padding(1, 6).Radius(999).Background(pal.hover).Center().Children(func() {
				ui.Text(c, fmt.Sprintf("%d", len(a.browser.tabs))).FontSize(11).FontWeight(600).TextColor(pal.muted)
			})
			ui.Box(c).Grow(1)
			collapseLabel := onOff(a.browser.sideCollapsed, "展开侧边标签栏", "收起侧边标签栏")
			if iconButton(c.Key("browser-side-collapse"), iconBrowserCollapse, 13, onOff(a.browser.sideCollapsed, pal.accent, pal.muted), collapseLabel).Tooltip(tl(collapseLabel)).Clicked() {
				a.browser.sideCollapsed = !a.browser.sideCollapsed
				if !a.browser.sideCollapsed {
					a.browser.sidePeek = false
				}
				a.saveSettings()
				a.redraw()
			}
			if iconButton(c.Key("browser-switch-top"), iconBrowserTopbar, 13, pal.muted, "切换顶部水平标签栏").Tooltip(tl("切换顶部水平标签栏")).Clicked() {
				a.setBrowserTabLayout(browserTabsTop)
			}
			if iconButton(c.Key("browser-side-exit"), iconBrowserExit, 13, pal.muted, "退出标签页模式").Tooltip(tl("退出标签页模式")).Clicked() {
				a.setBrowserMode(false)
			}
		})

		if len(pinnedIdx) > 0 {
			ui.Row(c.Key("browser-side-pinned")).Wrap().Gap(6).Children(func() {
				for _, idx := range pinnedIdx {
					i := idx
					t := a.browser.tabs[i]
					active := t.id == a.browser.activeID
					playing := a.browserTabPlaying(t)
					title := a.browserTabTitle(t)

					tile := ui.ButtonBase(c.Key(fmt.Sprintf("bstab-pin-%d", t.id))).Size(44, 38).Radius(10).Center().
						FocusRing(false).Label(rawStr(title)).Tooltip(rawStr(title))
					switch {
					case active:
						tile.Background(pal.bg).Border(1, pal.hairline)
					case tile.Hovered():
						tile.Background(pal.press)
					default:
						tile.Background(pal.hover)
					}
					tile.ContextMenu(func(m *ui.Menu) { a.browserTabContextMenu(m, t, i) })
					tile.Children(func() {
						a.browserTabIcon(c, t, 18, active)
						if active {
							ui.Box(c).Absolute().Bottom(3).Width(14).Height(2).Radius(1).Background(pal.accent).
								HitTest(func(float32, float32, ui.Rect) bool { return false })
						}
						if playing || t.muted {
							ui.Box(c).Absolute().Top(4).Right(4).Size(6, 6).Radius(3).
								Background(onOff(t.muted, pal.muted, pal.accent)).
								HitTest(func(float32, float32, ui.Rect) bool { return false })
						}
					})
					if tile.Clicked() {
						a.activateBrowserTab(t.id)
					}
				}
			})
		}

		newBtn := ui.ButtonBase(c.Key("browser-side-new")).Row().FillWidth().Height(34).
			Padding(0, 10).Gap(7).Radius(10).AlignItems(ui.Center).
			FocusRing(false).Label(tl("新建标签页"))
		newBtn.Background(onOff(newBtn.Hovered(), pal.pillHoverBg, pal.bg)).Border(1, pal.hairline)
		newBtn.Children(func() {
			ui.Icon(c, iconPlus).Size(14, 14).TextColor(pal.accent).Shrink(0)
			ui.Text(c, tl("新建标签页 / 搜索")).FontSize(12.5).TextColor(pal.muted).SingleLine().Grow(1).Shrink(1).MinWidth(0)
			ui.Box(c).Padding(1, 5).Radius(5).Background(pal.hover).Shrink(0).Children(func() {
				ui.Text(c, rawStr(onOff(runtime.GOOS == "darwin", "⌘T", "Ctrl+T"))).FontSize(10.5).TextColor(pal.faint)
			})
		})
		if newBtn.Clicked() {
			a.openNewBrowserTab()
		}

		ui.Scroll(c.Key("browser-side-list")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Gap(3).Children(func() {
				for _, idx := range unpinnedIdx {
					i := idx
					t := a.browser.tabs[i]
					active := t.id == a.browser.activeID
					playing := a.browserTabPlaying(t)
					title := a.browserTabTitle(t)

					row := ui.Row(c.Key(fmt.Sprintf("bstab-%d", t.id))).FillWidth().Height(34).
						Padding(0, 6, 0, 8).Gap(6).Radius(9).AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					hovered := row.Hovered()
					switch {
					case active:
						row.Background(pal.bg).Border(1, pal.hairline)
					case hovered:
						row.Background(pal.hover)
					default:
						row.Background(ui.Transparent)
					}
					midClose := a.browserMiddleCloseHandler(t.id)
					row.HandleInput(midClose)
					row.ContextMenu(func(m *ui.Menu) { a.browserTabContextMenu(m, t, i) })

					row.Children(func() {
						if active {
							ui.Box(c).Width(3).Height(16).Radius(2).Background(pal.accent).Shrink(0)
						}
						act := ui.ButtonBase(c.Key(fmt.Sprintf("bstab-act-%d", t.id))).Row().
							Grow(1).Shrink(1).MinWidth(0).FillHeight().AlignItems(ui.Center).Gap(7).
							FocusRing(false).Label(rawStr(title)).HandleInput(midClose)
						act.Children(func() {
							a.browserTabIcon(c, t, 16, active)
							ui.Text(c, rawStr(title)).FontSize(13).
								FontWeight(onOff(active, 600, 500)).
								TextColor(onOff(active, pal.strong, onOff(hovered, pal.text, pal.muted))).
								SingleLine().Grow(1).Shrink(1).MinWidth(0)
						})
						if act.Clicked() {
							a.activateBrowserTab(t.id)
						}

						if playing || t.muted {
							muteLabel := onOff(t.muted, "取消静音标签页", "静音标签页")
							mb := ui.ButtonBase(c.Key(fmt.Sprintf("bstab-mute-%d", t.id))).Size(20, 20).Center().Radius(6).
								FocusRing(false).Label(tl(muteLabel)).Tooltip(tl(muteLabel))
							if mb.Hovered() {
								mb.Background(pal.press)
							}
							mb.Children(func() {
								ui.Icon(c, onOff(t.muted, iconMuted, iconVolume)).Size(12, 12).
									TextColor(onOff(t.muted, pal.muted, pal.accent))
							})
							if mb.Clicked() {
								a.toggleMuteBrowserTab(t.id)
							}
						}

						cb := ui.ButtonBase(c.Key(fmt.Sprintf("bstab-close-%d", t.id))).Size(18, 18).Center().Radius(5).
							FocusRing(false).Label(tl("关闭标签页")).Tooltip(tl("关闭标签页"))
						if cb.Hovered() {
							cb.Background(pal.press)
						}
						cb.Children(func() {
							ui.Icon(c, iconClose).Size(10, 10).
								TextColor(onOff(cb.Hovered(), pal.strong, onOff(active || hovered, pal.muted, pal.faint)))
						})
						if cb.Clicked() {
							a.closeBrowserTab(t.id)
						}
					})
				}
			})
		})
	})
}
