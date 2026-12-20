package app

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/plugin"
)

const insGridCoverEdge = 480

var (
	iconInsHome         = strokeIcon(`<path d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5.5v-6.5h-5V21H4a1 1 0 0 1-1-1z"/>`)
	iconInsBookmark     = strokeIcon(`<path d="M6 3h12a1 1 0 0 1 1 1v17l-7-4.5L5 21V4a1 1 0 0 1 1-1z"/>`)
	iconInsBookmarkFill = fillIcon(`<path d="M6 3h12a1 1 0 0 1 1 1v17l-7-4.5L5 21V4a1 1 0 0 1 1-1z"/>`)
	iconInsReels        = strokeIcon(`<rect x="3" y="3" width="18" height="18" rx="4"/><path d="M3 8.5h18"/><path d="m8.5 3 2.5 5.5"/><path d="m14.5 3 2.5 5.5"/><path d="m10 11.5 5 3-5 3z"/>`)

	insBlue     = ui.Hex("#0095F6")
	insLikeRed  = ui.Hex("#FF3040")
	insRingFrom = ui.Hex("#FEDA75")
	insRingTo   = ui.Hex("#D62976")
)

func isInsPlugin(p *pluginApp) bool {
	return p != nil && p.id == "ins"
}

func insCoverCacheKey(raw string) string {
	if !strings.Contains(raw, "cdninstagram.com/") && !strings.Contains(raw, "fbcdn.net/") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Path == "" {
		return raw
	}
	return "@inscover:" + u.Path + ":" + u.Query().Get("stp")
}

func insCardIsMulti(card plugin.CatalogCard) bool {
	return strings.Contains(card.Remarks, "图") || strings.Contains(card.Remarks, "合集")
}

func insCardIsVideo(card plugin.CatalogCard) bool {
	return card.Playable || card.ContentKind != plugin.ContentKindGallery
}

func insCardHandle(card plugin.CatalogCard) string {
	var actor string
	if len(card.Actors) > 0 {
		actor = strings.TrimSpace(card.Actors[0])
	}
	return strings.TrimPrefix(pluginFirstNonEmpty(actor, card.AuthorID), "@")
}

func insParseCount(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func insRelativeTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	d := time.Since(time.UnixMilli(ms))
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return tl("刚刚")
	case d < time.Hour:
		return tl(fmt.Sprintf("%d分钟", int(d.Minutes())))
	case d < 24*time.Hour:
		return tl(fmt.Sprintf("%d小时", int(d.Hours())))
	case d < 7*24*time.Hour:
		return tl(fmt.Sprintf("%d天", int(d.Hours()/24)))
	case d < 52*7*24*time.Hour:
		return tl(fmt.Sprintf("%d周", int(d.Hours()/(24*7))))
	default:
		return tl(fmt.Sprintf("%d年", max(1, int(d.Hours()/(24*365)))))
	}
}

func (a *app) pluginInsStoryAvatar(c *ui.Context, p *pluginApp, avatarURL, name string, size float32, showRing bool) {
	if !showRing {
		a.pluginAvatar(c, p, avatarURL, name, size)
		return
	}
	ringGap := onOff(size >= 80, float32(4), 2)
	ringBorder := onOff(size >= 80, float32(4), 3)
	innerSize := size + ringGap
	outerSize := innerSize + ringBorder
	ui.Box(c).Size(outerSize, outerSize).Radius(outerSize/2).Center().
		Gradient(insRingFrom, insRingTo, 45).Children(func() {
		ui.Box(c).Size(innerSize, innerSize).Radius(innerSize/2).Center().
			Background(pal.bg).Children(func() {
			a.pluginAvatar(c, p, avatarURL, name, size)
		})
	})
}

func insMeTabIcon(val string) *ui.SVG {
	switch val {
	case "saved":
		return iconInsBookmark
	case "liked":
		return iconHeart
	default:
		return iconGridDense
	}
}

func (a *app) pluginInsWaterfallView(c *ui.Context, p *pluginApp) {
	ch, ok := p.waterfallChannel()
	if !ok {
		return
	}
	inset, innerW := a.pluginWaterfallInner(c, p)
	a.pluginEnsureEmojis(p)
	prefix := "pl-" + p.id + "-wf"
	l := p.waterfallList(ch)
	_, tabs := waterfallTabs(ch)
	cur := p.waterfallTab(ch)
	owner := ch.ID + "\x00" + cur
	if p.wf.scrollOwner != owner {
		p.wf.scrollOwner = owner
		p.wf.scroll = ui.ScrollState{}
	}

	a.registerBackToTopScroll(&p.wf.scroll)
	ui.Scroll(c.Key(prefix+"-scroll:"+owner)).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(18).
		TrackScroll(&p.wf.scroll).Children(func() {
		switch ch.ID {
		case "home":
			a.pluginInsHomeView(c, p, ch, l, tabs, cur, prefix, owner, innerW)
		case "video":
			a.pluginInsReelsView(c, p, ch, l, prefix, owner, innerW)
		case "me":
			a.pluginInsMeView(c, p, ch, l, tabs, cur, prefix, owner, innerW)
		default:
			a.pluginInsExploreView(c, p, ch, l, tabs, cur, prefix, owner, innerW)
		}
	})
}

