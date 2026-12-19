package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// browser_tabs_newtab.go renders the Browser New Tab Page (Omnibox URL / search
// input with platform prefix chips, 10+ platform quick launch card grid with
// middle-click background opening, and recent cross-platform history strip).

type browserOmniboxChip struct {
	key    string
	label  string
	prefix string
}

var browserOmniboxChips = []browserOmniboxChip{
	{key: "all", label: "全部", prefix: ""},
	{key: "bili", label: "B站 b:", prefix: "b: "},
	{key: "yt", label: "YouTube yt:", prefix: "yt: "},
	{key: "dy", label: "抖音 dy:", prefix: "dy: "},
	{key: "hg", label: "红果 hg:", prefix: "hg: "},
	{key: "fq", label: "番茄 fq:", prefix: "fq: "},
}

func browserStripOmniboxPrefix(raw string) (matchedPrefix, rest string) {
	trimmed := strings.TrimLeft(raw, " \t")
	lower := strings.ToLower(trimmed)
	for _, ch := range browserOmniboxChips {
		if ch.prefix == "" {
			continue
		}
		tok := strings.TrimSpace(ch.prefix) // e.g. "b:"
		if strings.HasPrefix(lower, tok) {
			return ch.prefix, strings.TrimLeft(trimmed[len(tok):], " \t")
		}
	}
	return "", trimmed
}

func (a *app) browserLaunchModeInTab(t *browserTab, mode appMode) {
	if t == nil {
		return
	}
	t.kind = browserTabMode
	t.mode = mode
	if mode.isPlugin() {
		t.pluginID = a.resolvePluginID(mode)
	} else {
		t.pluginID = ""
	}
	a.browser.switching = true
	a.changeMainMode(mode, false)
	a.browser.switching = false
	a.redraw()
}

