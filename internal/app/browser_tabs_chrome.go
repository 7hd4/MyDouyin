package app

import "github.com/egoist/mygo/ui"

// browser_tabs_chrome.go owns the top horizontal browser tab bar, the left
// vertical Arc-style collapsible tab sidebar, window keyboard shortcuts, the
// top-right Browser Mode toggle button, and layout geometry insets.

var iconBrowserTabs = strokeIcon(`<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18"/><path d="M9 4v5"/><path d="M15 4v5"/>`)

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

func (a *app) browserTopBarVisible(_ *ui.Context) bool {
	return a.browser.on && a.browserLayout() == browserTabsTop && !a.browserChromeAutoHidden()
}

func (a *app) browserSideBarDocked(_ *ui.Context) bool {
	return a.browser.on && a.browserLayout() == browserTabsSide && !a.browser.sideCollapsed && !a.browserChromeAutoHidden()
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
	btn := iconButton(c.Key("browser-mode-toggle"), iconBrowserTabs, 16, onOff(active, pal.accent, pal.muted), label)
	btn.ContextMenu(func(m *ui.Menu) {
		if m.Item(tl(onOff(active, "退出标签页模式", "开启标签页模式"))).Chosen() {
			a.toggleBrowserMode()
		}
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
			if m.Item(tl("新建标签页")).Chosen() {
				a.openNewBrowserTab()
			}
		}
	})
	if btn.Clicked() {
		a.toggleBrowserMode()
	}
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

func (a *app) browserWrapContent(c *ui.Context, inner func()) {
	if !a.browser.on {
		inner()
		return
	}
	if len(a.browser.tabs) == 0 {
		a.browserBootstrapInitialTab()
	}
	if a.browserTopBarVisible(c) {
		ui.Column(c.Key("browser-shell-top")).Fill().Children(func() {
			a.browserTopTabBar(c)
			ui.Box(c.Key("browser-stage")).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(inner)
		})
		return
	}
	if a.browserSideBarDocked(c) {
		ui.Row(c.Key("browser-shell-side")).Fill().AlignItems(ui.Stretch).Children(func() {
			a.browserSideTabBar(c)
			ui.Box(c.Key("browser-stage")).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(inner)
		})
		return
	}
	ui.Box(c.Key("browser-stage")).Fill().Clip().Children(inner)
}

func (a *app) browserTopTabBar(c *ui.Context) {
	rightPad := windowTitleBarRight(c) + 8
	ui.Row(c.Key("browser-topbar")).Height(browserTopBarHeight).
		Padding(0, rightPad, 0, brandBarLeft()).Gap(6).
		AlignItems(ui.Center).Background(pal.raised).DragWindow().Children(func() {
		for _, tab := range a.browser.tabs {
			if tab == nil {
				continue
			}
			t := tab
			active := t.id == a.browser.activeID
			pill := ui.ButtonBase(c.Key("btab")).Row().Height(30).Padding(0, 10).Gap(6).Radius(8).
				AlignItems(ui.Center).FocusRing(false).
				Background(onOff(active, pal.bg, ui.Transparent)).
				Label(a.browserTabTitle(t))
			pill.Children(func() {
				ui.Text(c, a.browserTabTitle(t)).FontSize(12.5).FontWeight(onOff(active, 600, 500)).
					TextColor(onOff(active, pal.strong, pal.muted)).SingleLine().MaxWidth(160)
			})
			if pill.Clicked() {
				a.activateBrowserTab(t.id)
			}
		}
		if iconButton(c.Key("browser-new-tab"), iconPlus, 15, pal.muted, "新建标签页").Clicked() {
			a.openNewBrowserTab()
		}
	})
}

func (a *app) browserSideTabBar(c *ui.Context) {
	ui.Column(c.Key("browser-sidebar")).Width(browserSideBarWidth).Padding(12, 8).Gap(6).
		Background(pal.raised).Children(func() {
		if ui.Button(c.Key("browser-side-new"), tl("新建标签页")).Clicked() {
			a.openNewBrowserTab()
		}
		for _, tab := range a.browser.tabs {
			if tab == nil {
				continue
			}
			t := tab
			active := t.id == a.browser.activeID
			row := ui.ButtonBase(c.Key("bstab")).Row().Height(32).Padding(0, 10).Radius(8).
				AlignItems(ui.Center).FocusRing(false).
				Background(onOff(active, pal.bg, ui.Transparent)).
				Label(a.browserTabTitle(t))
			row.Children(func() {
				ui.Text(c, a.browserTabTitle(t)).FontSize(13).TextColor(onOff(active, pal.strong, pal.muted)).SingleLine()
			})
			if row.Clicked() {
				a.activateBrowserTab(t.id)
			}
		}
	})
}