func (a *app) pluginInsEmptyState(c *ui.Context, p *pluginApp, ch plugin.ChannelSpec, l *pluginCardList, key string) bool {
	if len(l.items) > 0 {
		return false
	}
	if pluginGuestRefused(p, l) {
		a.pluginWaterfallFoot(c, p, key, l, nil)
		return true
	}
	a.pluginErrorBanner(c, key, l.err, func() { a.pluginWaterfallLoad(p, ch, false) })
	switch {
	case l.loading || !l.loaded && l.err == "":
		ui.Text(c, tl("正在加载帖子…")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
	case l.loaded:
		ui.Text(c, tl("暂无帖子")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
	}
	return true
}

func (a *app) pluginInsHomeView(c *ui.Context, p *pluginApp, ch plugin.ChannelSpec, l *pluginCardList, tabs []plugin.FilterOption, cur, prefix, owner string, innerW float32) {
	colW := min(float32(490), innerW)
	ui.Column(c.Key(prefix + "-home-wrap")).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c.Key(prefix + "-home-col")).Width(colW).Gap(12).Children(func() {
			if len(tabs) > 0 {
				ui.Column(c.Key(prefix + "-home-tabs")).FillWidth().Children(func() {
					ui.Row(c).Height(40).Gap(24).AlignItems(ui.Stretch).Children(func() {
						for _, opt := range tabs {
							on := opt.Value == cur
							label := pluginFirstNonEmpty(opt.Label, opt.Value)
							b := ui.ButtonBase(c.Key(prefix + "-tab:" + ch.ID + ":" + opt.Value)).Column().Height(40).
								Justify(ui.SpaceBetween).AlignItems(ui.Center).FocusRing(false).Label(rawStr(label))
							hovered := b.Hovered()
							b.Children(func() {
								ui.Box(c).Height(2)
								rawText(c, label).FontSize(14.5).FontWeight(onOff(on, 700, 500)).
									TextColor(onOff(on, pal.strong, onOff(hovered, pal.text, pal.muted))).SingleLine()
								ui.Box(c).FillWidth().Height(2).Radius(1).Background(onOff(on, pal.strong, ui.Transparent))
							})
							switch {
							case b.Clicked() && on:
								a.pluginWaterfallRefresh(p, ch)
							case b.Clicked():
								if p.wf.tab == nil {
									p.wf.tab = map[string]string{}
								}
								p.wf.tab[ch.ID] = opt.Value
								a.pluginEnsureLoadedFor(p)
							}
						}
					})
					ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
				})
			}

			if a.pluginInsEmptyState(c, p, ch, l, prefix+":"+owner) {
				return
			}
			for i, card := range l.items {
				a.pluginInsFeedArticle(c, p, fmt.Sprintf("%s-feed:%d:%s", prefix, i, card.ID), card, colW, l)
			}
			a.pluginWaterfallFoot(c, p, prefix+":"+owner, l, func() { a.pluginWaterfallLoad(p, ch, true) })
		})
	})
}

