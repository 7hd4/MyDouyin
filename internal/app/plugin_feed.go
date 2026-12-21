package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"douyin/internal/plugin"
)

// plugin_feed.go is the desktop for a plugin whose manifest says
// "layout": "feed" (MyZhihu), styled after www.zhihu.com Web: a top header
// bar with horizontal tabs (关注·推荐·热榜·专栏·圈子·视频) and pill search
// box, and a centered two-column canvas (1004px max width: main Q&A
// timeline + 12px gap + 296px right rail). Lengths are at 100%, laid out
// at the plugin's 显示大小 (plugin_scale.go), 125% by default.

const (
	pluginFeedMaxW       = 1004
	pluginFeedSideW      = 296
	pluginFeedColGap     = 12
	pluginFeedSideMinW   = 880 // the window width showing the rail, times the scale
	pluginFeedHotPerPage = 10
	pluginFeedPageLimit  = 15
)

var (
	iconVoteUp   = fillIcon(`<path d="M12 6 4.5 17h15z"/>`)
	iconVoteDown = fillIcon(`<path d="M12 18 4.5 7h15z"/>`)
	iconFlame    = fillIcon(`<path d="M12.9 2.3c.5 2.9-.9 4.7-2.2 6.2-1.2 1.3-2.4 2.6-2.4 4.8 0 1.4.8 2.6 2 3.1-.5-.8-.6-1.8-.1-2.8.4-.9 1.1-1.5 1.8-2.2.5 1.3 1.7 2.2 1.7 3.9 0 1.1-.5 2-1.2 2.7 2.8-.7 4.9-3.3 4.9-6.4 0-3.6-2.2-6.9-4.5-9.3zM7.6 9.6C5.9 11.2 5 13.1 5 15.1c0 3.6 3 6.5 6.8 6.5.8 0 1.5-.1 2.2-.4-1.4-.4-2.4-1.7-2.4-3.2 0-1.1.4-2.1 1.1-2.9-1.1.4-2.2.1-2.8-.8-.6-.8-.6-2-.1-3-.7.4-1.5.9-2.2 1.3z"/>`)
	iconBookOpen = strokeIcon(`<path d="M2 5.5A2.5 2.5 0 0 1 4.5 3H12v17H4.5A2.5 2.5 0 0 0 2 22.5z"/><path d="M22 5.5A2.5 2.5 0 0 0 19.5 3H12v17h7.5a2.5 2.5 0 0 1 2.5 2.5z"/>`)
)

// pluginFeed holds a feed-layout plugin's channels, per-tab lists, right-rail
// hot searches, and inline card expansion/comment/vote state.
type pluginFeed struct {
	chans       []plugin.ChannelSpec
	chansAuth   int8 // 1 signed out, 2 signed in
	chansBusy   bool
	chanID      string
	lists       map[string]*pluginCardList
	scroll      ui.ScrollState
	scrollOwner string

	hotSearch        []plugin.CatalogCard
	hotSearchLoaded  bool
	hotSearchLoading bool
	hotSearchErr     string
	hotSearchPage    int
	hotSearchGen     int

	expanded map[string]*pluginFeedExpanded
	comments map[string]*pluginFeedCommentBox
	votes    map[string]*pluginFeedVote
}

type pluginFeedExpanded struct {
	open    bool
	loading bool
	err     string
	chapter *plugin.ChapterContent
	gen     int
}

type pluginFeedCommentBox struct {
	open       bool
	sortLatest bool
	cm         *pluginComments
}

type pluginFeedVote struct {
	voted     bool
	downvoted bool
	collected bool
	delta     int64
	busyLike  bool
	busyCol   bool
	err       string
}

// pluginFeedQuestion is a question page: its detail, and its answers as feed
// cards, a page at a time, collapsed until 阅读全文 as in the feed.
type pluginFeedQuestion struct {
	qid          string
	card         plugin.CatalogCard
	detail       *plugin.WorkDetail
	answers      *pluginCardList
	descExpanded bool
	loading      bool
	err          string
	scroll       ui.ScrollState
	gen          int
}

func pluginIsFeed(p *pluginApp) bool {
	return p != nil && p.manifest.Layout == plugin.LayoutFeed
}

func (f *pluginFeed) commentInputFocused(c *ui.Context) bool {
	if f == nil {
		return false
	}
	for _, box := range f.comments {
		if box != nil && box.open && box.cm != nil && c.Focused(box.cm.inputBox) {
			return true
		}
	}
	return false
}

func (p *pluginApp) feedChannels() []plugin.ChannelSpec {
	if len(p.feed.chans) > 0 {
		return p.feed.chans
	}
	return p.manifest.Channels
}

func (p *pluginApp) feedChannel() (plugin.ChannelSpec, bool) {
	chans := p.feedChannels()
	if p.feed.chanID != "" {
		for _, ch := range chans {
			if ch.ID == p.feed.chanID {
				return ch, true
			}
		}
	}
	// Default active tab matches zhihu.com: 推荐 ("recommend") when present.
	for _, ch := range chans {
		if ch.ID == "recommend" {
			return ch, true
		}
	}
	if len(chans) > 0 {
		return chans[0], true
	}
	return plugin.ChannelSpec{}, false
}

func (p *pluginApp) feedList(chanID string) *pluginCardList {
	if p.feed.lists == nil {
		p.feed.lists = map[string]*pluginCardList{}
	}
	l := p.feed.lists[chanID]
	if l == nil {
		l = newPluginCardList()
		p.feed.lists[chanID] = l
	}
	return l
}

func (p *pluginApp) feedExpanded(cardID string) *pluginFeedExpanded {
	if p.feed.expanded == nil {
		p.feed.expanded = map[string]*pluginFeedExpanded{}
	}
	exp := p.feed.expanded[cardID]
	if exp == nil {
		exp = &pluginFeedExpanded{}
		p.feed.expanded[cardID] = exp
	}
	return exp
}

func (p *pluginApp) feedCommentBox(cardID string) *pluginFeedCommentBox {
	if p.feed.comments == nil {
		p.feed.comments = map[string]*pluginFeedCommentBox{}
	}
	box := p.feed.comments[cardID]
	if box == nil {
		box = &pluginFeedCommentBox{cm: newPluginComments(cardID)}
		p.feed.comments[cardID] = box
	}
	return box
}

func (p *pluginApp) feedVote(cardID string) *pluginFeedVote {
	if p.feed.votes == nil {
		p.feed.votes = map[string]*pluginFeedVote{}
	}
	v := p.feed.votes[cardID]
	if v == nil {
		v = &pluginFeedVote{}
		p.feed.votes[cardID] = v
	}
	return v
}

func (a *app) pluginFeedEnsure(p *pluginApp) {
	if p == nil || p.inst == nil {
		return
	}
	a.pluginEnsureEmojis(p)
	if p.hasCap(plugin.CapCookieAuth) && !p.authChecked {
		return
	}
	if st := pluginAuthState(p); p.feed.chansAuth != st && !p.feed.chansBusy {
		a.pluginFeedLoadChannels(p, st)
	}
	if !p.feed.hotSearchLoaded && !p.feed.hotSearchLoading && p.feed.hotSearchErr == "" {
		a.pluginFeedLoadHotSearch(p)
	}
	ch, ok := p.feedChannel()
	if !ok {
		return
	}
	if l := p.feedList(ch.ID); !l.loaded && !l.loading && l.err == "" {
		a.pluginFeedLoad(p, ch.ID, false)
	}
}

func (a *app) pluginFeedOnAuthChanged(p *pluginApp) {
	if !pluginIsFeed(p) {
		return
	}
	p.feed.chansAuth = 0
	p.feed.lists = map[string]*pluginCardList{}
	p.feed.expanded = map[string]*pluginFeedExpanded{}
	p.feed.hotSearchLoaded = false
	p.feed.hotSearchErr = ""
	p.feed.hotSearchPage = 0
	a.pluginFeedLoadHotSearch(p)
	if ch, ok := p.feedChannel(); ok {
		a.pluginFeedLoad(p, ch.ID, false)
	}
	if top := p.top(); top != nil && top.kind == pluginPageFeedQuestion && top.feedQ != nil {
		a.pluginFeedLoadQuestion(p, top.feedQ)
	}
}

func (a *app) pluginFeedLoadChannels(p *pluginApp, st int8) {
	p.feed.chansBusy = true
	inst := p.inst
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		specs, err := inst.Channels(ctx)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) {
				return
			}
			p.feed.chansBusy = false
			p.feed.chansAuth = st
			if err == nil && len(specs) > 0 {
				p.feed.chans = specs
			}
		})
	}()
}

func (a *app) pluginFeedLoad(p *pluginApp, chanID string, more bool) {
	limit := pluginFeedPageLimit
	if chanID == "hot" {
		limit = 50
	}
	a.pluginFeedLoadPage(p, p.feedList(chanID), plugin.BrowseQuery{Kind: chanID, Limit: limit}, more)
}

// pluginFeedLoadPage loads l's first page of q, or with more its next one.
func (a *app) pluginFeedLoadPage(p *pluginApp, l *pluginCardList, q plugin.BrowseQuery, more bool) {
	if l.loading || p.inst == nil {
		return
	}
	reqPage := 1
	if more {
		if !l.hasMore {
			return
		}
		reqPage = max(1, l.page)
	} else {
		l.reset()
	}
	l.loading = true
	l.err = ""
	gen := l.gen
	q.Page = reqPage
	inst := p.inst
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		res, err := inst.BrowseCatalog(ctx, q)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) || l.gen != gen {
				return
			}
			l.loading = false
			if err != nil {
				l.err = err.Error()
				return
			}
			l.loaded = true
			added := l.appendUnique(res.Cards)
			l.page = reqPage + 1
			l.hasMore = res.HasMore && added > 0
		})
	}()
}

func (a *app) pluginFeedLoadHotSearch(p *pluginApp) {
	if p == nil || p.inst == nil || p.feed.hotSearchLoading {
		return
	}
	p.feed.hotSearchLoading = true
	p.feed.hotSearchErr = ""
	p.feed.hotSearchGen++
	gen := p.feed.hotSearchGen
	inst := p.inst
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		res, err := inst.BrowseCatalog(ctx, plugin.BrowseQuery{
			Page:    1,
			Limit:   30,
			Filters: map[string]string{"list": "hot_search"},
		})
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) || p.feed.hotSearchGen != gen {
				return
			}
			p.feed.hotSearchLoading = false
			if err != nil {
				p.feed.hotSearchErr = err.Error()
				return
			}
			p.feed.hotSearchLoaded = true
			p.feed.hotSearch = res.Cards
			p.feed.hotSearchPage = 0
		})
	}()
}

func (a *app) pluginFeedSelect(p *pluginApp, chanID string) {
	if len(p.stack) == 0 && p.root == pluginRootFeed {
		if cur, ok := p.feedChannel(); ok && cur.ID == chanID {
			p.feed.scrollOwner = ""
			a.pluginFeedLoad(p, chanID, false)
			return
		}
	}
	for len(p.stack) > 0 {
		a.pluginPopFor(p)
	}
	p.root = pluginRootFeed
	p.feed.chanID = chanID
	a.pluginEnsureLoadedFor(p)
}

func (a *app) pluginFeedToggleExpand(p *pluginApp, card plugin.CatalogCard) {
	exp := p.feedExpanded(card.ID)
	if exp.open {
		exp.open = false
		return
	}
	exp.open = true
	if exp.chapter != nil || exp.loading {
		return
	}
	a.pluginFeedLoadChapter(p, exp, card.ID, "")
}

func (a *app) pluginFeedLoadChapter(p *pluginApp, exp *pluginFeedExpanded, bookID, itemID string) {
	cr := pluginReaderOf(p)
	if cr == nil || exp.loading {
		return
	}
	exp.loading = true
	exp.err = ""
	exp.gen++
	gen := exp.gen
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		ch, err := cr.ReadChapter(ctx, bookID, itemID)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) || exp.gen != gen {
				return
			}
			exp.loading = false
			if err != nil {
				exp.err = err.Error()
				return
			}
			exp.chapter = &ch
		})
	}()
}

func (a *app) pluginFeedToggleVote(p *pluginApp, workID string, wantUp bool) {
	if !p.authInfo.SignedIn {
		a.pluginOpenAuth(p)
		return
	}
	v := p.feedVote(workID)
	if v.busyLike {
		return
	}
	ia, ok := p.inst.(plugin.Interactor)
	if !ok || !p.hasCap(plugin.CapInteract) {
		return
	}
	prevVoted, prevDown, prevDelta := v.voted, v.downvoted, v.delta
	var on bool
	if wantUp {
		v.voted = !v.voted
		v.downvoted = false
		on = v.voted
		v.delta += onOff(on, int64(1), -1)
	} else {
		if v.voted {
			v.voted = false
			v.delta--
			on = false
		} else {
			v.downvoted = !v.downvoted
			return
		}
	}
	v.busyLike = true
	v.err = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		err := ia.Interact(ctx, workID, plugin.InteractLike, on)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) {
				return
			}
			v.busyLike = false
			if err != nil {
				v.voted, v.downvoted, v.delta = prevVoted, prevDown, prevDelta
				v.err = err.Error()
			}
		})
	}()
}

func (a *app) pluginFeedToggleCollect(p *pluginApp, workID string) {
	if !p.authInfo.SignedIn {
		a.pluginOpenAuth(p)
		return
	}
	v := p.feedVote(workID)
	if v.busyCol {
		return
	}
	ia, ok := p.inst.(plugin.Interactor)
	if !ok || !p.hasCap(plugin.CapInteract) {
		return
	}
	v.collected = !v.collected
	on := v.collected
	v.busyCol = true
	v.err = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		err := ia.Interact(ctx, workID, plugin.InteractCollect, on)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) {
				return
			}
			v.busyCol = false
			if err != nil {
				v.collected = !on
				v.err = err.Error()
			}
		})
	}()
}

func feedCommentLikeState(p *pluginApp, commentID string, origLiked bool, origCount int64) (liked bool, count int64) {
	liked = origLiked
	count = origCount
	if p != nil && p.feed.votes != nil {
		if v := p.feed.votes["comment:"+commentID]; v != nil && v.delta != 0 {
			liked = v.delta > 0
			count = max(int64(0), origCount+v.delta)
		}
	}
	return liked, count
}