func (a *app) browserNewTabView(c *ui.Context) {
	t := a.browserActiveTab()
	if t == nil {
		return
	}
	roomW, _ := a.roomSize(c)
	omniW := max(float32(280), min(float32(600), roomW-48))
	gridW := max(float32(300), min(float32(920), roomW-56))

	ui.Scroll(c.Key("browser-newtab")).Fill().Background(pal.bg).Children(func() {
		ui.Column(c.Key("browser-newtab-inner")).FillWidth().Padding(36, 28, 44, 28).Gap(22).
			AlignItems(ui.Center).Children(func() {
			// Header
			ui.Column(c.Key("browser-newtab-head")).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconCompass).Size(22, 22).TextColor(pal.accent)
					ui.Text(c, tl("新标签页")).FontSize(24).FontWeight(700).TextColor(pal.strong)
				})
				ui.Text(c, tl("搜索全站内容、粘贴视频链接，或快速启动任意平台")).FontSize(13).TextColor(pal.muted)
			})

			// Omnibox & Prefix Chips
			ui.Column(c.Key("browser-omnibox-section")).Width(omniW).Gap(10).AlignItems(ui.Center).Children(func() {
				focused := c.Focused(t.omniboxBox)
				omniBar := ui.Row(c.Key("browser-omnibox-bar")).FillWidth().Height(44).
					Padding(0, 6, 0, 14).Gap(8).Radius(14).AlignItems(ui.Center).
					Background(onOff(focused, pal.searchFocus, pal.searchTint)).
					Border(1, onOff(focused, pal.focusBorder, pal.searchBorder)).
					Shadow(0, 6, 20, -8, pal.searchShadow)

				omniBar.Children(func() {
					ui.Icon(c, iconSearch).Size(16, 16).TextColor(onOff(focused, pal.accent, pal.muted)).Shrink(0)
					in := ui.TextInputBase(c.Key("browser-omnibox"), &t.omnibox).Bind(&t.omniboxBox).
						Grow(1).Shrink(1).MinWidth(0).FontSize(14).
						TextColor(pal.text).PlaceholderColor(pal.faint).
						Placeholder(tl("输入关键词搜索或粘贴视频链接")).Label(tl("地址与搜索栏"))
					if t.focusOmni {
						t.focusOmni = false
						in.Focus()
					}
					if in.Submitted() {
						a.browserOpenOmnibox(t.omnibox, false)
					}
					if t.omnibox != "" {
						if iconButton(c.Key("browser-omnibox-clear"), iconClose, 12, pal.muted, "清空搜索").Tooltip(tl("清空搜索")).Clicked() {
							t.omnibox = ""
							in.Focus()
						}
					}
					goBtn := ui.ButtonBase(c.Key("browser-omnibox-go")).Size(32, 32).Radius(10).Center().
						FocusRing(false).Label(tl("前往或搜索")).Tooltip(tl("前往或搜索"))
					goBtn.Background(onOff(goBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
					goBtn.Children(func() {
						ui.Icon(c, iconBrowserGo).Size(15, 15).TextColor(white)
					})
					if goBtn.Clicked() {
						a.browserOpenOmnibox(t.omnibox, false)
					}
				})

				activePrefix, rest := browserStripOmniboxPrefix(t.omnibox)
				ui.Row(c.Key("browser-omnibox-chips")).Wrap().Gap(6).Justify(ui.Center).Children(func() {
					for _, chip := range browserOmniboxChips {
						ch := chip
						selected := activePrefix == ch.prefix
						b := ui.ButtonBase(c.Key("browser-chip-"+ch.key)).Height(26).Padding(0, 10).Radius(999).
							Center().FocusRing(false).Label(tl(ch.label))
						switch {
						case selected:
							b.Background(pal.accent.Alpha(0.16)).Border(1, pal.accent.Alpha(0.45))
						case b.Hovered():
							b.Background(pal.pillHoverBg).Border(1, pal.cardHoverBd)
						default:
							b.Background(pal.pillBg).Border(1, pal.pillBorder)
						}
						b.Children(func() {
							ui.Text(c, tl(ch.label)).FontSize(12).FontWeight(onOff(selected, 600, 500)).
								TextColor(onOff(selected, pal.accent, pal.muted)).SingleLine()
						})
						if b.Clicked() {
							if ch.prefix == "" {
								t.omnibox = rest
							} else {
								t.omnibox = ch.prefix + rest
							}
							t.focusOmni = true
							c.Resolve(t.omniboxBox).Focus()
						}
					}
				})
			})

			// Platform Quick-Launch Cards Grid
			ui.Column(c.Key("browser-newtab-platforms")).Width(gridW).Gap(10).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, tl("快速启动")).FontSize(13).FontWeight(600).TextColor(pal.muted).Grow(1)
					ui.Text(c, tl("中键点击可在后台新标签页打开")).FontSize(11.5).TextColor(pal.faint)
				})
				cols := max(2, min(5, int((gridW+10)/172)))
				cardW := (gridW - float32(cols-1)*10) / float32(cols)

				ui.Row(c.Key("browser-newtab-modes")).FillWidth().Wrap().Gap(10).Children(func() {
					for _, m := range a.modes.shown() {
						mode := m
						title := tl(a.modeTitle(mode))
						about := a.modeAboutOf(mode)
						sub := tl(about.sub)

						card := ui.ButtonBase(c.Key("nt-"+mode.String())).Row().Width(cardW).Height(64).
							Padding(10, 12).Gap(10).Radius(12).AlignItems(ui.Center).
							FocusRing(false).Label(rawStr(title))
						hovered := card.Hovered()
						card.Background(onOff(hovered, pal.pillHoverBg, pal.raised)).
							Border(1, onOff(hovered, pal.cardHoverBd, pal.cardBorder))

						card.HandleInput(func(ev ui.InputEvent) bool {
							if ev.Kind == ui.InputPointerDown && ev.Button == 2 {
								a.autoScroll.stop()
								a.openModeBrowserTab(mode, true)
								return true
							}
							return false
						})
						card.ContextMenu(func(menu *ui.Menu) {
							if menu.Item(tl("在当前标签页打开")).Chosen() {
								a.browserLaunchModeInTab(t, mode)
							}
							if menu.Item(tl("在后台新标签页打开")).Chosen() {
								a.openModeBrowserTab(mode, true)
							}
						})

						card.Children(func() {
							if bmp := a.modeLogo(mode); bmp != nil {
								ui.Image(c, bmp).Size(32, 32).Radius(8).Fit(ui.Contain).Shrink(0)
							} else {
								ui.Box(c).Size(32, 32).Radius(8).Background(pal.hover).Center().Shrink(0).Children(func() {
									ui.Icon(c, iconCompass).Size(16, 16).TextColor(pal.muted)
								})
							}
							ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
								ui.Text(c, rawStr(title)).FontSize(13.5).FontWeight(600).
									TextColor(pal.strong).SingleLine()
								if sub != "" {
									ui.Text(c, rawStr(sub)).FontSize(11.5).TextColor(pal.muted).SingleLine()
								}
							})
						})
						if card.Clicked() {
							a.browserLaunchModeInTab(t, mode)
						}
					}
				})
			})

			// Recent Cross-Platform History Strip
			if a.hub != nil {
				if recent := a.hub.Recent(6); len(recent) > 0 {
					ui.Column(c.Key("browser-newtab-recent-sec")).Width(gridW).Gap(10).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Text(c, tl("最近观看与阅读")).FontSize(13).FontWeight(600).TextColor(pal.muted).Grow(1)
							allBtn := ui.ButtonBase(c.Key("browser-newtab-history-all")).Padding(2, 8).Radius(6).
								FocusRing(false).Label(tl("查看全部"))
							if allBtn.Hovered() {
								allBtn.Background(pal.hover)
							}
							allBtn.Children(func() {
								ui.Text(c, tl("查看全部")).FontSize(12).TextColor(pal.accent)
							})
							if allBtn.Clicked() {
								a.openHubHistory()
							}
						})
						rCols := max(2, min(3, int((gridW+10)/260)))
						rCardW := (gridW - float32(rCols-1)*10) / float32(rCols)

						ui.Row(c.Key("browser-newtab-recent")).FillWidth().Wrap().Gap(10).Children(func() {
							for idx, item := range recent {
								it := item
								itemTitle := strings.TrimSpace(it.Title)
								if itemTitle == "" {
									itemTitle = it.ID
								}
								srcLabel := tl(a.hubSourceLabel(it.Source))
								srcColor := a.hubSourceColor(it.Source)
								meta := strings.TrimSpace(it.Author)
								if it.Episode > 0 {
									ep := fmt.Sprintf("EP %d", it.Episode)
									if meta != "" {
										meta = meta + " · " + ep
									} else {
										meta = ep
									}
								}

								rc := ui.ButtonBase(c.Key(fmt.Sprintf("nt-rec-%d", idx))).Column().
									Width(rCardW).Height(62).Padding(10, 12).Gap(5).Radius(11).
									FocusRing(false).Label(rawStr(itemTitle))
								hovered := rc.Hovered()
								rc.Background(onOff(hovered, pal.pillHoverBg, pal.raised)).
									Border(1, onOff(hovered, pal.cardHoverBd, pal.cardBorder))
								rc.Children(func() {
									ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
										ui.Box(c).Size(7, 7).Radius(4).Background(srcColor).Shrink(0)
										ui.Text(c, rawStr(srcLabel)).FontSize(11).FontWeight(600).
											TextColor(pal.muted).SingleLine()
										if meta != "" {
											ui.Text(c, rawStr(meta)).FontSize(11).TextColor(pal.faint).
												SingleLine().Grow(1).Shrink(1).MinWidth(0)
										}
									})
									ui.Text(c, rawStr(itemTitle)).FontSize(13).FontWeight(500).
										TextColor(pal.strong).SingleLine()
								})
								if rc.Clicked() {
									a.hubOpenItem(it)
								}
							}
						})
					})
				}
			}
		})
	})
}