func (a *app) pluginInsFeedArticle(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, colW float32, from *pluginCardList) {
	handle := insCardHandle(card)
	who := plugin.NoteUser{
		ID:    pluginFirstNonEmpty(card.AuthorID, handle),
		Name:  handle,
		Token: pluginFirstNonEmpty(card.AuthorToken, handle),
	}
	st := p.noteState(card.ID, &plugin.NoteSocial{
		AuthorID:     card.AuthorID,
		AuthorName:   handle,
		AuthorAvatar: card.AvatarURL,
		AuthorToken:  card.AuthorToken,
		Location:     card.Area,
		Likes:        int64(card.HeatValue),
		Comments:     insParseCount(card.Score),
	})
	selfID := strings.TrimSpace(p.authInfo.UserID)
	selfNick := strings.TrimSpace(p.authInfo.Nickname)
	isSelf := p.authInfo.SignedIn && ((selfID != "" && (selfID == card.AuthorID || selfID == handle)) ||
		(selfNick != "" && strings.EqualFold(selfNick, handle)))

	ui.Column(c.Key(key)).Width(colW).Children(func() {
		ui.Row(c.Key(key+"-head")).Padding(10, 2).Gap(10).AlignItems(ui.Center).Children(func() {
			a.pluginPersonButton(c, p, key+":who", who, func(over bool) {
				a.pluginInsStoryAvatar(c, p, card.AvatarURL, handle, 36, true)
				ui.Column(c).Gap(1).Shrink(1).MinWidth(0).Children(func() {
					ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
						rawText(c, handle).FontSize(13.5).FontWeight(600).
							TextColor(onOff(over, pal.text, pal.strong)).SingleLine().Shrink(1).MinWidth(0)
						if rel := insRelativeTime(card.ReadAt); rel != "" {
							rawText(c, " · "+rel).FontSize(12.5).TextColor(pal.muted).SingleLine()
						}
					})
					if loc := strings.TrimSpace(card.Area); loc != "" {
						rawText(c, loc).FontSize(12).TextColor(pal.muted).SingleLine().Shrink(1).MinWidth(0)
					}
				})
			})
			ui.Box(c).Grow(1)
			if p.hasCap(plugin.CapInteract) && !isSelf && st != nil && !st.social.Following {
				fb := ui.ButtonBase(c.Key(key + ":follow")).Height(28).PaddingX(10).Radius(6).
					Center().FocusRing(false).Label(tl("关注"))
				if fb.Hovered() {
					fb.Background(pal.hover)
				}
				fb.Children(func() {
					ui.Text(c, tl("关注")).FontSize(13.5).FontWeight(600).TextColor(insBlue).SingleLine()
				})
				if fb.Clicked() {
					a.pluginInteract(p, st, card.ID, plugin.InteractFollow)
				}
			}
		})

		aspect := float32(card.PosterAspect)
		if aspect <= 0 {
			aspect = 0.8
		} else {
			aspect = max(float32(0.8), min(float32(1.91), aspect))
		}
		title := pluginFirstNonEmpty(card.Title, card.Description, card.ID)
		mediaBtn := ui.ButtonBase(c.Key(key+":media")).Width(colW).Height(colW/aspect).Radius(4).Clip().
			Background(pal.well).Border(1, pal.hairline).Center().FocusRing(false).Label(rawStr(title))
		a.coverMenu(mediaBtn, p.img, card.PosterURL, p.id, title, card.ID)
		hovered := mediaBtn.Hovered()
		mediaBtn.Children(func() {
			if p.img != nil && card.PosterURL != "" {
				if bmp := p.img.getKeyed(insCoverCacheKey(card.PosterURL), card.PosterURL, coverEdge); bmp != nil {
					ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade).PassThrough()
				}
			}
			if insCardIsMulti(card) {
				ui.Row(c).Absolute().Top(10).Right(10).Height(24).PaddingX(8).Gap(4).Radius(12).
					AlignItems(ui.Center).Background(ui.RGBA(0, 0, 0, 0.56)).PassThrough().Children(func() {
					ui.Icon(c, iconImages).Size(13, 13).TextColor(white)
					rawText(c, strings.TrimSpace(card.Remarks)).FontSize(11).FontWeight(600).TextColor(white).SingleLine()
				})
			} else if insCardIsVideo(card) {
				ui.Box(c).Absolute().Top(10).Right(10).Size(28, 28).Radius(14).Center().
					Background(ui.RGBA(0, 0, 0, 0.52)).PassThrough().Children(func() {
					ui.Icon(c, iconInsReels).Size(15, 15).TextColor(white)
				})
				if hovered {
					ui.Box(c).Absolute().Size(48, 48).Radius(24).Center().
						Background(ui.RGBA(0, 0, 0, 0.48)).PassThrough().Children(func() {
						ui.Icon(c, iconPlay).Size(20, 20).TextColor(white)
					})
				}
			}
		})
		if mediaBtn.Clicked() {
			p.wf.seq = from
			a.pluginOpenCardFor(p, card)
		}

		ui.Row(c.Key(key+"-actions")).Padding(10, 2, 4, 2).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				likeBtn := ui.ButtonBase(c.Key(key + ":like")).Row().Gap(5).AlignItems(ui.Center).FocusRing(false).Label(tl("赞"))
				likeBtn.Children(func() {
					ui.Icon(c, onOff(st.social.Liked, iconHeartFill, iconHeart)).Size(23, 23).
						TextColor(onOff(st.social.Liked, insLikeRed, pal.strong)).
						AnimatePose(ui.Pose{Scale: onOff(likeBtn.Pressed(), float32(0.88), 1)}, ui.Snappy)
					if st.social.Likes > 0 {
						rawText(c, fqFormatCompactCount(st.social.Likes)).FontSize(13.5).FontWeight(600).TextColor(pal.strong).SingleLine()
					}
				})
				if likeBtn.Clicked() && p.hasCap(plugin.CapInteract) {
					a.pluginInteract(p, st, card.ID, plugin.InteractLike)
				}

				cmBtn := ui.ButtonBase(c.Key(key + ":comment")).Row().Gap(5).AlignItems(ui.Center).FocusRing(false).Label(tl("评论"))
				cmBtn.Children(func() {
					ui.Icon(c, iconCommentLine).Size(22, 22).TextColor(pal.strong)
					if st.social.Comments > 0 {
						rawText(c, fqFormatCompactCount(st.social.Comments)).FontSize(13.5).FontWeight(600).TextColor(pal.strong).SingleLine()
					}
				})
				if cmBtn.Clicked() {
					p.wf.seq = from
					a.pluginOpenCardFor(p, card)
				}
			})
			ui.Box(c).Grow(1)
			saveBtn := ui.ButtonBase(c.Key(key + ":save")).Center().FocusRing(false).Label(tl("收藏"))
			saveBtn.Children(func() {
				ui.Icon(c, onOff(st.social.Collected, iconInsBookmarkFill, iconInsBookmark)).Size(22, 22).
					TextColor(pal.strong).
					AnimatePose(ui.Pose{Scale: onOff(saveBtn.Pressed(), float32(0.88), 1)}, ui.Snappy)
			})
			if saveBtn.Clicked() && p.hasCap(plugin.CapInteract) {
				a.pluginInteract(p, st, card.ID, plugin.InteractCollect)
			}
		})

		ui.Column(c.Key(key+"-meta")).Padding(2, 2, 12, 2).Gap(4).Children(func() {
			if st.social.Likes > 0 {
				ui.Text(c, tl(fmt.Sprintf("%s次赞", fqFormatCompactCount(st.social.Likes)))).
					FontSize(13.5).FontWeight(600).TextColor(pal.strong)
			}
			if caption := pluginFirstNonEmpty(card.Description, card.Title); caption != "" {
				var spans []ui.Span
				if handle != "" {
					spans = append(spans, ui.Span{Text: handle + " ", Size: 13.5, Weight: 600, Color: pal.strong})
				}
				spans = append(spans, ui.Span{Text: caption, Size: 13.5, Color: pal.text})
				ui.RichText(c, spans...).FontSize(13.5).LineHeight(1.45).MaxLines(3).
					Label(rawStr(strings.TrimSpace(handle + " " + caption)))
			}
			if st.social.Comments > 0 {
				cmLbl := fmt.Sprintf("查看全部 %s 条评论", fqFormatCompactCount(st.social.Comments))
				viewCm := ui.ButtonBase(c.Key(key + ":viewcm")).FocusRing(false).Label(tl(cmLbl))
				viewCm.Children(func() {
					ui.Text(c, tl(cmLbl)).FontSize(13).TextColor(onOff(viewCm.Hovered(), pal.text, pal.muted))
				})
				if viewCm.Clicked() {
					p.wf.seq = from
					a.pluginOpenCardFor(p, card)
				}
			}
		})
		ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
	})
}