func (a *app) pluginFeedToggleCommentLike(p *pluginApp, commentID string, origLiked bool) {
	if !p.authInfo.SignedIn {
		a.pluginOpenAuth(p)
		return
	}
	key := "comment:" + commentID
	v := p.feedVote(key)
	if v.busyLike {
		return
	}
	ia, ok := p.inst.(plugin.Interactor)
	if !ok || !p.hasCap(plugin.CapInteract) {
		return
	}
	curLiked := origLiked
	if v.delta != 0 {
		curLiked = v.delta > 0
	}
	wantOn := !curLiked
	prevVoted, prevDelta := v.voted, v.delta
	v.voted = wantOn
	if wantOn == origLiked {
		v.delta = 0
	} else if wantOn {
		v.delta = 1
	} else {
		v.delta = -1
	}
	v.busyLike = true
	v.err = ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		err := ia.Interact(ctx, key, plugin.InteractLike, wantOn)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) {
				return
			}
			v.busyLike = false
			if err != nil {
				v.voted, v.delta = prevVoted, prevDelta
				v.err = err.Error()
			}
		})
	}()
}

func (a *app) pluginFeedOpenTitle(p *pluginApp, card plugin.CatalogCard) {
	if p == nil {
		return
	}
	switch card.ContentKind {
	case "video", plugin.ContentKindGallery:
		a.pluginOpenCardFor(p, card)
		return
	case plugin.ContentKindList:
		a.pluginOpenListFor(p, card.Title, card.ID)
		return
	}
	if strings.HasPrefix(card.ID, "article:") {
		a.pluginOpenReaderWork(p, card)
		return
	}
	workID := pluginFirstNonEmpty(card.WorkID, card.ID)
	if strings.HasPrefix(workID, "question:") {
		a.pluginFeedOpenQuestion(p, workID, card)
		return
	}
	a.pluginOpenReaderWork(p, card)
}

func (a *app) pluginFeedOpenQuestion(p *pluginApp, qid string, card plugin.CatalogCard) {
	if p == nil || strings.TrimSpace(qid) == "" {
		return
	}
	qCard := card
	qCard.ID = qid
	qCard.WorkID = qid
	qCard.ContentKind = "question"
	fq := &pluginFeedQuestion{
		qid:     qid,
		card:    qCard,
		answers: newPluginCardList(),
	}
	pg := &pluginPage{
		kind:  pluginPageFeedQuestion,
		title: pluginFirstNonEmpty(card.Title, qid),
		feedQ: fq,
	}
	p.push(pg)
	a.pluginFeedLoadQuestion(p, fq)
}

// pluginFeedLoadQuestion loads a question's detail and, at the same time,
// the first page of its answers.
func (a *app) pluginFeedLoadQuestion(p *pluginApp, fq *pluginFeedQuestion) {
	if p == nil || p.inst == nil || fq == nil || fq.loading {
		return
	}
	fq.loading = true
	fq.err = ""
	fq.gen++
	gen := fq.gen
	inst := p.inst
	qid := fq.qid
	a.pluginFeedLoadAnswers(p, fq, false)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), pluginRequestTimeout)
		det, derr := inst.Detail(ctx, qid)
		cancel()
		a.post(func() {
			if !a.pluginAlive(p) || fq.gen != gen {
				return
			}
			fq.loading = false
			if derr != nil {
				fq.err = derr.Error()
				return
			}
			fq.detail = &det
			if det.Card.Title != "" {
				fq.card.Title = det.Card.Title
			}
			if det.Description != "" {
				fq.card.Description = det.Description
			}
			if det.Card.Remarks != "" {
				fq.card.Remarks = det.Card.Remarks
			}
			if len(det.Card.Genres) > 0 {
				fq.card.Genres = det.Card.Genres
			}
			if det.Card.Score != "" {
				fq.card.Score = det.Card.Score
			}
		})
	}()
}

// pluginFeedLoadAnswers loads the first page of a question's answers, or with
// more the next one.
func (a *app) pluginFeedLoadAnswers(p *pluginApp, fq *pluginFeedQuestion, more bool) {
	a.pluginFeedLoadPage(p, fq.answers, plugin.BrowseQuery{Filters: map[string]string{"list": fq.qid}}, more)
}

// ---------- Colors & Geometry Helpers ----------

func feedBackdropColor() ui.Color {
	return onOff(pal.dark, pal.bg, ui.Hex("#F4F6F9"))
}

func feedLinkColor() ui.Color {
	return onOff(pal.dark, ui.Hex("#5AA2FF"), ui.Hex("#175199"))
}

func feedBlueTextColor() ui.Color {
	return onOff(pal.dark, ui.Hex("#5AA2FF"), pal.accent)
}

func feedMutedColor() ui.Color {
	return onOff(pal.dark, pal.muted, ui.Hex("#8491A5"))
}

func feedTopicBgColor() ui.Color {
	return onOff(pal.dark, pal.accent.Alpha(0.18), ui.Hex("#EEF5FE"))
}

func feedHotColor() ui.Color {
	return ui.Hex("#FF5A1F")
}

func feedRankTopColor() ui.Color {
	return ui.Hex("#F77A31")
}

func feedRankRestColor() ui.Color {
	return onOff(pal.dark, pal.muted, ui.Hex("#9196A1"))
}

func feedCardAuthor(card plugin.CatalogCard) string {
	if len(card.Actors) > 0 {
		if s := strings.TrimSpace(card.Actors[0]); s != "" {
			return s
		}
	}
	return ""
}

func feedCardHeadline(card plugin.CatalogCard) string {
	if len(card.Directors) > 0 {
		if s := strings.TrimSpace(card.Directors[0]); s != "" {
			return s
		}
	}
	return ""
}

func feedFormatVoteCount(n int64) string {
	if n <= 0 {
		return "0"
	}
	if uiEnglish.Load() {
		return countEnglish(n)
	}
	if n >= 100_000_000 {
		s := strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1e8), ".0")
		return s + " 亿"
	}
	if n >= 10_000 {
		s := strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1e4), ".0")
		return s + " 万"
	}
	return strconv.FormatInt(n, 10)
}

func feedParseQuestionStats(progress string) (followers, visits string) {
	for _, part := range strings.Split(progress, "·") {
		p := strings.TrimSpace(part)
		if rest, ok := strings.CutPrefix(p, "关注者"); ok {
			followers = strings.TrimSpace(rest)
		} else if rest, ok := strings.CutPrefix(p, "被浏览"); ok {
			visits = strings.TrimSpace(rest)
		}
	}
	return followers, visits
}

func (a *app) pluginSquareAvatar(c *ui.Context, p *pluginApp, avatarURL, author string, size, radius float32) {
	key := "@cmav:" + avatarURL
	edge := avatarEdge
	if size > 56 {
		key = "@cmav320:" + avatarURL
		edge = thumbEdge
	}
	box := ui.Box(c.Key("sqav:"+avatarURL+":"+author)).Size(size, size).Radius(radius).Clip().Shrink(0).Background(pal.pillBg).Center()
	box.Children(func() {
		if avatarURL != "" && p.img != nil {
			if bmp := p.img.getKeyed(key, avatarURL, edge); bmp != nil {
				ui.Image(c, bmp).Absolute().Top(0).Bottom(0).Left(0).Right(0).Fit(ui.Cover).PassThrough()
				return
			}
		}
		r := []rune(author)
		initial := "?"
		if len(r) > 0 {
			initial = string(r[0])
		}
		rawText(c, initial).FontSize(size * 0.44).FontWeight(700).TextColor(pal.muted)
	})
}

func feedFollowTarget(card plugin.CatalogCard) string {
	if tok := strings.TrimSpace(card.AuthorToken); tok != "" {
		id := pluginFirstNonEmpty(card.AuthorID, tok)
		return "user:" + id + ":" + tok
	}
	if id := strings.TrimSpace(card.AuthorID); id != "" {
		return "user:" + id + ":" + id
	}
	return card.ID
}

// ---------- Top Navigation Bar (zhihu.com header) ----------

func (a *app) pluginFeedTopBar(c *ui.Context, p *pluginApp) {
	s := p.uiScale()
	prefix := "pl-" + p.id
	winW, _ := a.roomSize(c)

	ui.Column(c.Key(prefix + "-feed-topbar-wrap")).FillWidth().Background(pal.raised).Children(func() {
		ui.Row(c.Key(prefix+"-topbar")).Height(topBarHeight-1).Padding(0, 8, 0, brandBarLeft()).Gap(4).
			AlignItems(ui.Center).DragWindow().Children(func() {
			a.topLeft(c, prefix+"-top-left", func() {
				if top := p.top(); top != nil {
					if iconButton(c.Key(prefix+"-back"), iconBack, 18, pal.muted, "返回").Clicked() {
						a.pluginPopFor(p)
					}
					if top.kind != pluginPagePlayer && top.title != "" {
						rawText(c, top.title).FontSize(14.5).FontWeight(600).TextColor(pal.text).SingleLine().Shrink(1).MinWidth(0).MaxWidth(150)
					}
				} else {
					a.brandSwitcher(c)
				}
			})

			// Compute a safe horizontal span between topLeft and topRight,
			// aligned with the centered 1004px canvas when room allows.
			leftBound := a.topLeftEnd
			if leftBound <= 0 {
				leftBound = brandBarLeft() + 148
			}
			rightBound := a.topRightX
			if rightBound <= 0 {
				rightBound = winW - 260
			}
			safeL := leftBound + 12
			safeR := rightBound - 12
			avail := max(0, safeR-safeL)

			maxW := tlPx(pluginFeedMaxW, s)
			canvasLeft := max(float32(20), (winW-maxW)/2)
			barLeft := max(safeL, canvasLeft)
			barW := min(maxW, safeR-barLeft)
			if barW < 420 && avail > barW {
				barLeft = safeL
				barW = avail
			}

			chans := p.feedChannels()
			cur, _ := p.feedChannel()
			onRoot := p.top() == nil

			ui.Row(c.Key(prefix + "-feed-nav")).Absolute().Top(0).Left(barLeft).Width(barW).Height(topBarHeight - 1).
				Gap(onOff(barW >= 620, tlPx(11.2, s), tlPx(6.4, s))).AlignItems(ui.Center).Children(func() {
				tabGap := onOff(barW >= 720, tlPx(4.8, s), tlPx(1.6, s))
				tabPad := onOff(barW >= 720, tlPx(9.6, s), tlPx(5.6, s))
				ui.Row(c.Key(prefix + "-feed-tabs")).Gap(tabGap).Height(topBarHeight - 1).AlignItems(ui.Stretch).Shrink(0).Children(func() {
					for _, ch := range chans {
						spec := ch
						active := onRoot && spec.ID == cur.ID
						lbl := pluginFirstNonEmpty(spec.Title, spec.ID)
						btn := ui.ButtonBase(c.Key(prefix + "-feed-tab:" + spec.ID)).Height(topBarHeight - 1).
							PaddingX(tabPad).Center().FocusRing(false).Label(rawStr(lbl))
						hovered := btn.Hovered()
						btn.Children(func() {
							rawText(c, lbl).FontSize(onOff(active, tlFont(15.6, s), tlFont(14.8, s))).FontWeight(onOff(active, 700, 400)).
								TextColor(onOff(active, pal.strong, onOff(hovered, pal.strong, feedMutedColor()))).SingleLine()
							if active {
								ui.Row(c).Absolute().Bottom(0).Left(0).Right(0).Justify(ui.Center).PassThrough().Children(func() {
									ui.Box(c).Width(tlPx(27.2, s)).Height(tlPx(3.2, s)).Radius(tlPx(1.6, s)).Background(pal.accent).PassThrough()
								})
							}
						})
						if btn.Clicked() {
							a.pluginFeedSelect(p, spec.ID)
						}
					}
				})

				if p.hasCap(plugin.CapSearch) && barW >= 440 {
					focused := c.Focused(p.searchBox)
					searchBg := onOff(focused, pal.searchFocus, onOff(pal.dark, pal.searchTint, ui.Hex("#F6F6F6")))
					searchBd := onOff(focused, pal.accent.Alpha(0.55), pal.searchBorder)
					field := ui.Row(c.Key(prefix+"-search-field")).Grow(1).MinWidth(tlPx(128, s)).MaxWidth(tlPx(336, s)).Height(tlPx(32, s)).
						Radius(tlPx(16, s)).Padding(0, tlPx(6.4, s), 0, tlPx(12.8, s)).Gap(tlPx(4.8, s)).AlignItems(ui.Center).
						Background(searchBg).Border(1, searchBd)
					p.searchFieldEl = field
					field.Children(func() {
						in := ui.TextInputBase(c.Key(prefix+"-search"), &p.searchQuery).Bind(&p.searchBox).
							Grow(1).MinWidth(0).Placeholder(tl(p.searchPlaceholder())).FontSize(tlFont(12.4, s)).
							Label(tl("搜索 " + p.displayLabel()))
						if in.Submitted() {
							a.pluginSearchFor(p, p.searchQuery)
						} else if in.Changed() {
							a.pluginSuggestFor(p)
						}
						if p.searchQuery != "" {
							if iconButton(c.Key(prefix+"-search-clear"), iconClose, tlPx(11.2, s), pal.muted, "清空搜索").Clicked() {
								p.searchQuery = ""
								p.suggests, p.sugFor = nil, ""
								p.sugSeq++
							}
						}
						goBtn := ui.ButtonBase(c.Key(prefix+"-go")).Size(tlPx(25.6, s), tlPx(25.6, s)).Radius(tlPx(12.8, s)).Center().
							FocusRing(false).Label(tl("搜索按钮"))
						if goBtn.Hovered() {
							goBtn.Background(pal.hover)
						}
						goBtn.Children(func() {
							ui.Icon(c, iconSearch).Size(tlPx(13.2, s), tlPx(13.2, s)).TextColor(onOff(goBtn.Hovered(), pal.accent, pal.muted))
						})
						if goBtn.Clicked() {
							a.pluginSearchFor(p, p.searchQuery)
						}
					})
				}
				if !pluginFeedShowsRail(winW, s) {
					a.pluginScaleToggle(c, p, prefix+"-scale")
				}
			})
		})
		ui.Box(c.Key(prefix + "-topbar-line")).Height(1).FillWidth().Background(pal.hairline)
	})
}

// ---------- Two-Column zhihu.com Canvas ----------

// pluginFeedShowsRail reports whether a window winW wide has the right rail,
// with its 显示大小 card; without it the top bar has the scale pill.
func pluginFeedShowsRail(winW, s float32) bool {
	return winW >= pluginFeedSideMinW*s
}

func (a *app) pluginFeedCanvas(c *ui.Context, p *pluginApp, scrollKey string, scroll *ui.ScrollState, mainBody func(mainW float32)) {
	s := p.uiScale()
	winW, _ := a.roomSize(c)
	showSide := pluginFeedShowsRail(winW, s)
	padX := float32(20)
	colGap := tlPx(pluginFeedColGap, s)
	containerW := min(tlPx(pluginFeedMaxW, s), max(360, winW-padX*2-barGutter))
	mainW := containerW
	if showSide {
		mainW = max(360, containerW-tlPx(pluginFeedSideW, s)-colGap)
	}

	a.registerBackToTopScroll(scroll)
	ui.Scroll(c.Key(scrollKey)).Grow(1).FillWidth().Background(feedBackdropColor()).
		Padding(tlPx(12, s), padX+barGutter, tlPx(32, s), padX).TrackScroll(scroll).Children(func() {
		ui.Row(c.Key(scrollKey + ":center")).FillWidth().Justify(ui.Center).Children(func() {
			ui.Row(c.Key(scrollKey + ":cols")).Width(containerW).Gap(colGap).AlignItems(ui.Start).Children(func() {
				ui.Column(c.Key(scrollKey + ":main")).Width(mainW).Gap(tlPx(10, s)).Children(func() {
					mainBody(mainW)
				})
				if showSide {
					a.pluginFeedRightRail(c, p, scrollKey+":side")
				}
			})
		})
	})
}

func (a *app) pluginFeedView(c *ui.Context, p *pluginApp) {
	s := p.uiScale()
	ch, ok := p.feedChannel()
	if !ok {
		return
	}
	prefix := "pl-" + p.id + "-feed"
	l := p.feedList(ch.ID)
	if p.feed.scrollOwner != ch.ID {
		p.feed.scrollOwner = ch.ID
		p.feed.scroll = ui.ScrollState{}
	}

	a.pluginFeedCanvas(c, p, prefix+"-scroll:"+ch.ID, &p.feed.scroll, func(mainW float32) {
		if !p.authInfo.SignedIn && ch.ID == "recommend" {
			a.pluginFeedGuestNotice(c, p, prefix+":guest-banner")
		}

		if len(l.items) == 0 {
			if pluginFeedNeedsAuth(p, l) {
				a.pluginFeedAuthPromptCard(c, p, prefix+":auth:"+ch.ID)
				return
			}
			a.pluginErrorBanner(c, prefix+":"+ch.ID, l.err, func() { a.pluginFeedLoad(p, ch.ID, false) })
			switch {
			case l.loading || (!l.loaded && l.err == ""):
				a.pluginFeedEmptySheet(c, p, prefix+":loading:"+ch.ID, "正在加载内容…")
			case l.loaded:
				a.pluginFeedEmptySheet(c, p, prefix+":empty:"+ch.ID, "这里暂时没有内容")
			}
			return
		}

		ui.Column(c.Key(prefix+"-sheet:"+ch.ID)).FillWidth().Radius(tlPx(3.2, s)).Background(pal.raised).
			Border(1, pal.cardBorder).Children(func() {
			for idx, card := range l.items {
				if idx > 0 {
					ui.Box(c).Height(1).FillWidth().Background(pal.hairline)
				}
				if ch.ID == "hot" {
					a.pluginFeedHotRow(c, p, fmt.Sprintf("%s-hot:%d:%s", prefix, idx, card.ID), idx+1, card, mainW)
				} else {
					a.pluginFeedCard(c, p, fmt.Sprintf("%s-card:%s:%d:%s", prefix, ch.ID, idx, card.ID), card, mainW, false)
				}
			}
		})

		a.pluginErrorBanner(c, prefix+":more:"+ch.ID, l.err, func() { a.pluginFeedLoad(p, ch.ID, true) })
		a.pluginLoadMoreBtn(c, prefix+":"+ch.ID, &l.auto, len(l.items), l.loading, l.hasMore, l.err, func() {
			a.pluginFeedLoad(p, ch.ID, true)
		})
	})
}

func pluginFeedNeedsAuth(p *pluginApp, l *pluginCardList) bool {
	if l == nil || l.err == "" || p.authInfo.SignedIn {
		return false
	}
	return pluginGuestRefused(p, l) || strings.Contains(l.err, "登录")
}

func (a *app) pluginFeedGuestNotice(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	ui.Row(c.Key(key)).FillWidth().Padding(tlPx(12, s), tlPx(16, s)).Gap(tlPx(12, s)).Radius(tlPx(4, s)).AlignItems(ui.Center).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		ui.Text(c, tl("当前未登录知乎，正展示实时精选问答；登录后同步关注动态、个性化推荐与赞同评论")).
			FontSize(tlFont(12.8, s)).LineHeight(1.45).TextColor(pal.muted).Grow(1).Shrink(1).MinWidth(0)
		btn := ui.ButtonBase(c.Key(key + ":login")).Height(tlPx(30.4, s)).PaddingX(tlPx(14.4, s)).Radius(tlPx(15.2, s)).Center().
			FocusRing(false).Label(tl("登录知乎"))
		btn.Background(onOff(btn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
		btn.Children(func() {
			ui.Text(c, tl("登录知乎")).FontSize(tlFont(12.4, s)).FontWeight(600).TextColor(white).SingleLine()
		})
		if btn.Clicked() {
			a.pluginOpenAuth(p)
		}
	})
}

func (a *app) pluginFeedAuthPromptCard(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(32, s), tlPx(24, s)).Gap(tlPx(14, s)).Radius(tlPx(4, s)).AlignItems(ui.Center).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		ui.Icon(c, iconUser).Size(tlPx(28, s), tlPx(28, s)).TextColor(pal.accent)
		ui.Text(c, tl("需要登录知乎账号才能查看该频道内容")).FontSize(tlFont(14.8, s)).FontWeight(600).TextColor(pal.strong)
		ui.Row(c).Gap(tlPx(10, s)).AlignItems(ui.Center).Children(func() {
			loginBtn := ui.ButtonBase(c.Key(key + ":login")).Height(tlPx(33.6, s)).PaddingX(tlPx(17.6, s)).Radius(tlPx(4, s)).Center().
				FocusRing(false).Label(tl("登录知乎"))
			loginBtn.Background(onOff(loginBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
			loginBtn.Children(func() {
				ui.Text(c, tl("登录知乎")).FontSize(tlFont(13.6, s)).FontWeight(600).TextColor(white).SingleLine()
			})
			if loginBtn.Clicked() {
				a.pluginOpenAuth(p)
			}

			hotBtn := ui.ButtonBase(c.Key(key+":hot")).Height(tlPx(33.6, s)).PaddingX(tlPx(16, s)).Radius(tlPx(4, s)).Center().
				FocusRing(false).Label(tl("查看热榜")).
				Background(onOff(false, pal.hover, ui.Transparent)).Border(1, pal.accent.Alpha(0.55))
			if hotBtn.Hovered() {
				hotBtn.Background(pal.accent.Alpha(0.08))
			}
			hotBtn.Children(func() {
				ui.Text(c, tl("查看热榜")).FontSize(tlFont(13.6, s)).FontWeight(500).TextColor(pal.accent).SingleLine()
			})
			if hotBtn.Clicked() {
				a.pluginFeedSelect(p, "hot")
			}
		})
	})
}

func (a *app) pluginFeedEmptySheet(c *ui.Context, p *pluginApp, key, msg string) {
	s := p.uiScale()
	ui.Row(c.Key(key)).FillWidth().Padding(tlPx(36, s), tlPx(20, s)).Radius(tlPx(4, s)).Justify(ui.Center).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		ui.Text(c, tl(msg)).FontSize(tlFont(13.6, s)).TextColor(pal.muted)
	})
}

// ---------- Feed Card (推荐 / 关注 / 专栏 / 圈子 / 视频 / Search / 问题页回答) ----------

// pluginFeedCard draws a card of the feed; inQuestion is an answer on its
// question's page, headed by its author rather than the question's title.
func (a *app) pluginFeedCard(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, mainW float32, inQuestion bool) {
	s := p.uiScale()
	title := pluginFirstNonEmpty(card.Title, card.ID)
	exp := p.feedExpanded(card.ID)
	author := feedCardAuthor(card)
	headline := feedCardHeadline(card)
	excerpt := strings.TrimSpace(card.Description)
	isPin := card.ContentKind == "pin" || card.ContentKind == plugin.ContentKindGallery
	isList := card.ContentKind == plugin.ContentKindList
	authorFirst := isPin || inQuestion

	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(18, s), tlPx(20, s)).Gap(tlPx(10, s)).Children(func() {
		// 0. Optional Follow / Moment Action Verb Header (e.g. "曾加 回答了问题 · 2 小时前")
		if area := strings.TrimSpace(card.Area); area != "" {
			rawText(c, area).FontSize(tlFont(13.6, s)).TextColor(feedMutedColor()).SingleLine()
		}

		// 1. Header: Author-first for 圈子 (pin/gallery) and a question's answers, bold Question/Article Title otherwise
		if authorFirst && author != "" {
			ui.Row(c.Key(key + ":pin-head")).FillWidth().Gap(tlPx(10, s)).AlignItems(ui.Center).Children(func() {
				a.pluginPersonButton(c, p, key+":pin-author", plugin.NoteUser{
					ID:    card.AuthorID,
					Name:  author,
					Token: card.AuthorToken,
				}, func(hovered bool) {
					ui.Row(c).Gap(tlPx(10, s)).AlignItems(ui.Center).Children(func() {
						a.pluginSquareAvatar(c, p, card.AvatarURL, author, tlPx(36, s), tlPx(5.6, s))
						ui.Column(c).Gap(tlPx(2.4, s)).Shrink(1).MinWidth(0).Children(func() {
							rawText(c, author).FontSize(tlFont(14.8, s)).FontWeight(700).
								TextColor(onOff(hovered, pal.accent, pal.strong)).SingleLine()
							sub := pluginFirstNonEmpty(headline, card.Remarks)
							if sub != "" && sub != author {
								rawText(c, sub).FontSize(tlFont(12.4, s)).TextColor(feedMutedColor()).SingleLine()
							}
						})
					})
				})
				ui.Box(c).Grow(1)
				a.pluginFeedFollowButton(c, p, key+":pin-follow", card)
			})
		} else if !inQuestion {
			titleBtn := ui.ButtonBase(c.Key(key + ":title")).FillWidth().Justify(ui.Start).
				FocusRing(false).Label(rawStr(title))
			hovered := titleBtn.Hovered()
			titleBtn.Children(func() {
				rawText(c, title).FontSize(tlFont(18, s)).FontWeight(700).LineHeight(1.45).MaxLines(2).
					TextColor(onOff(hovered, feedLinkColor(), pal.strong))
			})
			if titleBtn.Clicked() {
				a.pluginFeedOpenTitle(p, card)
			}
		}

		// 2. Body: collapsed vs inline-expanded
		if exp.open && !isList {
			a.pluginFeedExpandedBody(c, p, key+":exp", card, exp, mainW-tlPx(40, s), !authorFirst)
		} else {
			textW := max(float32(240), mainW-tlPx(40, s))
			if card.PosterURL != "" {
				covW := tlPx(190.4, s)
				if card.ContentKind == plugin.ContentKindList {
					covW = tlPx(88, s)
				}
				textW = max(float32(200), mainW-tlPx(40, s)-covW-tlPx(16, s))
			}
			a.pluginFeedCollapsedBody(c, p, key+":col", card, author, excerpt, authorFirst, textW)
		}

		// 3. Bottom Action Bar (hidden for list containers like columns/favlists)
		if !isList {
			a.pluginFeedActionBar(c, p, key+":act", card, exp)

			// 4. Inline Bordered Comments Panel (when toggled open)
			if cb := p.feed.comments[card.ID]; cb != nil && cb.open {
				commentN, _ := strconv.Atoi(strings.TrimSpace(card.Score))
				a.pluginFeedInlineComments(c, p, key+":cm", cb, commentN)
			}
		}
	})
}

func (a *app) pluginFeedFollowButton(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard) {
	s := p.uiScale()
	if !p.hasCap(plugin.CapInteract) {
		return
	}
	target := feedFollowTarget(card)
	if target == "" {
		return
	}
	st := p.noteState(target, &plugin.NoteSocial{})
	following := st.social.Following
	lbl := onOff(following, "已关注", "+ 关注")
	btn := ui.ButtonBase(c.Key(key)).Height(tlPx(30.4, s)).PaddingX(tlPx(12, s)).Radius(tlPx(4, s)).Center().Shrink(0).
		FocusRing(false).Label(tl(lbl))
	bg := onOff(following, pal.well, onOff(btn.Hovered(), pal.accent.Alpha(0.16), pal.accent.Alpha(0.10)))
	fg := onOff(following, feedMutedColor(), feedBlueTextColor())
	btn.Background(bg).Children(func() {
		ui.Text(c, tl(lbl)).FontSize(tlFont(13.6, s)).FontWeight(600).TextColor(fg).SingleLine()
	})
	if btn.Clicked() {
		a.pluginInteract(p, st, target, plugin.InteractFollow)
	}
}

// feedTruncateInlinePreview collapses whitespace and truncates s to fit
// roughly `lines` lines inside availW at fontSize, leaving room for an inline
// tail link such as "… 阅读全文 ∨" (~7.5 em). Emoji tokens like [飙泪笑] are
// kept intact so truncation never splits inside a bracketed emoji name.
func feedTruncateInlinePreview(s string, availW, fontSize float32, lines int) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.TrimRight(s, ".… ")
	if s == "" {
		return ""
	}
	if fontSize <= 0 {
		fontSize = 18.5
	}
	if lines <= 0 {
		lines = 2
	}
	budget := max(20.0, float64(availW/fontSize)*float64(lines)-7.5)
	runes := []rune(s)
	var b strings.Builder
	var used float64
	for i := 0; i < len(runes); {
		if runes[i] == '[' {
			end := -1
			limit := min(len(runes), i+18)
			for j := i + 1; j < limit; j++ {
				if runes[j] == '[' || runes[j] == '\n' {
					break
				}
				if runes[j] == ']' {
					if j > i+1 {
						end = j
					}
					break
				}
			}
			if end > 0 {
				const emojiW = 1.3
				if used+emojiW > budget {
					break
				}
				for k := i; k <= end; k++ {
					b.WriteRune(runes[k])
				}
				used += emojiW
				i = end + 1
				continue
			}
		}
		r := runes[i]
		w := 1.0
		if r < 0x80 {
			w = 0.55
		}
		if used+w > budget {
			break
		}
		b.WriteRune(r)
		used += w
		i++
	}
	out := strings.TrimRight(b.String(), ".… ")
	if out == "" {
		return ""
	}
	return out + "… "
}