func (a *app) pluginInsExploreView(c *ui.Context, p *pluginApp, ch plugin.ChannelSpec, l *pluginCardList, tabs []plugin.FilterOption, cur, prefix, owner string, innerW float32) {
	gridW := min(float32(975), innerW)
	cols := onOff(gridW >= 820, 4, 3)
	ui.Column(c.Key(prefix + "-explore-wrap")).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c.Key(prefix + "-explore-col")).Width(gridW).Gap(14).Children(func() {
			if len(tabs) > 0 {
				ui.Row(c.Key(prefix + "-tabs")).Gap(6).AlignItems(ui.Center).Wrap().Children(func() {
					for _, opt := range tabs {
						on := opt.Value == cur
						label := pluginFirstNonEmpty(opt.Label, opt.Value)
						b := ui.ButtonBase(c.Key(prefix + "-tab:" + ch.ID + ":" + opt.Value)).Height(34).PaddingX(14).Radius(17).
							AlignItems(ui.Center).FocusRing(false).Label(rawStr(label))
						hovered := b.Hovered()
						b.Background(onOff(on, pal.well, onOff(hovered, pal.hover, ui.Transparent))).Children(func() {
							rawText(c, label).FontSize(14).FontWeight(onOff(on, 600, 400)).
								TextColor(onOff(on, pal.strong, pal.muted)).SingleLine()
						})
						switch {
						case b.Clicked() && on:
							a.pluginWaterfallRefresh(p, ch)
						case b.Clicked():
							if p.wf.tab == nil {
								p.wf.tab = map[string]string{}
							}
							p.wf.tab[ch.ID] = opt.Value
							a.pluginEnsureLoadedFor(p)
						}
					}
				})
			}
			if a.pluginInsEmptyState(c, p, ch, l, prefix+":"+owner) {
				return
			}
			a.pluginInsMediaGrid(c, p, prefix+"-explore-grid:"+owner, l, l.items, gridW, cols, 3)
			a.pluginWaterfallFoot(c, p, prefix+":"+owner, l, func() { a.pluginWaterfallLoad(p, ch, true) })
		})
	})
}

func (a *app) pluginInsReelsView(c *ui.Context, p *pluginApp, ch plugin.ChannelSpec, l *pluginCardList, prefix, owner string, innerW float32) {
	gridW := min(float32(975), innerW)
	ui.Column(c.Key(prefix + "-reels-wrap")).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c.Key(prefix + "-reels-col")).Width(gridW).Gap(16).Children(func() {
			ui.Row(c.Key(prefix + "-reels-head")).AlignItems(ui.Center).Gap(10).Children(func() {
				rawText(c, "Reels").FontSize(18).FontWeight(700).TextColor(pal.strong)
				ui.Box(c).Grow(1)
				hasItems := len(l.items) > 0
				playBtn := ui.ButtonBase(c.Key(prefix + "-reels-playall")).Height(32).PaddingX(14).Gap(6).Radius(16).
					Row().AlignItems(ui.Center).FocusRing(false).Label(tl("连续播放")).Disabled(!hasItems)
				playBtn.Background(onOff(!hasItems, insBlue.Alpha(0.4), onOff(playBtn.Hovered(), insBlue.Alpha(0.88), insBlue)))
				playBtn.Children(func() {
					ui.Icon(c, iconPlay).Size(12, 12).TextColor(white)
					ui.Text(c, tl("连续播放")).FontSize(13).FontWeight(600).TextColor(white).SingleLine()
				})
				if playBtn.Clicked() && hasItems {
					p.wf.seq = l
					a.pluginOpenCardFor(p, l.items[0])
				}
				a.pluginRefreshBtn(c, prefix+"-reels-refresh", l.loading, func() { a.pluginWaterfallRefresh(p, ch) })
			})

			if a.pluginInsEmptyState(c, p, ch, l, prefix+":"+owner) {
				return
			}
			a.pluginInsReelsGrid(c, p, prefix+"-reels-grid:"+owner, l, gridW)
			a.pluginWaterfallFoot(c, p, prefix+":"+owner, l, func() { a.pluginWaterfallLoad(p, ch, true) })
		})
	})
}

func (a *app) pluginInsReelsGrid(c *ui.Context, p *pluginApp, key string, l *pluginCardList, gridW float32) {
	cols := onOff(gridW >= 780, 4, 3)
	gap := float32(4)
	tileW := (gridW - gap*float32(cols-1)) / float32(cols)
	tileH := tileW * 16.0 / 9.0
	cards := l.items

	ui.Column(c.Key(key)).Width(gridW).Gap(gap).Children(func() {
		for i := 0; i < len(cards); i += cols {
			end := min(len(cards), i+cols)
			ui.Row(c.Key(fmt.Sprintf("%s:r:%d", key, i))).Gap(gap).AlignItems(ui.Start).Children(func() {
				for j := i; j < end; j++ {
					card := cards[j]
					title := pluginFirstNonEmpty(card.Title, card.Description, card.ID)
					handle := insCardHandle(card)
					btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s:%d:%s", key, j, card.ID))).
						Width(tileW).Height(tileH).Radius(6).Clip().Background(pal.well).
						FocusRing(false).Label(rawStr(title))
					a.coverMenu(btn, p.img, card.PosterURL, p.id, title, card.ID)
					btn.Children(func() {
						if p.img != nil && card.PosterURL != "" {
							if bmp := p.img.getKeyed(insCoverCacheKey(card.PosterURL), card.PosterURL, insGridCoverEdge); bmp != nil {
								ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade).PassThrough()
							}
						}
						ui.Icon(c, iconInsReels).Size(16, 16).TextColor(white).Absolute().Top(8).Right(8).PassThrough()
						ui.Column(c).Absolute().Left(0).Right(0).Bottom(0).Padding(22, 10, 10, 10).Gap(3).
							Gradient(ui.RGBA(0, 0, 0, 0), ui.RGBA(0, 0, 0, 0.72), 180).PassThrough().Children(func() {
							if handle != "" {
								rawText(c, "@"+handle).FontSize(12.5).FontWeight(600).TextColor(white).SingleLine()
							}
							ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
								ui.Icon(c, iconHeartFill).Size(12, 12).TextColor(white)
								rawText(c, fqFormatCompactCount(int64(card.HeatValue))).FontSize(12).FontWeight(600).TextColor(white).SingleLine()
							})
						})
					})
					if btn.Clicked() {
						p.wf.seq = l
						a.pluginOpenCardFor(p, card)
					}
				}
			})
		}
	})
}

func (a *app) pluginInsMediaGrid(c *ui.Context, p *pluginApp, key string, seq *pluginCardList, cards []plugin.CatalogCard, gridW float32, cols int, gap float32) {
	if cols <= 0 {
		cols = 3
	}
	tileW := (gridW - gap*float32(cols-1)) / float32(cols)
	tileH := tileW * 4.0 / 3.0

	ui.Column(c.Key(key)).Width(gridW).Gap(gap).Children(func() {
		for i := 0; i < len(cards); i += cols {
			end := min(len(cards), i+cols)
			ui.Row(c.Key(fmt.Sprintf("%s:r:%d", key, i))).Gap(gap).AlignItems(ui.Start).Children(func() {
				for j := i; j < end; j++ {
					a.pluginInsGridTile(c, p, fmt.Sprintf("%s:%d:%s", key, j, cards[j].ID), cards[j], tileW, tileH, seq)
				}
			})
		}
	})
}

func (a *app) pluginInsGridTile(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, tileW, tileH float32, seq *pluginCardList) {
	title := pluginFirstNonEmpty(card.Title, card.Description, card.ID)
	btn := ui.ButtonBase(c.Key(key)).Width(tileW).Height(tileH).Radius(2).Clip().
		Background(pal.well).FocusRing(false).Label(rawStr(title))
	a.coverMenu(btn, p.img, card.PosterURL, p.id, title, card.ID)
	hovered := btn.Hovered()
	btn.Children(func() {
		if p.img != nil && card.PosterURL != "" {
			if bmp := p.img.getKeyed(insCoverCacheKey(card.PosterURL), card.PosterURL, insGridCoverEdge); bmp != nil {
				ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade).PassThrough()
			}
		}
		if insCardIsMulti(card) {
			ui.Icon(c, iconImages).Size(17, 17).TextColor(white).Absolute().Top(8).Right(8).PassThrough()
		} else if insCardIsVideo(card) {
			ui.Icon(c, iconInsReels).Size(17, 17).TextColor(white).Absolute().Top(8).Right(8).PassThrough()
		}
		if hovered {
			cmCount := insParseCount(card.Score)
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().
				Background(ui.RGBA(0, 0, 0, 0.42)).PassThrough().Children(func() {
				ui.Row(c).Gap(18).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, iconHeartFill).Size(17, 17).TextColor(white)
						rawText(c, fqFormatCompactCount(int64(card.HeatValue))).FontSize(14).FontWeight(700).TextColor(white).SingleLine()
					})
					if cmCount > 0 {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconComment).Size(16, 16).TextColor(white)
							rawText(c, fqFormatCompactCount(cmCount)).FontSize(14).FontWeight(700).TextColor(white).SingleLine()
						})
					}
				})
			})
		}
	})
	if btn.Clicked() {
		p.wf.seq = seq
		a.pluginOpenCardFor(p, card)
	}
}

func (a *app) pluginInsMeView(c *ui.Context, p *pluginApp, ch plugin.ChannelSpec, l *pluginCardList, tabs []plugin.FilterOption, cur, prefix, owner string, innerW float32) {
	gridW := min(float32(935), innerW)
	if p.authInfo.SignedIn && p.wf.insMeProf == nil {
		meName := pluginFirstNonEmpty(p.authInfo.Nickname, p.authInfo.UserID)
		p.wf.insMeProf = &pluginUserPage{
			who: plugin.NoteUser{
				ID:   pluginFirstNonEmpty(p.authInfo.Nickname, p.authInfo.UserID, "me"),
				Name: meName,
			},
		}
		a.pluginLoadUserProfile(p, p.wf.insMeProf)
	}

	ui.Column(c.Key(prefix + "-me-wrap")).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Column(c.Key(prefix + "-me-col")).Width(gridW).Gap(18).Children(func() {
			a.pluginInsProfileHead(c, p, prefix+":me", p.wf.insMeProf, len(l.items), true)

			if len(tabs) > 0 {
				ui.Column(c.Key(prefix + "-me-tabs")).FillWidth().Children(func() {
					ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
					ui.Row(c).FillWidth().Justify(ui.Center).Gap(36).AlignItems(ui.Stretch).Children(func() {
						for _, opt := range tabs {
							on := opt.Value == cur
							label := pluginFirstNonEmpty(opt.Label, opt.Value)
							b := ui.ButtonBase(c.Key(prefix + "-tab:" + ch.ID + ":" + opt.Value)).Column().Height(46).
								PaddingX(10).Justify(ui.SpaceBetween).AlignItems(ui.Center).FocusRing(false).Label(rawStr(label))
							hovered := b.Hovered()
							col := onOff(on, pal.strong, onOff(hovered, pal.text, pal.muted))
							b.Children(func() {
								ui.Box(c).FillWidth().Height(2).Background(onOff(on, pal.strong, ui.Transparent))
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, insMeTabIcon(opt.Value)).Size(14, 14).TextColor(col)
									rawText(c, label).FontSize(13).FontWeight(onOff(on, 600, 500)).TextColor(col).SingleLine()
								})
								ui.Box(c).Height(2)
							})
							switch {
							case b.Clicked() && on:
								a.pluginWaterfallRefresh(p, ch)
							case b.Clicked():
								if p.wf.tab == nil {
									p.wf.tab = map[string]string{}
								}
								p.wf.tab[ch.ID] = opt.Value
								a.pluginEnsureLoadedFor(p)
							}
						}
					})
				})
			}

			if a.pluginInsEmptyState(c, p, ch, l, prefix+":"+owner) {
				return
			}
			a.pluginInsMediaGrid(c, p, prefix+"-me-grid:"+owner, l, l.items, gridW, 3, 4)
			a.pluginWaterfallFoot(c, p, prefix+":"+owner, l, func() { a.pluginWaterfallLoad(p, ch, true) })
		})
	})
}