// pluginFeedInlineTailText renders a ~2-line truncated preview paragraph with
// inline emoji support and an interactive inline tail link (e.g. "阅读全文 ∨"
// or "显示全部 ∨") at the exact end of the paragraph, matching www.zhihu.com.
func (a *app) pluginFeedInlineTailText(c *ui.Context, p *pluginApp, key, linkKey, text, linkLabel string, availW, size, lineHeight float32, onClick func()) {
	truncated := feedTruncateInlinePreview(text, availW, size, 2)
	segs := p.noteSegs(truncated, nil)
	pics := emojiPics{}
	offset := 0
	spans := make([]ui.Span, 0, max(1, len(segs)))
	for _, s := range segs {
		switch s.kind {
		case noteSegEmoji:
			if p.img != nil {
				pics[offset] = p.img.getSized(s.url, emojiEdge)
			}
			spans = append(spans, ui.Span{Text: "\uFFFC", ObjectWidth: size * 1.25, ObjectHeight: size * 1.25, ObjectDescent: size * 0.25})
			offset++
		default:
			spans = append(spans, ui.Span{Text: s.text, Size: size})
			offset += utf8.RuneCountInString(s.text)
		}
	}
	if len(spans) == 0 {
		spans = append(spans, ui.Span{Text: "", Size: size})
	}
	moreClicked := false
	rt := ui.RichText(c.Key(key), spans...).FontSize(size).LineHeight(lineHeight).
		TextColor(pal.strong).Cursor(ui.CursorPointer)
	if len(pics) > 0 {
		rt.DrawObjects(pics.draw)
	}
	rt.Children(func() {
		more := ui.Link(c.Key(linkKey), tl(linkLabel), "").FontSize(size).FontWeight(500).
			DecorationColor(ui.RGBA(0, 0, 0, 0))
		more.TextColor(onOff(more.Hovered(), feedBlueTextColor(), feedLinkColor()))
		if more.Clicked() {
			moreClicked = true
			if onClick != nil {
				onClick()
			}
		}
	})
	if rt.Clicked() && !moreClicked && onClick != nil {
		onClick()
	}
}

func (a *app) pluginFeedCollapsedBody(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, author, excerpt string, isPin bool, textW float32) {
	s := p.uiScale()
	preview := excerpt
	if isPin {
		if preview == "" {
			preview = strings.TrimSpace(card.Title)
		}
	} else if card.ContentKind == plugin.ContentKindList {
		if preview == "" {
			preview = strings.TrimSpace(card.Remarks)
		}
	} else if author != "" && preview != "" {
		preview = author + "：" + preview
	} else if preview == "" {
		preview = pluginFirstNonEmpty(card.Remarks, author)
	}

	isInlineExpand := card.ContentKind != "video" &&
		card.ContentKind != plugin.ContentKindGallery &&
		card.ContentKind != plugin.ContentKindList

	actionLink := func(k string) {
		ui.Row(c).AlignItems(ui.Center).Gap(tlPx(12, s)).Children(func() {
			switch card.ContentKind {
			case "video":
				btn := ui.ButtonBase(c.Key(k)).FocusRing(false).Label(tl("播放视频 ▶"))
				btn.Children(func() {
					ui.Text(c, tl("播放视频 ▶")).FontSize(tlFont(14, s)).FontWeight(500).TextColor(onOff(btn.Hovered(), feedBlueTextColor(), feedLinkColor())).SingleLine()
				})
				if btn.Clicked() {
					a.pluginOpenCardFor(p, card)
				}
			case plugin.ContentKindGallery:
				btn := ui.ButtonBase(c.Key(k)).FocusRing(false).Label(tl("查看图集"))
				btn.Children(func() {
					ui.Text(c, tl("查看图集")).FontSize(tlFont(14, s)).FontWeight(500).TextColor(onOff(btn.Hovered(), feedBlueTextColor(), feedLinkColor())).SingleLine()
				})
				if btn.Clicked() {
					a.pluginOpenCardFor(p, card)
				}
			case plugin.ContentKindList:
				if card.Remarks != "" && card.Remarks != preview {
					rawText(c, card.Remarks).FontSize(tlFont(12.8, s)).TextColor(feedMutedColor()).SingleLine().Shrink(1).MinWidth(0)
				}
				btn := ui.ButtonBase(c.Key(k)).FocusRing(false).Label(tl("进入专栏 ›"))
				btn.Children(func() {
					ui.Text(c, tl("进入专栏 ›")).FontSize(tlFont(13.6, s)).FontWeight(500).TextColor(onOff(btn.Hovered(), feedBlueTextColor(), feedLinkColor())).SingleLine()
				})
				if btn.Clicked() {
					a.pluginFeedOpenTitle(p, card)
				}
			}
		})
	}

	renderTextBody := func() {
		if isInlineExpand {
			a.pluginFeedInlineTailText(c, p, key+":preview", key+":more", preview, "阅读全文 ∨", textW, tlFont(14.8, s), 1.68, func() {
				a.pluginFeedToggleExpand(p, card)
			})
			return
		}
		if preview != "" {
			a.pluginRichText(c, p, key+":preview", preview, tlFont(14.8, s), false).LineHeight(1.68).TextColor(pal.text).MaxLines(3)
		}
		actionLink(key + ":more")
	}

	if card.PosterURL != "" {
		ui.Row(c.Key(key)).FillWidth().Gap(tlPx(16, s)).AlignItems(ui.Start).Children(func() {
			covW, covH := tlPx(190.4, s), tlPx(104.8, s)
			if card.ContentKind == plugin.ContentKindList {
				covW, covH = tlPx(88, s), tlPx(88, s)
			}
			covBtn := ui.ButtonBase(c.Key(key + ":cov")).Width(covW).Height(covH).Radius(tlPx(4, s)).Clip().
				Shrink(0).Background(pal.well).FocusRing(false).Label(rawStr(card.Title))
			covBtn.Children(func() {
				if p.img != nil {
					if bmp := p.img.getSized(card.PosterURL, coverEdge); bmp != nil {
						ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade)
					}
				}
				if card.ContentKind == "video" {
					ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Background(ui.RGBA(0, 0, 0, 0.22)).Children(func() {
						ui.Box(c).Size(tlPx(36, s), tlPx(36, s)).Radius(tlPx(18, s)).Center().Background(ui.RGBA(0, 0, 0, 0.56)).Children(func() {
							ui.Icon(c, iconPlay).Size(tlPx(15.2, s), tlPx(15.2, s)).TextColor(white)
						})
					})
				}
			})
			if covBtn.Clicked() {
				switch card.ContentKind {
				case "video", plugin.ContentKindGallery:
					a.pluginOpenCardFor(p, card)
				case plugin.ContentKindList:
					a.pluginFeedOpenTitle(p, card)
				default:
					a.pluginFeedToggleExpand(p, card)
				}
			}

			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(tlPx(6.4, s)).Children(renderTextBody)
		})
		return
	}

	ui.Column(c.Key(key)).FillWidth().Gap(tlPx(6.4, s)).Children(renderTextBody)
}

func (a *app) pluginFeedExpandedBody(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, exp *pluginFeedExpanded, contentW float32, showAuthor bool) {
	s := p.uiScale()
	author := feedCardAuthor(card)
	headline := feedCardHeadline(card)
	v := p.feedVote(card.ID)
	voteCount := max(int64(0), int64(card.HeatValue)+v.delta)

	ui.Column(c.Key(key)).FillWidth().Gap(tlPx(10, s)).Children(func() {
		// Author Bio Row: [35x35 Radius(5) Avatar] + bold 18.5px AuthorName + ", headline" + right-aligned "+ 关注"
		if showAuthor && author != "" {
			ui.Row(c.Key(key + ":author-row")).FillWidth().Gap(tlPx(10, s)).AlignItems(ui.Center).Children(func() {
				a.pluginPersonButton(c, p, key+":author", plugin.NoteUser{
					ID:    card.AuthorID,
					Name:  author,
					Token: card.AuthorToken,
				}, func(hovered bool) {
					ui.Row(c).Gap(tlPx(8, s)).AlignItems(ui.Center).Children(func() {
						a.pluginSquareAvatar(c, p, card.AvatarURL, author, tlPx(28, s), tlPx(4, s))
						rawText(c, author).FontSize(tlFont(14.8, s)).FontWeight(700).
							TextColor(onOff(hovered, pal.accent, pal.strong)).SingleLine()
						if headline != "" {
							rawText(c, ", "+headline).FontSize(tlFont(13.6, s)).TextColor(feedMutedColor()).SingleLine().Shrink(1).MinWidth(0)
						}
					})
				})
				ui.Box(c).Grow(1)
				a.pluginFeedFollowButton(c, p, key+":follow", card)
			})
		}

		// Voters Line: "6182 人赞同了该回答"
		if voteCount > 0 && card.ContentKind != "question" {
			rawText(c, fmt.Sprintf(tl("%s 人赞同了该回答"), feedFormatVoteCount(voteCount))).
				FontSize(tlFont(13.6, s)).TextColor(feedMutedColor()).SingleLine()
		}

		switch {
		case exp.loading && exp.chapter == nil:
			ui.Text(c, tl("正在加载正文…")).FontSize(tlFont(13.6, s)).TextColor(pal.muted).Padding(tlPx(8, s), 0)
		case exp.err != "" && exp.chapter == nil:
			a.pluginErrorBanner(c, key+":err", exp.err, func() {
				a.pluginFeedLoadChapter(p, exp, card.ID, "")
			})
		case exp.chapter != nil:
			a.pluginFeedChapterContent(c, p, key+":ch", exp.chapter, contentW)
		}
	})
}

func (a *app) pluginFeedChapterContent(c *ui.Context, p *pluginApp, key string, ch *plugin.ChapterContent, contentW float32) {
	s := p.uiScale()
	blockImgs := map[int]plugin.ChapterImage{}
	for _, im := range ch.Images {
		if !im.Inline && im.URL != "" {
			blockImgs[im.Index] = im
		}
	}
	lastTextIdx := -1
	for i := len(ch.Paragraphs) - 1; i >= 0; i-- {
		if _, isImg := blockImgs[i]; isImg {
			continue
		}
		if strings.TrimSpace(strings.ReplaceAll(ch.Paragraphs[i], "\uFFFC", "")) != "" {
			lastTextIdx = i
			break
		}
	}
	maxImgW := max(260, contentW)
	// One selection over the paragraphs, so a drag selects across them.
	ui.Column(c.Key(key + ":body")).FillWidth().Gap(tlPx(10, s)).Selectable().Children(func() {
		for i, para := range ch.Paragraphs {
			if im, ok := blockImgs[i]; ok {
				imgW := min(maxImgW, tlPx(560, s))
				imgH := imgW * 0.56
				if im.Ratio > 0 {
					imgH = min(tlPx(512, s), max(tlPx(120, s), imgW*float32(im.Ratio)))
				}
				box := ui.Box(c.Key(fmt.Sprintf("%s:img:%d", key, i))).Width(imgW).Height(imgH).
					Radius(tlPx(5.6, s)).Clip().Background(pal.well)
				box.Children(func() {
					if p.img != nil {
						if bmp := p.img.getSized(im.URL, 960); bmp != nil {
							ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Contain).Transition(coverFade)
						}
					}
				})
				continue
			}
			txt := strings.TrimSpace(strings.ReplaceAll(para, "\uFFFC", ""))
			if txt == "" {
				continue
			}
			if i == lastTextIdx && (strings.HasPrefix(txt, "发布于 ") || strings.HasPrefix(txt, "编辑于 ")) {
				rawText(c, txt).FontSize(tlFont(12.8, s)).LineHeight(1.5).TextColor(feedMutedColor()).Padding(tlPx(4, s), 0, 0, 0)
				continue
			}
			a.pluginRichText(c, p, fmt.Sprintf("%s:p:%d", key, i), txt, tlFont(14.8, s), true).LineHeight(1.74).TextColor(pal.strong)
		}
	})
	if strings.TrimSpace(ch.Notice) != "" {
		ui.Row(c.Key(key+":notice")).FillWidth().Padding(tlPx(9.6, s), tlPx(12, s)).Gap(tlPx(9.6, s)).Radius(tlPx(5.6, s)).AlignItems(ui.Center).
			Background(pal.accent.Alpha(0.08)).Border(1, pal.accent.Alpha(0.22)).Children(func() {
			rawText(c, ch.Notice).FontSize(tlFont(12.4, s)).TextColor(pal.text).Grow(1).Shrink(1).MinWidth(0)
			if !p.authInfo.SignedIn {
				if ui.Button(c.Key(key+":notice-login"), tl("登录知乎")).Clicked() {
					a.pluginOpenAuth(p)
				}
			}
		})
	}
}

// ---------- Iconic Zhihu Action Bar ----------

func (a *app) pluginFeedActionBar(c *ui.Context, p *pluginApp, key string, card plugin.CatalogCard, exp *pluginFeedExpanded) {
	s := p.uiScale()
	v := p.feedVote(card.ID)
	voteCount := max(int64(0), int64(card.HeatValue)+v.delta)
	commentN, _ := strconv.Atoi(strings.TrimSpace(card.Score))
	cb := p.feed.comments[card.ID]
	commentsOpen := cb != nil && cb.open

	ui.Row(c.Key(key)).FillWidth().Gap(tlPx(17.6, s)).AlignItems(ui.Center).Wrap().Children(func() {
		// Paired upvote + downvote pill buttons (Height 40, Radius 4, rgba(23,114,246,0.10))
		ui.Row(c.Key(key + ":vote-pair")).Gap(tlPx(4, s)).AlignItems(ui.Center).Children(func() {
			upLbl := tl("赞同")
			if v.voted {
				upLbl = tl("已赞同")
			}
			if voteCount > 0 {
				upLbl += " " + feedFormatVoteCount(voteCount)
			}
			upBtn := ui.ButtonBase(c.Key(key + ":up")).Height(tlPx(32, s)).PaddingX(tlPx(12, s)).Gap(tlPx(4.8, s)).Radius(tlPx(3.2, s)).
				AlignItems(ui.Center).FocusRing(false).Label(rawStr(upLbl))
			upTint := onOff(pal.dark, float32(0.16), 0.10)
			upHoverTint := onOff(pal.dark, float32(0.24), 0.16)
			upBg := onOff(v.voted, pal.accent, onOff(upBtn.Hovered(), pal.accent.Alpha(upHoverTint), pal.accent.Alpha(upTint)))
			upFg := onOff(v.voted, white, feedBlueTextColor())
			upBtn.Background(upBg).Children(func() {
				ui.Icon(c, iconVoteUp).Size(tlPx(10.8, s), tlPx(10.8, s)).TextColor(upFg)
				rawText(c, upLbl).FontSize(tlFont(13.6, s)).FontWeight(600).TextColor(upFg).SingleLine()
			})
			if upBtn.Clicked() {
				a.pluginFeedToggleVote(p, card.ID, true)
			}

			downBtn := ui.ButtonBase(c.Key(key+":down")).Size(tlPx(30.4, s), tlPx(32, s)).Radius(tlPx(3.2, s)).Center().
				FocusRing(false).Label(tl("反对"))
			downBg := onOff(v.downvoted, pal.accent, onOff(downBtn.Hovered(), pal.accent.Alpha(upHoverTint), pal.accent.Alpha(upTint)))
			downFg := onOff(v.downvoted, white, feedBlueTextColor())
			downBtn.Background(downBg).Children(func() {
				ui.Icon(c, iconVoteDown).Size(tlPx(10.8, s), tlPx(10.8, s)).TextColor(downFg)
			})
			if downBtn.Clicked() {
				a.pluginFeedToggleVote(p, card.ID, false)
			}
		})

		// Comment / Answer count button (toggles to 收起评论 when open)
		isQuestion := card.ContentKind == "question"
		var cmtText string
		switch {
		case !isQuestion && commentsOpen:
			cmtText = tl("收起评论")
		case isQuestion && commentN > 0:
			cmtText = fmt.Sprintf(tl("%d 条回答"), commentN)
		case isQuestion:
			cmtText = tl("查看回答")
		case commentN > 0:
			cmtText = fmt.Sprintf(tl("%d 条评论"), commentN)
		default:
			cmtText = tl("添加评论")
		}
		cmtBtn := ui.ButtonBase(c.Key(key + ":cm")).Height(tlPx(30.4, s)).PaddingX(tlPx(2.4, s)).Gap(tlPx(4.8, s)).Radius(tlPx(4, s)).
			AlignItems(ui.Center).FocusRing(false).Label(rawStr(cmtText))
		cmtFg := onOff(commentsOpen, feedMutedColor(), onOff(cmtBtn.Hovered(), pal.text, feedMutedColor()))
		cmtBtn.Children(func() {
			ui.Icon(c, iconComment).Size(tlPx(14, s), tlPx(14, s)).TextColor(cmtFg)
			rawText(c, cmtText).FontSize(tlFont(13.6, s)).TextColor(cmtFg).SingleLine()
		})
		if cmtBtn.Clicked() {
			if isQuestion {
				a.pluginFeedOpenQuestion(p, pluginFirstNonEmpty(card.WorkID, card.ID), card)
			} else {
				box := p.feedCommentBox(card.ID)
				box.open = !box.open
				if box.open && !box.cm.loaded && !box.cm.loading {
					a.pluginLoadComments(p, box.cm, true)
				}
			}
		}

		// Collect (★ 收藏)
		colLbl := onOff(v.collected, "已收藏", "收藏")
		colBtn := ui.ButtonBase(c.Key(key + ":col")).Height(tlPx(30.4, s)).PaddingX(tlPx(2.4, s)).Gap(tlPx(4.8, s)).Radius(tlPx(4, s)).
			AlignItems(ui.Center).FocusRing(false).Label(tl(colLbl))
		colFg := onOff(v.collected, pal.accent, onOff(colBtn.Hovered(), pal.text, feedMutedColor()))
		colBtn.Children(func() {
			ui.Icon(c, iconStar).Size(tlPx(14, s), tlPx(14, s)).TextColor(colFg)
			ui.Text(c, tl(colLbl)).FontSize(tlFont(13.6, s)).TextColor(colFg).SingleLine()
		})
		if colBtn.Clicked() {
			a.pluginFeedToggleCollect(p, card.ID)
		}

		// Immersive full-screen reader
		if pluginReaderOf(p) != nil && card.ContentKind != "video" && card.ContentKind != plugin.ContentKindGallery && card.ContentKind != plugin.ContentKindList {
			rdBtn := ui.ButtonBase(c.Key(key + ":reader")).Height(tlPx(30.4, s)).PaddingX(tlPx(2.4, s)).Gap(tlPx(4.8, s)).Radius(tlPx(4, s)).
				AlignItems(ui.Center).FocusRing(false).Label(tl("沉浸阅读"))
			rdFg := onOff(rdBtn.Hovered(), pal.accent, feedMutedColor())
			rdBtn.Children(func() {
				ui.Icon(c, iconBookOpen).Size(tlPx(14, s), tlPx(14, s)).TextColor(rdFg)
				ui.Text(c, tl("沉浸阅读")).FontSize(tlFont(13.6, s)).TextColor(rdFg).SingleLine()
			})
			if rdBtn.Clicked() {
				a.pluginOpenReaderWork(p, card)
			}
		}

		// Right-aligned 收起 ∧ when expanded (matching zhihu.com 03-ego-expanded.png)
		if exp != nil && exp.open {
			ui.Box(c).Grow(1)
			colBtn := ui.ButtonBase(c.Key(key + ":collapse")).Height(tlPx(30.4, s)).PaddingX(tlPx(6.4, s)).Radius(tlPx(4, s)).
				AlignItems(ui.Center).FocusRing(false).Label(tl("收起 ∧"))
			if colBtn.Hovered() {
				colBtn.Background(pal.hover)
			}
			colBtn.Children(func() {
				ui.Text(c, tl("收起 ∧")).FontSize(tlFont(13.6, s)).FontWeight(500).
					TextColor(onOff(colBtn.Hovered(), pal.accent, feedMutedColor())).SingleLine()
			})
			if colBtn.Clicked() {
				exp.open = false
			}
		}
	})
}

// ---------- Inline Bordered Zhihu Comments Panel ----------

func (a *app) pluginFeedInlineComments(c *ui.Context, p *pluginApp, key string, box *pluginFeedCommentBox, countHint int) {
	s := p.uiScale()
	cm := box.cm
	if cm == nil {
		return
	}
	a.pluginEnsureEmojis(p)
	if !cm.loaded && !cm.loading && cm.err == "" {
		a.pluginLoadComments(p, cm, !box.sortLatest)
	}
	ui.Column(c.Key(key)).FillWidth().Margin(tlPx(4.8, s), 0, 0, 0).Gap(tlPx(11.2, s)).Children(func() {
		// Top Composer Row OUTSIDE the bordered comment list card (matching Zhihu Web)
		if _, ok := p.commentsPoster(); ok {
			a.pluginFeedCommentComposer(c, p, key+":post", cm)
		}

		// Bordered N 条评论 list card below composer
		panelBg := onOff(pal.dark, pal.well.Alpha(0.45), pal.raised)
		displayCount := max(countHint, len(cm.items))
		headTitle := tl("评论")
		if displayCount > 0 {
			headTitle = fmt.Sprintf(tl("%d 条评论"), displayCount)
		}
		ui.Column(c.Key(key+":list")).FillWidth().Radius(tlPx(4.8, s)).
			Background(panelBg).Border(1, pal.cardBorder).Children(func() {
			// Header bar: "27 条评论" on left, segmented [ 默认 | 最新 ] + close × on right
			ui.Row(c.Key(key+":head")).FillWidth().Padding(tlPx(12.8, s), tlPx(19.2, s)).Gap(tlPx(9.6, s)).AlignItems(ui.Center).Children(func() {
				rawText(c, headTitle).FontSize(tlFont(14.8, s)).FontWeight(700).TextColor(pal.strong).Grow(1)
				if cm.loading && len(cm.items) == 0 {
					ui.Text(c, tl("载入中…")).FontSize(tlFont(12.4, s)).TextColor(pal.muted)
				}
				segBg := onOff(pal.dark, pal.well, ui.Hex("#F6F6F6"))
				ui.Row(c.Key(key + ":sort")).Height(tlPx(28.8, s)).Padding(tlPx(2.4, s)).Gap(tlPx(1.6, s)).Radius(tlPx(4.8, s)).
					AlignItems(ui.Center).Background(segBg).Children(func() {
					sortOpt := func(id, lbl string, latest bool) {
						active := box.sortLatest == latest
						b := ui.ButtonBase(c.Key(key + ":sort:" + id)).Height(tlPx(24, s)).PaddingX(tlPx(11.2, s)).Radius(tlPx(3.2, s)).
							Center().FocusRing(false).Label(tl(lbl))
						if active {
							b.Background(onOff(pal.dark, pal.raised, white)).
								Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.08))
						}
						b.Children(func() {
							ui.Text(c, tl(lbl)).FontSize(tlFont(12.4, s)).FontWeight(onOff(active, 600, 400)).
								TextColor(onOff(active, pal.strong, onOff(b.Hovered(), pal.strong, feedMutedColor()))).SingleLine()
						})
						if b.Clicked() && box.sortLatest != latest {
							box.sortLatest = latest
							if cm.cancel != nil {
								cm.cancel()
								cm.cancel = nil
							}
							cm.loading = false
							cm.items = nil
							cm.loaded = false
							cm.err = ""
							cm.hasMore = false
							cm.expanded = map[string]*pluginReplyState{}
							cm.cursor = onOff(box.sortLatest, "order:ts", "")
							a.pluginLoadComments(p, cm, false)
						}
					}
					sortOpt("score", "默认", false)
					sortOpt("ts", "最新", true)
				})
				if iconButton(c.Key(key+":close"), iconClose, tlPx(12.8, s), pal.muted, "关闭评论").Clicked() {
					box.open = false
				}
			})
			ui.Box(c).Height(1).FillWidth().Background(pal.hairline)

			if cm.err != "" && len(cm.items) == 0 {
				ui.Column(c).FillWidth().Padding(tlPx(14.4, s), tlPx(19.2, s)).Children(func() {
					a.pluginErrorBanner(c, key+":err", cm.err, func() {
						cm.cursor = onOff(box.sortLatest, "order:ts", "")
						a.pluginLoadComments(p, cm, false)
					})
				})
			} else if cm.loaded && len(cm.items) == 0 && cm.err == "" {
				ui.Row(c).FillWidth().Padding(tlPx(16, s), tlPx(19.2, s)).Children(func() {
					ui.Text(c, tl("还没有评论，来抢沙发")).FontSize(tlFont(13.6, s)).TextColor(pal.muted)
				})
			}

			for idx, it := range cm.items {
				if idx > 0 {
					ui.Box(c).Height(1).Background(pal.hairline).Margin(0, tlPx(19.2, s), 0, tlPx(60.8, s))
				}
				item := it
				a.pluginFeedCommentItem(c, p, key+":"+item.ID, cm, item)
			}

			if cm.hasMore {
				ui.Row(c).FillWidth().Padding(tlPx(6.4, s), tlPx(19.2, s), tlPx(14.4, s), tlPx(19.2, s)).AlignItems(ui.Center).Children(func() {
					lbl := onOff(cm.loading, "载入中…", "展开更多评论")
					moreBtn := ui.ButtonBase(c.Key(key + ":more")).Height(tlPx(30.4, s)).PaddingX(tlPx(9.6, s)).Radius(tlPx(4, s)).
						AlignItems(ui.Center).FocusRing(false).Disabled(cm.loading).Label(tl(lbl))
					moreBtn.Children(func() {
						ui.Text(c, tl(lbl)).FontSize(tlFont(13.2, s)).FontWeight(500).TextColor(onOff(moreBtn.Hovered(), feedBlueTextColor(), feedLinkColor()))
					})
					if moreBtn.Clicked() {
						a.pluginLoadComments(p, cm, false)
					}
				})
			}
		})
	})
}

func (a *app) pluginFeedAuthorBadge(c *ui.Context, p *pluginApp) {
	s := p.uiScale()
	ui.Box(c).Height(tlPx(17.6, s)).PaddingX(tlPx(5.6, s)).Radius(tlPx(3.2, s)).Center().Shrink(0).
		Background(onOff(pal.dark, pal.well, ui.Hex("#F1F2F5"))).Children(func() {
		ui.Text(c, tl("作者")).FontSize(tlFont(11.2, s)).FontWeight(500).TextColor(feedMutedColor()).SingleLine()
	})
}

func (a *app) pluginFeedCommentFooter(c *ui.Context, p *pluginApp, cm *pluginComments, key string, it plugin.CommentItem, fontSize, iconSize float32) {
	s := p.uiScale()
	liked, likeCount := feedCommentLikeState(p, it.ID, it.Liked, it.LikeCount)
	meta := it.TimeText
	if it.Location != "" {
		if meta != "" {
			meta += " · "
		}
		meta += it.Location
	}

	ui.Row(c.Key(key + ":foot")).FillWidth().Gap(tlPx(9.6, s)).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(0).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
			if meta != "" {
				rawText(c, meta).FontSize(fontSize).TextColor(feedMutedColor()).SingleLine()
			}
			if it.Pinned {
				if meta != "" {
					rawText(c, " · ").FontSize(fontSize).TextColor(feedMutedColor()).SingleLine()
				}
				ui.Text(c, tl("作者置顶")).FontSize(fontSize).TextColor(feedMutedColor()).SingleLine()
			}
		})
		ui.Box(c).Grow(1)
		ui.Row(c).Gap(tlPx(16, s)).AlignItems(ui.Center).Shrink(0).Children(func() {
			if _, ok := p.commentsPoster(); ok {
				rep := ui.ButtonBase(c.Key(key + ":rep")).Row().Gap(tlPx(4, s)).AlignItems(ui.Center).
					FocusRing(false).Label(tl("回复"))
				repFg := onOff(rep.Hovered(), pal.accent, feedMutedColor())
				rep.Children(func() {
					ui.Icon(c, iconComment).Size(iconSize, iconSize).TextColor(repFg)
					ui.Text(c, tl("回复")).FontSize(fontSize).TextColor(repFg).SingleLine()
				})
				if rep.Clicked() {
					cm.replyTo = it.ID
					cm.replyName = it.Author
					cm.wantFocus = true
				}
			}

			likeLbl := tl("赞")
			if likeCount > 0 {
				likeLbl = feedFormatVoteCount(likeCount)
			}
			likeBtn := ui.ButtonBase(c.Key(key + ":like")).Row().Gap(tlPx(4, s)).AlignItems(ui.Center).
				FocusRing(false).Label(rawStr(likeLbl))
			likeFg := onOff(liked, ui.Hex("#F1403C"), onOff(likeBtn.Hovered(), pal.strong, feedMutedColor()))
			likeBtn.Children(func() {
				ui.Icon(c, iconHeartFill).Size(iconSize, iconSize).TextColor(likeFg)
				rawText(c, likeLbl).FontSize(fontSize).TextColor(likeFg).SingleLine()
			})
			if likeBtn.Clicked() {
				a.pluginFeedToggleCommentLike(p, it.ID, it.Liked)
			}
		})
	})
}