func (a *app) pluginInsProfileHead(c *ui.Context, p *pluginApp, key string, up *pluginUserPage, fallbackPosts int, own bool) {
	var prof *plugin.UserProfile
	var name, avatar, handle string
	if up != nil {
		prof = up.prof
		name = up.who.Name
		handle = up.who.ID
	}
	if prof != nil {
		name = pluginFirstNonEmpty(prof.Name, name)
		avatar = prof.Avatar
		handle = pluginFirstNonEmpty(prof.RedID, handle, name)
	}
	if own && handle == "" {
		handle = pluginFirstNonEmpty(p.authInfo.Nickname, p.authInfo.UserID)
	}
	handle = strings.TrimPrefix(strings.TrimSpace(handle), "@")

	ui.Row(c.Key(key+"-head")).Gap(44).Padding(16, 20, 8, 20).AlignItems(ui.Center).Children(func() {
		a.pluginInsStoryAvatar(c, p, avatar, pluginFirstNonEmpty(handle, name), 112, true)
		ui.Column(c).Gap(14).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
				rawText(c, pluginFirstNonEmpty(handle, name)).FontSize(20).FontWeight(600).
					TextColor(pal.strong).SingleLine().Shrink(1).MinWidth(0)
				if own {
					sb := ui.ButtonBase(c.Key(key + "-settings")).Height(32).PaddingX(16).Radius(8).
						Center().FocusRing(false).Label(tl("账号设置"))
					sb.Background(onOff(sb.Hovered(), pal.hover, pal.well))
					sb.Children(func() {
						ui.Text(c, tl("账号设置")).FontSize(13.5).FontWeight(600).TextColor(pal.strong).SingleLine()
					})
					if sb.Clicked() {
						a.pluginOpenAuth(p)
					}
				} else if prof != nil && up != nil && p.hasCap(plugin.CapInteract) && prof.ID != p.authInfo.UserID {
					target := plugin.UserList(up.who)
					st := p.noteState(target, &plugin.NoteSocial{Following: prof.Following})
					following := st.social.Following
					label := onOff(following, "已关注", "关注")
					fb := ui.ButtonBase(c.Key(key + "-follow")).Height(32).PaddingX(18).Radius(8).
						Center().FocusRing(false).Label(tl(label))
					fb.Background(onOff(following,
						onOff(fb.Hovered(), pal.hover, pal.well),
						onOff(fb.Hovered(), insBlue.Alpha(0.88), insBlue)))
					fb.Children(func() {
						ui.Text(c, tl(label)).FontSize(14).FontWeight(600).
							TextColor(onOff(following, pal.strong, white)).SingleLine()
					})
					if fb.Clicked() {
						a.pluginInteract(p, st, target, plugin.InteractFollow)
					}
				}
			})

			switch {
			case up != nil && prof == nil && up.err != "":
				a.pluginErrorBanner(c, key+":prof", up.err, func() { a.pluginLoadUserProfile(p, up) })
			case up != nil && prof == nil:
				ui.Text(c, tl("载入中…")).FontSize(13).TextColor(pal.muted)
			case prof != nil:
				postsCount := prof.Posts
				if postsCount == 0 {
					postsCount = int64(fallbackPosts)
				}
				ui.Row(c).Gap(28).AlignItems(ui.Center).Children(func() {
					for _, stat := range []struct {
						n     int64
						label string
					}{{postsCount, "帖子"}, {prof.Fans, "粉丝"}, {prof.Follows, "关注"}} {
						ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
							rawText(c, fqFormatCompactCount(stat.n)).FontSize(15).FontWeight(600).TextColor(pal.strong)
							ui.Text(c, tl(stat.label)).FontSize(14).TextColor(pal.text)
						})
					}
				})
				ui.Column(c).Gap(4).Children(func() {
					if prof.Name != "" {
						rawText(c, prof.Name).FontSize(14.5).FontWeight(600).TextColor(pal.strong)
					}
					if prof.Desc != "" {
						rawText(c, prof.Desc).FontSize(14).LineHeight(1.5).TextColor(pal.text).Selectable()
					}
				})
			}
		})
	})
}

func (a *app) pluginInsUserView(c *ui.Context, p *pluginApp, pg *pluginPage) {
	up, l := pg.user, pg.search
	inset, innerW := a.pluginWaterfallInner(c, p)
	gridW := min(float32(935), innerW)
	prefix := "pl-" + p.id + "-user:" + up.who.ID
	a.pluginEnsureEmojis(p)
	a.registerBackToTopScroll(&l.scroll)

	mediaTab := "posts"
	if v := p.wf.insUserMediaTab[up.who.ID]; v != "" {
		mediaTab = v
	}

	ui.Scroll(c.Key(prefix+"-scroll")).Grow(1).Padding(8, inset+barGutter, 28, inset).Gap(18).
		TrackScroll(&l.scroll).Children(func() {
		ui.Column(c.Key(prefix + "-wrap")).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Column(c.Key(prefix + "-col")).Width(gridW).Gap(18).Children(func() {
				a.pluginInsProfileHead(c, p, prefix, up, len(l.items), false)

				ui.Column(c.Key(prefix + "-tabs")).FillWidth().Children(func() {
					ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
					ui.Row(c).FillWidth().Justify(ui.Center).Gap(40).AlignItems(ui.Stretch).Children(func() {
						for _, tab := range []struct {
							id    string
							label string
							icon  *ui.SVG
						}{{"posts", "帖子", iconGridDense}, {"reels", "Reels", iconInsReels}} {
							on := mediaTab == tab.id
							b := ui.ButtonBase(c.Key(prefix + "-tab:" + tab.id)).Column().Height(46).
								PaddingX(12).Justify(ui.SpaceBetween).AlignItems(ui.Center).FocusRing(false).Label(tl(tab.label))
							hovered := b.Hovered()
							col := onOff(on, pal.strong, onOff(hovered, pal.text, pal.muted))
							b.Children(func() {
								ui.Box(c).FillWidth().Height(2).Background(onOff(on, pal.strong, ui.Transparent))
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, tab.icon).Size(14, 14).TextColor(col)
									ui.Text(c, tl(tab.label)).FontSize(13).FontWeight(onOff(on, 600, 500)).TextColor(col).SingleLine()
								})
								ui.Box(c).Height(2)
							})
							if b.Clicked() {
								if p.wf.insUserMediaTab == nil {
									p.wf.insUserMediaTab = map[string]string{}
								}
								p.wf.insUserMediaTab[up.who.ID] = tab.id
							}
						}
					})
				})

				a.pluginErrorBanner(c, prefix+":notes", onOff(pluginGuestRefused(p, l), "", l.err), func() { a.pluginLoadSearchPage(p, pg, false) })

				shown := l.items
				if mediaTab == "reels" {
					var filtered []plugin.CatalogCard
					for _, card := range l.items {
						if insCardIsVideo(card) {
							filtered = append(filtered, card)
						}
					}
					shown = filtered
				}

				switch {
				case len(l.items) == 0 && (l.loading || !l.loaded && l.err == ""):
					ui.Text(c, tl("正在加载帖子…")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
				case len(shown) == 0 && l.loaded && l.err == "":
					ui.Text(c, tl("暂无帖子")).FontSize(13.5).TextColor(pal.muted).Padding(20, 0)
				case len(shown) > 0:
					a.pluginInsMediaGrid(c, p, prefix+"-grid:"+mediaTab, l, shown, gridW, 3, 4)
				}
				a.pluginWaterfallFoot(c, p, prefix+":foot", l, func() { a.pluginLoadSearchPage(p, pg, true) })
			})
		})
	})
}