func (a *app) pluginFeedReplyItem(c *ui.Context, p *pluginApp, cm *pluginComments, key string, r plugin.CommentReplyItem) {
	s := p.uiScale()
	who := plugin.NoteUser{ID: r.AuthorID, Name: r.Author, Token: r.AuthorToken}
	ui.Row(c.Key(key)).FillWidth().Gap(tlPx(8, s)).AlignItems(ui.Start).Children(func() {
		a.pluginPersonButton(c, p, key+":av", who, func(bool) {
			a.pluginSquareAvatar(c, p, r.Avatar, r.Author, tlPx(25.6, s), tlPx(4, s))
		})
		ui.Column(c).Gap(tlPx(4.8, s)).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(tlPx(4.8, s)).AlignItems(ui.Center).Wrap().Children(func() {
				a.pluginPersonButton(c, p, key+":name", who, func(hovered bool) {
					rawText(c, r.Author).FontSize(tlFont(14.4, s)).FontWeight(700).
						TextColor(onOff(hovered, pal.accent, pal.strong)).SingleLine()
				})
				if r.IsAuthor {
					a.pluginFeedAuthorBadge(c, p)
				}
				if r.ReplyTo != "" {
					ui.Text(c, tl("回复")).FontSize(tlFont(13.2, s)).TextColor(feedMutedColor()).SingleLine()
					rawText(c, r.ReplyTo).FontSize(tlFont(14.4, s)).FontWeight(700).TextColor(pal.strong).SingleLine()
				}
			})
			a.pluginRichText(c, p, key+":txt", r.Text, tlFont(14.8, s), true).LineHeight(1.66).TextColor(pal.strong).Selectable()
			a.pluginNoteCommentPics(c, p, key, r.CommentItem)
			a.pluginFeedCommentFooter(c, p, cm, key, r.CommentItem, tlFont(12.4, s), tlPx(12.8, s))
		})
	})
}

func (a *app) pluginFeedCommentItem(c *ui.Context, p *pluginApp, key string, cm *pluginComments, it plugin.CommentItem) {
	s := p.uiScale()
	who := plugin.NoteUser{ID: it.AuthorID, Name: it.Author, Token: it.AuthorToken}
	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(14.4, s), tlPx(19.2, s)).Gap(tlPx(6.4, s)).Children(func() {
		ui.Row(c).FillWidth().Gap(tlPx(9.6, s)).AlignItems(ui.Start).Children(func() {
			a.pluginPersonButton(c, p, key+":av", who, func(bool) {
				a.pluginSquareAvatar(c, p, it.Avatar, it.Author, tlPx(32, s), tlPx(4.8, s))
			})
			ui.Column(c).Gap(tlPx(4.8, s)).Grow(1).Shrink(1).MinWidth(0).Children(func() {
				ui.Row(c).Gap(tlPx(6.4, s)).AlignItems(ui.Center).Children(func() {
					a.pluginPersonButton(c, p, key+":name", who, func(hovered bool) {
						rawText(c, it.Author).FontSize(tlFont(14.8, s)).FontWeight(700).
							TextColor(onOff(hovered, pal.accent, pal.strong)).SingleLine()
					})
					if it.IsAuthor {
						a.pluginFeedAuthorBadge(c, p)
					}
				})
				a.pluginRichText(c, p, key+":txt", it.Text, tlFont(14.8, s), true).LineHeight(1.68).TextColor(pal.strong).Selectable()
				a.pluginNoteCommentPics(c, p, key, it)
				a.pluginFeedCommentFooter(c, p, cm, key, it, tlFont(12.8, s), tlPx(13.6, s))

				// Nested replies (pre-expanded + lazy expansion)
				rs := cm.expanded[it.ID]
				if rs != nil {
					a.pluginReplyBlock(c, p, cm, it, rs)
				} else if len(it.Replies) > 0 || it.ReplyCount > 0 {
					ui.Column(c.Key(key+":pre-reps")).FillWidth().Gap(tlPx(11.2, s)).Margin(tlPx(8, s), 0, 0, 0).Children(func() {
						for _, rep := range it.Replies {
							a.pluginFeedReplyItem(c, p, cm, key+":pr:"+rep.ID, rep)
						}
						if it.ReplyCount > int64(len(it.Replies)) || it.ReplyHasMore {
							a.pluginReplyBlock(c, p, cm, it, nil)
						}
					})
				}
			})
		})
	})
}

func (a *app) pluginFeedCommentComposer(c *ui.Context, p *pluginApp, key string, cm *pluginComments) {
	s := p.uiScale()
	ui.Column(c.Key(key)).FillWidth().Gap(tlPx(6.4, s)).Children(func() {
		if cm.replyTo != "" {
			ui.Row(c).Gap(tlPx(6.4, s)).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tl("回复 @"+cm.replyName)).FontSize(tlFont(12.4, s)).FontWeight(600).TextColor(pal.accent).Grow(1)
				if iconButton(c.Key(key+":cancel"), iconClose, tlPx(11.2, s), pal.muted, "取消回复").Clicked() {
					cm.replyTo = ""
					cm.replyName = ""
				}
			})
		}
		var emojiBtn ui.Element
		hasEmojis := len(p.wf.emojis) > 0
		ui.Row(c).FillWidth().Gap(tlPx(9.6, s)).AlignItems(ui.Center).Children(func() {
			a.pluginSquareAvatar(c, p, "", pluginFirstNonEmpty(p.authInfo.Nickname, tl("知")), tlPx(36.8, s), tlPx(4.8, s))
			focused := c.Focused(cm.inputBox)
			ui.Row(c.Key(key+":box")).Grow(1).MinWidth(0).Height(tlPx(38.4, s)).Radius(tlPx(4.8, s)).
				Padding(0, tlPx(6.4, s), 0, tlPx(12.8, s)).Gap(tlPx(6.4, s)).AlignItems(ui.Center).
				Background(pal.raised).
				Border(1, onOff(focused, pal.accent.Alpha(0.65), pal.cardBorder)).Children(func() {
				ph := "理性发言，友善互动"
				if cm.replyTo != "" {
					ph = "写下回复内容…"
				}
				in := ui.TextInputBase(c.Key(key+":in"), &cm.draft).Bind(&cm.inputBox).Grow(1).MinWidth(0).
					Placeholder(tl(ph)).FontSize(tlFont(14.4, s)).Label(tl("评论输入框"))
				if cm.wantFocus {
					in.Focus()
					cm.wantFocus = false
				}
				if in.Submitted() {
					a.pluginPostComment(p, cm)
				}
				if hasEmojis {
					eb := ui.ButtonBase(c.Key(key+":emoji")).Size(tlPx(30.4, s), tlPx(30.4, s)).Radius(tlPx(4.8, s)).Center().
						FocusRing(false).Label(tl("选择表情"))
					emojiBtn = eb
					if cm.emojiOpen || eb.Hovered() {
						eb.Background(pal.hover)
					}
					eb.Children(func() {
						ui.Icon(c, iconSmile).Size(tlPx(16, s), tlPx(16, s)).TextColor(onOff(cm.emojiOpen || eb.Hovered(), pal.accent, feedMutedColor()))
					})
					if eb.Clicked() {
						cm.emojiOpen = !cm.emojiOpen
					}
				}
				disabled := cm.sending || strings.TrimSpace(cm.draft) == ""
				sendBtn := ui.ButtonBase(c.Key(key + ":send")).Height(tlPx(28.8, s)).PaddingX(tlPx(12.8, s)).Radius(tlPx(4, s)).Center().
					FocusRing(false).Disabled(disabled).Label(tl("发布"))
				sendBtn.Background(onOff(disabled, pal.accent.Alpha(0.35), onOff(sendBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent)))
				sendBtn.Children(func() {
					ui.Text(c, tl(onOff(cm.sending, "…", "发布"))).FontSize(tlFont(13.2, s)).FontWeight(600).TextColor(white).SingleLine()
				})
				if sendBtn.Clicked() {
					a.pluginPostComment(p, cm)
				}
			})
		})
		if cm.emojiOpen && hasEmojis {
			keys := make([]string, 0, len(p.wf.emojis))
			for k := range p.wf.emojis {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			ui.PopoverBase(c.Key(key+":emoji-pop"), emojiBtn, &cm.emojiOpen, func(panel ui.Element) {
				panel.AttachTo(emojiBtn, ui.AnchorTop, ui.AnchorBottom).Margin(tlPx(6.4, s), 0, tlPx(6.4, s), 0).
					Width(tlPx(252.8, s)).Height(tlPx(208, s)).Padding(tlPx(8, s)).Radius(tlPx(8, s)).
					Background(pal.raised).Border(1, pal.cardBorder).Shadow(0, 8, 24, 0, ui.RGBA(0, 0, 0, 0.16)).Label(tl("常用表情"))
				ui.Scroll(c.Key(key + ":emoji-scroll")).Fill().Children(func() {
					const cols = 7
					ui.Column(c).Gap(tlPx(3.2, s)).Children(func() {
						for rowStart := 0; rowStart < len(keys); rowStart += cols {
							end := min(rowStart+cols, len(keys))
							ui.Row(c.Key(rowStart)).Gap(tlPx(3.2, s)).AlignItems(ui.Center).Children(func() {
								for _, name := range keys[rowStart:end] {
									n := name
									u := p.wf.emojis[n]
									cell := ui.ButtonBase(c.Key(key+":em:"+n)).Size(tlPx(30.4, s), tlPx(30.4, s)).Radius(tlPx(5.6, s)).Center().
										FocusRing(false).Label(rawStr(n))
									if cell.Hovered() {
										cell.Background(pal.hover)
									}
									cell.Children(func() {
										if p.img != nil {
											if bmp := p.img.getSized(u, emojiEdge); bmp != nil {
												ui.Image(c, bmp).Size(tlPx(20.8, s), tlPx(20.8, s))
												return
											}
										}
										rawText(c, strings.Trim(n, "[]")).FontSize(tlFont(8, s)).TextColor(pal.muted).SingleLine()
									})
									if cell.Clicked() {
										cm.draft += n
										cm.wantFocus = true
									}
								}
							})
						}
					})
				})
			})
		}
		if cm.postErr != "" {
			rawText(c, cm.postErr).FontSize(tlFont(12, s)).TextColor(pal.danger)
		}
	})
}

// ---------- 热榜 Tab (zhihu.com/hot) ----------

func (a *app) pluginFeedHotRow(c *ui.Context, p *pluginApp, key string, rank int, card plugin.CatalogCard, mainW float32) {
	s := p.uiScale()
	title := pluginFirstNonEmpty(card.Title, card.ID)
	exp := p.feedExpanded(card.ID)
	rankColor := onOff(rank <= 3, feedRankTopColor(), feedRankRestColor())
	rankSize := onOff(rank <= 3, tlFont(18.8, s), tlFont(16.8, s))

	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(16, s), tlPx(20, s)).Gap(tlPx(10, s)).Children(func() {
		ui.Row(c.Key(key + ":row")).FillWidth().Gap(tlPx(12, s)).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Width(tlPx(33.6, s)).Shrink(0).Padding(tlPx(2.4, s), 0, 0, 0).Center().Children(func() {
				rawText(c, strconv.Itoa(rank)).FontSize(rankSize).FontWeight(700).TextColor(rankColor).SingleLine()
			})

			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(tlPx(6.4, s)).Children(func() {
				titleBtn := ui.ButtonBase(c.Key(key + ":title")).FillWidth().Justify(ui.Start).
					FocusRing(false).Label(rawStr(title))
				titleBtn.Children(func() {
					rawText(c, title).FontSize(tlFont(18, s)).FontWeight(700).LineHeight(1.42).MaxLines(2).
						TextColor(onOff(titleBtn.Hovered(), feedLinkColor(), pal.strong))
				})
				if titleBtn.Clicked() {
					a.pluginFeedOpenTitle(p, card)
				}

				if desc := strings.TrimSpace(card.Description); desc != "" && !exp.open {
					rawText(c, desc).FontSize(tlFont(14.4, s)).LineHeight(1.55).TextColor(pal.text).MaxLines(2)
				}

				ui.Row(c).Gap(tlPx(16, s)).AlignItems(ui.Center).Wrap().Children(func() {
					if card.Remarks != "" {
						ui.Row(c).Gap(tlPx(4, s)).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconFlame).Size(tlPx(14, s), tlPx(14, s)).TextColor(feedMutedColor())
							rawText(c, card.Remarks).FontSize(tlFont(13.6, s)).TextColor(feedMutedColor()).SingleLine()
						})
					}

					expLbl := onOff(exp.open, "收起 ∧", "阅读全文 ∨")
					expBtn := ui.ButtonBase(c.Key(key + ":exp-btn")).FocusRing(false).Label(tl(expLbl))
					expBtn.Children(func() {
						ui.Text(c, tl(expLbl)).FontSize(tlFont(13.6, s)).FontWeight(500).
							TextColor(onOff(expBtn.Hovered(), pal.accent, feedMutedColor())).SingleLine()
					})
					if expBtn.Clicked() {
						a.pluginFeedToggleExpand(p, card)
					}

					qBtn := ui.ButtonBase(c.Key(key + ":open-q")).FocusRing(false).Label(tl("查看问题 ›"))
					qBtn.Children(func() {
						ui.Text(c, tl("查看问题 ›")).FontSize(tlFont(13.6, s)).TextColor(onOff(qBtn.Hovered(), pal.accent, feedMutedColor())).SingleLine()
					})
					if qBtn.Clicked() {
						a.pluginFeedOpenQuestion(p, pluginFirstNonEmpty(card.WorkID, card.ID), card)
					}

					if pluginReaderOf(p) != nil {
						rdBtn := ui.ButtonBase(c.Key(key + ":reader")).FocusRing(false).Label(tl("沉浸阅读"))
						rdBtn.Children(func() {
							ui.Text(c, tl("沉浸阅读")).FontSize(tlFont(13.6, s)).TextColor(onOff(rdBtn.Hovered(), pal.accent, feedMutedColor())).SingleLine()
						})
						if rdBtn.Clicked() {
							a.pluginOpenReaderWork(p, card)
						}
					}
				})
			})

			if card.PosterURL != "" {
				thumbBtn := ui.ButtonBase(c.Key(key + ":thumb")).Width(tlPx(190.4, s)).Height(tlPx(104.8, s)).Radius(tlPx(4, s)).Clip().
					Shrink(0).Background(pal.well).FocusRing(false).Label(rawStr(title))
				thumbBtn.Children(func() {
					if p.img != nil {
						if bmp := p.img.getSized(card.PosterURL, coverEdge); bmp != nil {
							ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover).Transition(coverFade)
						}
					}
				})
				if thumbBtn.Clicked() {
					a.pluginFeedOpenTitle(p, card)
				}
			}
		})

		if exp.open {
			ui.Column(c.Key(key+":exp-wrap")).FillWidth().Padding(tlPx(4, s), 0, 0, tlPx(45.6, s)).Children(func() {
				a.pluginFeedExpandedBody(c, p, key+":exp", card, exp, mainW-tlPx(85.6, s), true)
			})
		}
	})
}

// ---------- In-Feed Question Detail Page ----------

func (a *app) pluginFeedQuestionView(c *ui.Context, p *pluginApp, pg *pluginPage) {
	s := p.uiScale()
	fq := pg.feedQ
	if fq == nil {
		return
	}
	prefix := "pl-" + p.id + "-feedq:" + fq.qid
	var followersText, visitsText string
	totalAns := 0
	if fq.detail != nil {
		followersText, visitsText = feedParseQuestionStats(fq.detail.EpisodeProgressText)
		if fq.detail.TotalEpisodeCount > totalAns {
			totalAns = fq.detail.TotalEpisodeCount
		}
	}

	a.pluginFeedCanvas(c, p, prefix+"-scroll", &fq.scroll, func(mainW float32) {
		// Question Header Card (06-ego-question-top.png)
		ui.Column(c.Key(prefix+"-head")).FillWidth().Padding(tlPx(20, s), tlPx(24, s)).Gap(tlPx(12, s)).Radius(tlPx(4, s)).
			Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
			ui.Row(c.Key(prefix + ":head-top")).FillWidth().Gap(tlPx(16, s)).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(tlPx(9.6, s)).Children(func() {
					// Light-blue Topic Pills
					if len(fq.card.Genres) > 0 {
						ui.Row(c.Key(prefix + ":topics")).Gap(tlPx(8, s)).Wrap().Children(func() {
							for idx, topic := range fq.card.Genres {
								tp := strings.TrimSpace(topic)
								if tp == "" {
									continue
								}
								pill := ui.ButtonBase(c.Key(fmt.Sprintf("%s:tp:%d", prefix, idx))).
									Height(tlPx(27.2, s)).PaddingX(tlPx(12, s)).Radius(tlPx(13.6, s)).Center().FocusRing(false).Label(rawStr(tp))
								pill.Background(onOff(pill.Hovered(), pal.accent.Alpha(0.18), feedTopicBgColor()))
								pill.Children(func() {
									rawText(c, tp).FontSize(tlFont(12.8, s)).FontWeight(500).TextColor(feedBlueTextColor()).SingleLine()
								})
								if pill.Clicked() {
									a.pluginSearchFor(p, tp)
								}
							}
						})
					}
					// 27px bold Question Title
					rawText(c, pluginFirstNonEmpty(fq.card.Title, fq.qid)).FontSize(tlFont(21.6, s)).FontWeight(700).
						LineHeight(1.4).TextColor(pal.strong)
				})

				// Two-column 关注者 / 被浏览 NumberBoard on right
				if followersText != "" || visitsText != "" {
					ui.Row(c.Key(prefix+":stats")).Shrink(0).Gap(tlPx(14.4, s)).AlignItems(ui.Center).Padding(tlPx(4, s), 0, 0, 0).Children(func() {
						if followersText != "" {
							ui.Column(c).AlignItems(ui.Center).Gap(tlPx(3.2, s)).Children(func() {
								ui.Text(c, tl("关注者")).FontSize(tlFont(12.8, s)).TextColor(feedMutedColor()).SingleLine()
								rawText(c, followersText).FontSize(tlFont(17.6, s)).FontWeight(700).TextColor(pal.strong).SingleLine()
							})
						}
						if followersText != "" && visitsText != "" {
							ui.Box(c).Width(1).Height(tlPx(33.6, s)).Background(pal.hairline)
						}
						if visitsText != "" {
							ui.Column(c).AlignItems(ui.Center).Gap(tlPx(3.2, s)).Children(func() {
								ui.Text(c, tl("被浏览")).FontSize(tlFont(12.8, s)).TextColor(feedMutedColor()).SingleLine()
								rawText(c, visitsText).FontSize(tlFont(17.6, s)).FontWeight(700).TextColor(pal.strong).SingleLine()
							})
						}
					})
				}
			})

			// Expandable Question Description (… 显示全部 ∨)
			if desc := strings.TrimSpace(fq.card.Description); desc != "" {
				longDesc := len([]rune(desc)) > 90
				if longDesc && !fq.descExpanded {
					a.pluginFeedInlineTailText(c, p, prefix+":desc-preview", prefix+":desc-more", desc, "显示全部 ∨", max(float32(240), mainW-tlPx(48, s)), tlFont(14.8, s), 1.68, func() {
						fq.descExpanded = true
					})
				} else {
					rawText(c, desc).FontSize(tlFont(14.8, s)).LineHeight(1.68).TextColor(pal.strong).Selectable()
					if longDesc {
						ui.Row(c).AlignItems(ui.Center).Children(func() {
							colBtn := ui.ButtonBase(c.Key(prefix + ":desc-less")).FocusRing(false).Label(tl("收起 ∧"))
							colBtn.Children(func() {
								ui.Text(c, tl("收起 ∧")).FontSize(tlFont(13.6, s)).FontWeight(500).
									TextColor(onOff(colBtn.Hovered(), pal.accent, feedMutedColor())).SingleLine()
							})
							if colBtn.Clicked() {
								fq.descExpanded = false
							}
						})
					}
				}
			}

			// Action bar: 全屏阅读模式, 查看评论, 返回列表
			ui.Row(c).Gap(tlPx(9.6, s)).AlignItems(ui.Center).Wrap().Children(func() {
				if pluginReaderOf(p) != nil {
					rdBtn := ui.ButtonBase(c.Key(prefix + ":reader")).Height(tlPx(33.6, s)).PaddingX(tlPx(16, s)).Radius(tlPx(4, s)).Gap(tlPx(5.6, s)).
						AlignItems(ui.Center).FocusRing(false).Label(tl("全屏阅读模式"))
					rdBtn.Background(onOff(rdBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
					rdBtn.Children(func() {
						ui.Icon(c, iconBookOpen).Size(tlPx(14, s), tlPx(14, s)).TextColor(white)
						ui.Text(c, tl("全屏阅读模式")).FontSize(tlFont(12.8, s)).FontWeight(600).TextColor(white).SingleLine()
					})
					if rdBtn.Clicked() {
						a.pluginOpenReaderWork(p, fq.card)
					}
				}

				if p.hasCap(plugin.CapComments) {
					qcb := p.feed.comments[fq.qid]
					qOpen := qcb != nil && qcb.open
					cmLbl := onOff(qOpen, "收起评论", "查看评论")
					cmBtn := ui.ButtonBase(c.Key(prefix+":q-cm")).Height(tlPx(33.6, s)).PaddingX(tlPx(12, s)).Radius(tlPx(4, s)).Gap(tlPx(4.8, s)).
						AlignItems(ui.Center).FocusRing(false).Label(tl(cmLbl)).Border(1, pal.cardBorder)
					if cmBtn.Hovered() {
						cmBtn.Background(pal.hover)
					}
					cmFg := onOff(qOpen, pal.accent, feedMutedColor())
					cmBtn.Children(func() {
						ui.Icon(c, iconComment).Size(tlPx(14, s), tlPx(14, s)).TextColor(cmFg)
						ui.Text(c, tl(cmLbl)).FontSize(tlFont(12.8, s)).TextColor(cmFg).SingleLine()
					})
					if cmBtn.Clicked() {
						box := p.feedCommentBox(fq.qid)
						box.open = !box.open
						if box.open && !box.cm.loaded && !box.cm.loading {
							a.pluginLoadComments(p, box.cm, true)
						}
					}
				}

				ui.Box(c).Grow(1)
				backBtn := ui.ButtonBase(c.Key(prefix+":back")).Height(tlPx(33.6, s)).PaddingX(tlPx(14.4, s)).Radius(tlPx(4, s)).Center().
					FocusRing(false).Label(tl("返回列表")).Border(1, pal.cardBorder)
				if backBtn.Hovered() {
					backBtn.Background(pal.hover)
				}
				backBtn.Children(func() {
					ui.Text(c, tl("返回列表")).FontSize(tlFont(12.8, s)).TextColor(pal.text).SingleLine()
				})
				if backBtn.Clicked() {
					a.pluginPopFor(p)
				}
			})

			if qcb := p.feed.comments[fq.qid]; qcb != nil && qcb.open {
				qCommentN, _ := strconv.Atoi(strings.TrimSpace(fq.card.Score))
				a.pluginFeedInlineComments(c, p, prefix+":q-cm-box", qcb, qCommentN)
			}
		})

		if fq.err != "" && fq.detail == nil {
			a.pluginErrorBanner(c, prefix+":err", fq.err, func() { a.pluginFeedLoadQuestion(p, fq) })
		}

		l := fq.answers
		if len(l.items) == 0 {
			if pluginFeedNeedsAuth(p, l) {
				// A guest sees the question, and signs in for its answers.
				ui.Column(c.Key(prefix+"-guest")).FillWidth().Padding(tlPx(24, s), tlPx(24, s)).Gap(tlPx(14.4, s)).Radius(tlPx(4, s)).
					Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
					loginBtn := ui.ButtonBase(c.Key(prefix + ":guest-login")).Height(tlPx(35.2, s)).PaddingX(tlPx(17.6, s)).Radius(tlPx(4, s)).
						Center().FocusRing(false).Label(tl("登录知乎查看全部回答"))
					loginBtn.Background(onOff(loginBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
					loginBtn.Children(func() {
						ui.Text(c, tl("登录知乎查看全部回答")).FontSize(tlFont(13.6, s)).FontWeight(600).TextColor(white).SingleLine()
					})
					if loginBtn.Clicked() {
						a.pluginOpenAuth(p)
					}
				})
				return
			}
			a.pluginErrorBanner(c, prefix+":ans-err", l.err, func() { a.pluginFeedLoadAnswers(p, fq, false) })
			switch {
			case l.loading || (!l.loaded && l.err == ""):
				a.pluginFeedEmptySheet(c, p, prefix+":loading", "正在加载回答…")
			case l.loaded:
				a.pluginFeedEmptySheet(c, p, prefix+":empty", "还没有回答")
			}
			return
		}

		// "N 个回答" / "默认排序" header over the answers, drawn as the feed's cards.
		ui.Column(c.Key(prefix+"-answers")).FillWidth().Radius(tlPx(4, s)).Background(pal.raised).
			Border(1, pal.cardBorder).Children(func() {
			if totalAns > 0 {
				ui.Row(c.Key(prefix+":ans-head")).FillWidth().Padding(tlPx(14.4, s), tlPx(20, s)).AlignItems(ui.Center).Children(func() {
					rawText(c, fmt.Sprintf(tl("%d 个回答"), totalAns)).FontSize(tlFont(15.2, s)).FontWeight(700).TextColor(pal.strong).Grow(1)
					ui.Text(c, tl("默认排序")).FontSize(tlFont(13.2, s)).TextColor(feedMutedColor()).SingleLine()
				})
				ui.Box(c).Height(1).FillWidth().Background(pal.hairline)
			}
			for i, card := range l.items {
				if i > 0 {
					ui.Box(c).Height(1).FillWidth().Background(pal.hairline)
				}
				a.pluginFeedCard(c, p, fmt.Sprintf("%s-ans:%d:%s", prefix, i, card.ID), card, mainW, true)
			}
		})

		a.pluginErrorBanner(c, prefix+":more", l.err, func() { a.pluginFeedLoadAnswers(p, fq, true) })
		a.pluginLoadMoreBtn(c, prefix+":more", &l.auto, len(l.items), l.loading, l.hasMore, l.err, func() {
			a.pluginFeedLoadAnswers(p, fq, true)
		})
	})
}

// ---------- Search / List / User Views for LayoutFeed ----------

func (a *app) pluginFeedSearchView(c *ui.Context, p *pluginApp, pg *pluginPage) {
	s := p.uiScale()
	if pg == nil || pg.search == nil {
		return
	}
	l := pg.search
	prefix := "pl-" + p.id + "-feed-search"
	a.pluginFeedCanvas(c, p, prefix+"-scroll:"+pg.query+pg.list, &l.scroll, func(mainW float32) {
		if pg.user != nil {
			a.pluginFeedUserHeadCard(c, p, prefix+":u:"+pg.user.who.ID, pg.user)
		} else {
			ui.Row(c.Key(prefix+"-head")).FillWidth().Padding(tlPx(14.4, s), tlPx(20, s)).Gap(tlPx(9.6, s)).Radius(tlPx(4, s)).AlignItems(ui.Center).
				Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
				rawText(c, onOff(pg.list != "", pg.title, pg.query)).FontSize(tlFont(16.8, s)).FontWeight(700).TextColor(pal.strong).SingleLine().Shrink(1).MinWidth(0)
				if l.loaded && pg.list == "" {
					ui.Text(c, tl(fmt.Sprintf("共找到 %d 条相关内容", len(l.items)))).FontSize(tlFont(12.4, s)).TextColor(pal.muted)
				}
			})
		}

		if len(l.items) == 0 {
			if pluginFeedNeedsAuth(p, l) {
				a.pluginFeedAuthPromptCard(c, p, prefix+":auth")
				return
			}
			a.pluginErrorBanner(c, prefix+":err", l.err, func() { a.pluginLoadSearchPage(p, pg, false) })
			switch {
			case l.loading || (!l.loaded && l.err == ""):
				a.pluginFeedEmptySheet(c, p, prefix+":loading", "正在搜索内容…")
			case l.loaded:
				a.pluginFeedEmptySheet(c, p, prefix+":empty", "没有找到相关内容")
			}
			return
		}

		ui.Column(c.Key(prefix+"-sheet")).FillWidth().Radius(tlPx(4, s)).Background(pal.raised).
			Border(1, pal.cardBorder).Children(func() {
			for i, card := range l.items {
				if i > 0 {
					ui.Box(c).Height(1).FillWidth().Background(pal.hairline)
				}
				a.pluginFeedCard(c, p, fmt.Sprintf("%s-card:%d:%s", prefix, i, card.ID), card, mainW, false)
			}
		})

		a.pluginErrorBanner(c, prefix+":more", l.err, func() { a.pluginLoadSearchPage(p, pg, true) })
		a.pluginLoadMoreBtn(c, prefix+":more", &l.auto, len(l.items), l.loading, l.hasMore, l.err, func() {
			a.pluginLoadSearchPage(p, pg, true)
		})
	})
}