func mergeInsNoteSocial(st *pluginNoteState, social *plugin.NoteSocial) {
	if st == nil || social == nil || st.detailMerged {
		return
	}
	st.detailMerged = true
	if social.AuthorID != "" {
		st.social.AuthorID = social.AuthorID
	}
	if social.AuthorName != "" {
		st.social.AuthorName = social.AuthorName
	}
	if social.AuthorAvatar != "" {
		st.social.AuthorAvatar = social.AuthorAvatar
	}
	if social.AuthorToken != "" {
		st.social.AuthorToken = social.AuthorToken
	}
	if social.TimeText != "" {
		st.social.TimeText = social.TimeText
	}
	if social.Location != "" {
		st.social.Location = social.Location
	}
	if len(social.Tags) > 0 {
		st.social.Tags = social.Tags
	}
	if len(social.AtUsers) > 0 {
		st.social.AtUsers = social.AtUsers
	}
	if !st.touched[plugin.InteractLike] {
		st.social.Liked = social.Liked
		st.social.Likes = social.Likes
	}
	if !st.touched[plugin.InteractCollect] {
		st.social.Collected = social.Collected
		st.social.Collects = social.Collects
	}
	if !st.touched[plugin.InteractFollow] {
		st.social.Following = social.Following
	}
	if social.Comments > st.social.Comments {
		st.social.Comments = social.Comments
	}
}

func (a *app) pluginInsNotePanel(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, detail *plugin.WorkDetail, cm *pluginComments, w float32) {
	var social *plugin.NoteSocial
	if detail != nil {
		social = detail.Social
	}
	st := p.noteState(card.ID, social)
	mergeInsNoteSocial(st, social)

	authorName, avatar := "", card.AvatarURL
	if len(card.Actors) > 0 {
		authorName = card.Actors[0]
	}
	var authorID, authorToken, loc, timeText string
	var at []plugin.NoteUser
	if st != nil {
		authorID = st.social.AuthorID
		authorName = pluginFirstNonEmpty(st.social.AuthorName, authorName)
		avatar = pluginFirstNonEmpty(st.social.AuthorAvatar, avatar)
		authorToken = st.social.AuthorToken
		loc = st.social.Location
		timeText = st.social.TimeText
		at = st.social.AtUsers
	}
	handle := strings.TrimPrefix(pluginFirstNonEmpty(authorID, card.AuthorID, authorName), "@")
	loc = pluginFirstNonEmpty(loc, card.Area)
	who := plugin.NoteUser{
		ID:    pluginFirstNonEmpty(authorID, card.AuthorID, handle),
		Name:  pluginFirstNonEmpty(handle, authorName),
		Token: pluginFirstNonEmpty(authorToken, card.AuthorToken, handle),
	}

	ui.Box(c.Key(key + "-rule")).Width(1).Background(pal.hairline)
	ui.Column(c.Key(key)).Width(w).Shrink(0).MinHeight(0).Background(pal.raised).Children(func() {
		ui.Row(c.Key(key+"-author")).Padding(14, 16).Gap(10).AlignItems(ui.Center).Children(func() {
			a.pluginPersonButton(c, p, key+"-who", who, func(hovered bool) {
				a.pluginInsStoryAvatar(c, p, avatar, handle, 34, true)
				ui.Column(c).Gap(1).Shrink(1).MinWidth(0).Children(func() {
					rawText(c, handle).FontSize(14).FontWeight(600).
						TextColor(onOff(hovered, pal.text, pal.strong)).SingleLine().Shrink(1).MinWidth(0)
					if loc != "" {
						rawText(c, loc).FontSize(12).TextColor(pal.muted).SingleLine().Shrink(1).MinWidth(0)
					}
				})
			})
			ui.Box(c).Grow(1)
			if st != nil && p.hasCap(plugin.CapInteract) {
				following := st.social.Following
				label := onOff(following, "已关注", "关注")
				b := ui.ButtonBase(c.Key(key + "-follow")).Height(30).PaddingX(14).Radius(8).
					Center().FocusRing(false).Label(tl(label))
				b.Background(onOff(following,
					onOff(b.Hovered(), pal.hover, pal.well),
					onOff(b.Hovered(), insBlue.Alpha(0.88), insBlue)))
				b.Children(func() {
					ui.Text(c, tl(label)).FontSize(13.5).FontWeight(600).
						TextColor(onOff(following, pal.strong, white)).SingleLine()
				})
				if b.Clicked() {
					a.pluginInteract(p, st, card.ID, plugin.InteractFollow)
				}
			}
		})
		ui.Box(c).FillWidth().Height(1).Background(pal.hairline)

		ui.Scroll(c.Key(key+"-scroll")).Grow(1).MinHeight(0).Padding(14, 16, 16, 16).Gap(12).Children(func() {
			desc := pluginFirstNonEmpty(card.Description, card.Title)
			if detail != nil {
				desc = pluginFirstNonEmpty(detail.Description, detail.Card.Description, card.Description, detail.Card.Title, card.Title)
			}
			if desc != "" {
				ui.Row(c.Key(key+"-caption")).Gap(10).AlignItems(ui.Start).Children(func() {
					a.pluginPersonButton(c, p, key+"-cap-av", who, func(bool) {
						a.pluginAvatar(c, p, avatar, handle, 32)
					})
					ui.Column(c).Gap(4).Grow(1).Shrink(1).MinWidth(0).Children(func() {
						if handle != "" {
							a.pluginPersonButton(c, p, key+"-cap-handle", who, func(hovered bool) {
								rawText(c, handle).FontSize(13.5).FontWeight(600).
									TextColor(onOff(hovered, pal.text, pal.strong)).SingleLine()
							})
						}
						a.pluginNoteText(c, p, key+"-desc", desc, noteText{size: 14, at: at, links: true}).
							LineHeight(1.5).TextColor(pal.text)
						if timeText != "" {
							rawText(c, timeText).FontSize(12).TextColor(pal.faint)
						}
					})
				})
				ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
			}
			if cm != nil {
				a.pluginNoteComments(c, p, cm, st)
			} else if detail == nil {
				ui.Text(c, tl("载入中…")).FontSize(13).TextColor(pal.muted)
			}
		})

		a.pluginInsNoteFooter(c, p, key+"-foot", card, cm, st)
	})
}