func (a *app) pluginFeedUserHeadCard(c *ui.Context, p *pluginApp, key string, up *pluginUserPage) {
	s := p.uiScale()
	prof := up.prof
	name, avatar := up.who.Name, ""
	if prof != nil {
		name, avatar = pluginFirstNonEmpty(prof.Name, name), prof.Avatar
	}
	ui.Row(c.Key(key)).FillWidth().Padding(tlPx(17.6, s), tlPx(20, s)).Gap(tlPx(16, s)).Radius(tlPx(4, s)).AlignItems(ui.Center).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		a.pluginAvatar(c, p, avatar, name, tlPx(64, s))
		ui.Column(c).Gap(tlPx(6.4, s)).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			ui.Row(c).Gap(tlPx(12, s)).AlignItems(ui.Center).Children(func() {
				rawText(c, name).FontSize(tlFont(18.8, s)).FontWeight(700).TextColor(pal.strong).SingleLine().Shrink(1).MinWidth(0)
				if prof != nil && p.hasCap(plugin.CapInteract) && prof.ID != p.authInfo.UserID {
					target := plugin.UserList(up.who)
					st := p.noteState(target, &plugin.NoteSocial{Following: prof.Following})
					following := st.social.Following
					lbl := onOff(following, "已关注", "关注")
					b := ui.ButtonBase(c.Key(key + ":follow")).Height(tlPx(30.4, s)).PaddingX(tlPx(16, s)).Radius(tlPx(4, s)).Center().
						FocusRing(false).Label(tl(lbl))
					b.Background(onOff(following, pal.well, onOff(b.Hovered(), pal.accent.Alpha(0.88), pal.accent)))
					b.Children(func() {
						ui.Text(c, tl(lbl)).FontSize(tlFont(12.8, s)).FontWeight(600).TextColor(onOff(following, pal.muted, white))
					})
					if b.Clicked() {
						a.pluginInteract(p, st, target, plugin.InteractFollow)
					}
				}
			})
			if prof != nil {
				if prof.Desc != "" {
					rawText(c, prof.Desc).FontSize(tlFont(13.6, s)).LineHeight(1.45).TextColor(pal.text).MaxLines(2)
				}
				ui.Row(c).Gap(tlPx(16, s)).AlignItems(ui.Center).Children(func() {
					for _, stat := range []struct {
						n     int64
						label string
					}{{prof.Follows, "关注"}, {prof.Fans, "粉丝"}, {prof.Liked, "赞同"}} {
						ui.Row(c).Gap(tlPx(4, s)).AlignItems(ui.Center).Children(func() {
							rawText(c, fqFormatCompactCount(stat.n)).FontSize(tlFont(13.6, s)).FontWeight(600).TextColor(pal.strong)
							ui.Text(c, tl(stat.label)).FontSize(tlFont(12.4, s)).TextColor(pal.muted)
						})
					}
				})
			}
		})
	})
}

// ---------- Right Sidebar Rail (296px at 100%) ----------

func (a *app) pluginFeedRightRail(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	ui.Column(c.Key(key)).Width(tlPx(pluginFeedSideW, s)).Shrink(0).Gap(tlPx(10, s)).Children(func() {
		a.pluginFeedAccountCard(c, p, key+":acct")
		a.pluginFeedScaleCard(c, p, key+":scale")
		a.pluginFeedHotSearchCard(c, p, key+":hot")
	})
}

func (a *app) pluginFeedScaleCard(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(12.8, s), tlPx(16, s)).Gap(tlPx(8, s)).Radius(tlPx(4, s)).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		ui.Text(c, tl("显示大小")).FontSize(tlFont(12.4, s)).FontWeight(600).TextColor(pal.strong).SingleLine()
		a.pluginScalePills(c, p, key+"-sc", pal.accent)
	})
}

func (a *app) pluginFeedAccountCard(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	signedIn := p.authInfo.SignedIn
	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(16, s)).Gap(tlPx(14.4, s)).Radius(tlPx(4, s)).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		// Header row: icon + account name + Login/Account button
		ui.Row(c).AlignItems(ui.Center).Gap(tlPx(8, s)).Children(func() {
			ui.Box(c).Size(tlPx(28, s), tlPx(28, s)).Radius(tlPx(14, s)).Center().Background(pal.accent.Alpha(0.12)).Children(func() {
				ui.Icon(c, iconUser).Size(tlPx(15.2, s), tlPx(15.2, s)).TextColor(pal.accent)
			})
			if signedIn && strings.TrimSpace(p.authInfo.Nickname) != "" {
				rawText(c, p.authInfo.Nickname).FontSize(tlFont(14.8, s)).FontWeight(600).TextColor(pal.strong).
					SingleLine().Grow(1).Shrink(1).MinWidth(0)
			} else {
				ui.Text(c, tl(onOff(signedIn, "已登录", "未登录知乎"))).FontSize(tlFont(14.8, s)).FontWeight(600).
					TextColor(pal.strong).SingleLine().Grow(1).Shrink(1).MinWidth(0)
			}
			authLbl := onOff(signedIn, "账号", "登录")
			authBtn := ui.ButtonBase(c.Key(key + ":auth")).Height(tlPx(26.4, s)).PaddingX(tlPx(12, s)).Radius(tlPx(4, s)).Center().
				FocusRing(false).Label(tl(authLbl))
			authBtn.Background(onOff(authBtn.Hovered(), pal.accent.Alpha(0.88), pal.accent))
			authBtn.Children(func() {
				ui.Text(c, tl(authLbl)).FontSize(tlFont(12, s)).FontWeight(600).TextColor(white).SingleLine()
			})
			if authBtn.Clicked() {
				a.pluginOpenAuth(p)
			}
		})

		// 4 quick actions in a clean 4-column icon+label grid
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
			quickItem := func(id, label string, icon *ui.SVG, tint ui.Color, onClick func()) {
				b := ui.ButtonBase(c.Key(key+":q:"+id)).Column().Width(tlPx(57.6, s)).Padding(tlPx(6.4, s), 0).Gap(tlPx(6.4, s)).
					AlignItems(ui.Center).Radius(tlPx(5.6, s)).FocusRing(false).Label(tl(label))
				if b.Hovered() {
					b.Background(pal.hover)
				}
				b.Children(func() {
					ui.Box(c).Size(tlPx(33.6, s), tlPx(33.6, s)).Radius(tlPx(16.8, s)).Center().Background(tint.Alpha(0.12)).Children(func() {
						ui.Icon(c, icon).Size(tlPx(16, s), tlPx(16, s)).TextColor(tint)
					})
					ui.Text(c, tl(label)).FontSize(tlFont(11.6, s)).TextColor(onOff(b.Hovered(), pal.strong, pal.muted)).SingleLine()
				})
				if b.Clicked() && onClick != nil {
					onClick()
				}
			}
			quickItem("hot", "热榜", iconFlame, feedRankTopColor(), func() { a.pluginFeedSelect(p, "hot") })
			quickItem("column", "专栏", iconBookOpen, pal.accent, func() { a.pluginFeedSelect(p, "column") })
			quickItem("fav", "收藏", iconStar, ui.Hex("#F59E0B"), func() {
				if !p.authInfo.SignedIn {
					a.pluginOpenAuth(p)
					return
				}
				a.pluginOpenListFor(p, tl("收藏"), "favlist")
			})
			quickItem("hist", "历史", iconHistory, ui.Hex("#10B981"), func() { a.openHubHistory() })
		})

		// Two side-by-side outlined Zhihu-blue buttons
		ui.Row(c).FillWidth().Gap(tlPx(8, s)).Children(func() {
			outlineBtn := func(id, label string, onClick func()) {
				b := ui.ButtonBase(c.Key(key+":"+id)).Grow(1).Height(tlPx(35.2, s)).Radius(tlPx(4, s)).Center().
					FocusRing(false).Label(tl(label)).Border(1, feedBlueTextColor().Alpha(0.55))
				if b.Hovered() {
					b.Background(pal.accent.Alpha(0.10))
				}
				b.Children(func() {
					ui.Text(c, tl(label)).FontSize(tlFont(12.8, s)).FontWeight(500).TextColor(feedBlueTextColor()).SingleLine()
				})
				if b.Clicked() && onClick != nil {
					onClick()
				}
			}
			outlineBtn("refresh-rec", "刷新推荐 ›", func() {
				for len(p.stack) > 0 {
					a.pluginPopFor(p)
				}
				p.root = pluginRootFeed
				p.feed.chanID = "recommend"
				p.feed.scrollOwner = ""
				a.pluginFeedLoad(p, "recommend", false)
			})
			outlineBtn("go-hot", "切换热榜 ›", func() {
				a.pluginFeedSelect(p, "hot")
			})
		})
	})
}

func (a *app) pluginFeedHotSearchCard(c *ui.Context, p *pluginApp, key string) {
	s := p.uiScale()
	items := p.feed.hotSearch
	maxPages := max(1, (len(items)+pluginFeedHotPerPage-1)/pluginFeedHotPerPage)
	page := p.feed.hotSearchPage % maxPages
	start := page * pluginFeedHotPerPage
	end := min(len(items), start+pluginFeedHotPerPage)
	var slice []plugin.CatalogCard
	if start < len(items) {
		slice = items[start:end]
	}

	ui.Column(c.Key(key)).FillWidth().Padding(tlPx(16, s)).Gap(tlPx(10, s)).Radius(tlPx(4, s)).
		Background(pal.raised).Border(1, pal.cardBorder).Children(func() {
		// Header: flame + 大家都在搜 + ↻ 换一换
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(tlPx(6.4, s)).Children(func() {
			ui.Icon(c, iconFlame).Size(tlPx(16, s), tlPx(16, s)).TextColor(feedHotColor())
			ui.Text(c, tl("大家都在搜")).FontSize(tlFont(14.8, s)).FontWeight(700).TextColor(pal.strong).Grow(1).SingleLine()
			rotBtn := ui.ButtonBase(c.Key(key + ":rotate")).Height(tlPx(24, s)).PaddingX(tlPx(4, s)).Gap(tlPx(4, s)).Radius(tlPx(4, s)).
				AlignItems(ui.Center).FocusRing(false).Label(tl("换一换"))
			rotFg := onOff(rotBtn.Hovered(), pal.accent, pal.muted)
			rotBtn.Children(func() {
				ui.Icon(c, iconRefresh).Size(tlPx(12.4, s), tlPx(12.4, s)).TextColor(rotFg)
				ui.Text(c, tl("换一换")).FontSize(tlFont(12, s)).TextColor(rotFg).SingleLine()
			})
			if rotBtn.Clicked() {
				if len(items) > pluginFeedHotPerPage {
					p.feed.hotSearchPage = (page + 1) % maxPages
				} else {
					a.pluginFeedLoadHotSearch(p)
				}
			}
		})

		if len(slice) == 0 {
			if p.feed.hotSearchLoading {
				ui.Text(c, tl("载入中…")).FontSize(tlFont(12.4, s)).TextColor(pal.muted)
			} else {
				ui.Text(c, tl("这里暂时没有内容")).FontSize(tlFont(12.4, s)).TextColor(pal.muted)
			}
			return
		}

		ui.Column(c.Key(key + ":rows")).FillWidth().Gap(tlPx(2.4, s)).Children(func() {
			for i, item := range slice {
				it := item
				row := ui.ButtonBase(c.Key(fmt.Sprintf("%s:r:%d:%d", key, page, i))).FillWidth().Height(tlPx(28, s)).
					Gap(tlPx(6.4, s)).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(rawStr(it.Title))
				hovered := row.Hovered()
				row.Children(func() {
					ui.Box(c).Size(tlPx(4, s), tlPx(4, s)).Radius(tlPx(2, s)).Background(pal.faint).Shrink(0)
					rawText(c, it.Title).FontSize(tlFont(13.2, s)).TextColor(onOff(hovered, pal.accent, pal.text)).
						SingleLine().Grow(1).Shrink(1).MinWidth(0)
					if heat := strings.TrimSpace(it.Remarks); heat != "" {
						rawText(c, heat).FontSize(tlFont(11.6, s)).TextColor(pal.faint).SingleLine().Shrink(0)
					}
					if badge := strings.TrimSpace(it.Score); badge != "" {
						isNew := badge == "新"
						bBg := onOff(isNew, pal.accent.Alpha(onOff(pal.dark, float32(0.22), 0.14)), feedHotColor().Alpha(onOff(pal.dark, float32(0.22), 0.14)))
						bFg := onOff(isNew, feedBlueTextColor(), onOff(pal.dark, ui.Hex("#FF7A45"), feedHotColor()))
						ui.Box(c).Size(tlPx(17.6, s), tlPx(17.6, s)).Radius(tlPx(3.2, s)).Center().Shrink(0).Background(bBg).Children(func() {
							rawText(c, badge).FontSize(tlFont(10.8, s)).FontWeight(600).TextColor(bFg).SingleLine()
						})
					}
				})
				if row.Clicked() {
					if strings.HasPrefix(it.ID, "question:") {
						a.pluginFeedOpenQuestion(p, pluginFirstNonEmpty(it.WorkID, it.ID), it)
					} else {
						a.pluginSearchFor(p, it.Title)
					}
				}
			}
		})
	})
}