func (a *app) pluginInsNoteFooter(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, cm *pluginComments, st *pluginNoteState) {
	_, canPost := p.commentsPoster()
	interact := p.hasCap(plugin.CapInteract)
	s := plugin.NoteSocial{Likes: int64(card.HeatValue), Comments: insParseCount(card.Score)}
	if st != nil {
		s = st.social
	}

	ui.Box(c.Key(key + "-rule")).FillWidth().Height(1).Background(pal.hairline)
	ui.Column(c.Key(key)).Children(func() {
		ui.Row(c.Key(key+"-icons")).Padding(10, 16, 4, 16).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				likeBtn := ui.ButtonBase(c.Key(key + "-like")).Center().FocusRing(false).Label(tl("赞"))
				likeBtn.Children(func() {
					ui.Icon(c, onOff(s.Liked, iconHeartFill, iconHeart)).Size(24, 24).
						TextColor(onOff(s.Liked, insLikeRed, pal.strong)).
						AnimatePose(ui.Pose{Scale: onOff(likeBtn.Pressed(), float32(0.88), 1)}, ui.Snappy)
				})
				if likeBtn.Clicked() && interact && st != nil {
					a.pluginInteract(p, st, card.ID, plugin.InteractLike)
				}

				cmBtn := ui.ButtonBase(c.Key(key + "-comment")).Center().FocusRing(false).Label(tl("评论"))
				cmBtn.Children(func() {
					ui.Icon(c, iconCommentLine).Size(23, 23).TextColor(pal.strong)
				})
				if cmBtn.Clicked() && cm != nil && canPost {
					cm.wantFocus = true
				}
			})
			ui.Box(c).Grow(1)
			saveBtn := ui.ButtonBase(c.Key(key + "-collect")).Center().FocusRing(false).Label(tl("收藏"))
			saveBtn.Children(func() {
				ui.Icon(c, onOff(s.Collected, iconInsBookmarkFill, iconInsBookmark)).Size(23, 23).
					TextColor(pal.strong).
					AnimatePose(ui.Pose{Scale: onOff(saveBtn.Pressed(), float32(0.88), 1)}, ui.Snappy)
			})
			if saveBtn.Clicked() && interact && st != nil {
				a.pluginInteract(p, st, card.ID, plugin.InteractCollect)
			}
		})

		ui.Column(c.Key(key+"-likes")).Padding(0, 16, 8, 16).Gap(2).Children(func() {
			ui.Text(c, tl(onOff(s.Likes > 0, fmt.Sprintf("%s次赞", fqFormatCompactCount(s.Likes)), "赞"))).
				FontSize(13.5).FontWeight(600).TextColor(pal.strong)
			if s.TimeText != "" {
				rawText(c, s.TimeText).FontSize(11.5).TextColor(pal.faint)
			}
		})

		if st != nil && st.err != "" {
			rawText(c, st.err).FontSize(12).TextColor(pal.danger).MaxLines(2).Padding(0, 16, 6, 16)
		}
		if cm != nil && cm.postErr != "" {
			ui.Text(c, tl("发布失败："+cm.postErr)).FontSize(12).TextColor(pal.danger).MaxLines(2).Padding(0, 16, 6, 16)
		}

		if cm != nil && canPost {
			ui.Box(c).FillWidth().Height(1).Background(pal.hairline)
			ui.Column(c.Key(key+"-composer")).Padding(8, 16, 10, 16).Gap(6).Children(func() {
				if cm.replyTo != "" {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, tl("回复 @"+cm.replyName)).FontSize(12).TextColor(pal.muted).Grow(1)
						if iconButton(c.Key(key+"-rep-cancel"), iconClose, 12, pal.muted, "取消").Clicked() {
							cm.replyTo, cm.replyName = "", ""
						}
					})
				}
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconSmile).Size(18, 18).TextColor(pal.muted)
					in := ui.TextInputBase(c.Key(key+"-input"), &cm.draft).Bind(&cm.inputBox).Grow(1).MinWidth(0).
						Placeholder(tl("添加评论…")).FontSize(13.5).Label(tl("评论输入框"))
					if cm.wantFocus {
						in.Focus()
						cm.wantFocus = false
					}
					if in.Submitted() {
						a.pluginPostComment(p, cm)
					}
					empty := strings.TrimSpace(cm.draft) == ""
					postBtn := ui.ButtonBase(c.Key(key + "-post")).Padding(4, 2).Center().FocusRing(false).
						Label(tl("发布")).Disabled(cm.sending || empty)
					postBtn.Children(func() {
						ui.Text(c, tl(onOff(cm.sending, "…", "发布"))).FontSize(13.5).FontWeight(600).
							TextColor(onOff(empty, insBlue.Alpha(0.4), insBlue)).SingleLine()
					})
					if postBtn.Clicked() {
						a.pluginPostComment(p, cm)
					}
				})
			})
		}
	})
}
