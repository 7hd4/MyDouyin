package core

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"douyin/internal/dy"
)

// 抖音私信 for the phone, read only (#703): the conversations and the
// messages the inbox holds of each, as desktop's 私信 panel reads them.

// DMConversation is a conversation as the list shows it. Unread counts the
// others' messages since the conversation was last opened here, or since
// the inbox was first read, as desktop counts them.
type DMConversation struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar"`
	Group    bool   `json:"group,omitempty"`
	LastText string `json:"lastText"`
	LastAt   int64  `json:"lastAt"` // Unix ms, 0 with no message
	Unread   int    `json:"unread"`
}

// DMMessage is one message. Kind is text, tip (Douyin's own note), sticker
// (Image), share (Share, the work it shares) or picture (Text only: the
// inbox holds pictures encrypted).
type DMMessage struct {
	Kind         string     `json:"kind"`
	Mine         bool       `json:"mine,omitempty"`
	Sender       string     `json:"sender,omitempty"` // in a group chat, who sent one not the user's
	SenderAvatar string     `json:"senderAvatar,omitempty"`
	Text         string     `json:"text"`
	Image        string     `json:"image,omitempty"`
	Share        *MediaCard `json:"share,omitempty"`
	At           int64      `json:"at"` // Unix ms
}

type DMInbox struct {
	Conversations []DMConversation `json:"conversations"`
}

// DMThread is a conversation's messages, oldest first.
type DMThread struct {
	Conversation DMConversation `json:"conversation"`
	Messages     []DMMessage    `json:"messages"`
}

// dmInboxTTL is how long a read of the inbox serves the next requests, so
// opening a conversation reuses the list it was picked from.
var dmInboxTTL = 30 * time.Second

type dyDMState struct {
	mu       sync.Mutex
	chats    []dy.Chat
	at       time.Time
	baseline time.Time            // messages before it count as read
	read     map[string]time.Time // when each conversation was last opened
	sharees  map[string]dy.Sharee // raw share targets from the last ShareFriends read
}

// DouyinShareFriend is a friend or group chat offered by Douyin's share panel.
type DouyinShareFriend struct {
	ID       string `json:"id"`
	UID      string `json:"uid,omitempty"`
	Name     string `json:"name"`
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar"`
	Group    bool   `json:"group,omitempty"`
}

// DouyinShareFriends is the list returned by GET /api/v1/douyin/share/friends.
type DouyinShareFriends struct {
	Friends []DouyinShareFriend `json:"friends"`
}

// DouyinShareRequest is the body of POST /api/v1/douyin/share.
type DouyinShareRequest struct {
	VideoID  string `json:"videoId"`
	TargetID string `json:"targetId"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar,omitempty"`
	Group    bool   `json:"group,omitempty"`
	Note     string `json:"note,omitempty"`
}

// DouyinShareResult is returned by POST /api/v1/douyin/share.
type DouyinShareResult struct {
	OK          bool   `json:"ok"`
	Unconfirmed bool   `json:"unconfirmed,omitempty"`
	NoteError   string `json:"noteError,omitempty"`
	Message     string `json:"message,omitempty"`
}

func (s *dyDMState) unread(ch dy.Chat) int {
	since := s.baseline
	if at := s.read[ch.ID]; at.After(since) {
		since = at
	}
	n := 0
	for _, msg := range ch.Msgs {
		if !msg.Mine && !msg.Tip && msg.Time.After(since) {
			n++
		}
	}
	return n
}

// dmChats reads the inbox, or reuses the last read within dmInboxTTL unless
// refresh. The caller holds m.dm.mu.
func (m *dyMode) dmChats(refresh bool) ([]dy.Chat, error) {
	if !m.signedIn() {
		return nil, ErrNeedLogin("登录抖音后才能查看私信")
	}
	now := m.now()
	if !refresh && m.dm.chats != nil && now.Sub(m.dm.at) < dmInboxTTL {
		return m.dm.chats, nil
	}
	chats, err := m.api().Chats()
	if err != nil {
		return nil, dyErr(err)
	}
	if m.dm.baseline.IsZero() {
		m.dm.baseline = now
	}
	if chats == nil {
		chats = []dy.Chat{}
	}
	m.dm.chats, m.dm.at = chats, now
	return chats, nil
}

func (m *dyMode) DMInbox(refresh bool) (DMInbox, error) {
	m.dm.mu.Lock()
	defer m.dm.mu.Unlock()
	chats, err := m.dmChats(refresh)
	if err != nil {
		return DMInbox{}, err
	}
	out := DMInbox{Conversations: make([]DMConversation, 0, len(chats))}
	for _, ch := range chats {
		if ch.ID != "" {
			out.Conversations = append(out.Conversations, m.dmConversation(ch))
		}
	}
	return out, nil
}

// DMThread is conversation id's messages; reading them marks it read.
func (m *dyMode) DMThread(id string, refresh bool) (DMThread, error) {
	m.dm.mu.Lock()
	defer m.dm.mu.Unlock()
	chats, err := m.dmChats(refresh)
	if err != nil {
		return DMThread{}, err
	}
	for _, ch := range chats {
		if ch.ID != id {
			continue
		}
		if m.dm.read == nil {
			m.dm.read = map[string]time.Time{}
		}
		m.dm.read[id] = m.now()
		out := DMThread{Conversation: m.dmConversation(ch), Messages: make([]DMMessage, 0, len(ch.Msgs))}
		for _, msg := range ch.Msgs {
			out.Messages = append(out.Messages, m.dmMessage(ch, msg))
		}
		return out, nil
	}
	return DMThread{}, &Error{Status: http.StatusNotFound, Code: "not_found", Message: "这个私信会话已不在收件箱里", Action: ActionRetry}
}

func (m *dyMode) dmConversation(ch dy.Chat) DMConversation {
	c := DMConversation{
		ID: ch.ID, Name: cmp.Or(ch.Peer.Name, "抖音用户"), Avatar: m.e.ImageURL(ModeDouyin, ch.Peer.Avatar),
		Group: ch.Group, Unread: m.dm.unread(ch),
	}
	if n := len(ch.Msgs); n > 0 {
		last := m.dmMessage(ch, ch.Msgs[n-1])
		c.LastText, c.LastAt = last.Text, last.At
		if ch.Group && last.Sender != "" {
			c.LastText = last.Sender + "：" + c.LastText
		}
	}
	return c
}

func (m *dyMode) dmMessage(ch dy.Chat, msg dy.Message) DMMessage {
	out := DMMessage{Kind: "text", Mine: msg.Mine, Text: msg.Text, At: msg.Time.UnixMilli()}
	if ch.Group && !msg.Mine {
		out.Sender, out.SenderAvatar = msg.Sender.Name, m.e.ImageURL(ModeDouyin, msg.Sender.Avatar)
	}
	switch {
	case msg.Tip:
		out.Kind = "tip"
	case msg.Sticker != nil && len(msg.Sticker.URLs) > 0:
		out.Kind, out.Image = "sticker", m.e.ImageURL(ModeDouyin, msg.Sticker.URLs[0])
		out.Text = cmp.Or(out.Text, "[表情]")
	case msg.Picture != nil:
		out.Kind = "picture"
		if msg.Picture.Video {
			out.Text = cmp.Or(out.Text, "[视频]")
		} else {
			out.Text = cmp.Or(out.Text, "[图片]")
		}
	case msg.Share.ID != "":
		sh := msg.Share
		out.Kind = "share"
		out.Share = &MediaCard{
			Source: ModeDouyin, ID: sh.ID, Title: cmp.Or(sh.Title, sh.Comment, msg.Text),
			Cover: m.e.ImageURL(ModeDouyin, sh.Cover), Aspect: Aspect9x16, IsVertical: true,
		}
		out.Text = cmp.Or(out.Text, "[分享] "+out.Share.Title)
	}
	return out
}

func (c *Core) douyin() (*dyMode, error) {
	a, err := c.modeLocked(ModeDouyin)
	if err != nil {
		return nil, err
	}
	m, ok := a.(*dyMode)
	if !ok {
		return nil, ErrUnsupported("抖音尚未接入")
	}
	return m, nil
}

func (c *Core) dyDMInbox(r *http.Request) (any, error) {
	m, err := c.douyin()
	if err != nil {
		return nil, err
	}
	return m.DMInbox(r.URL.Query().Get("refresh") == "1")
}

func (c *Core) dyDMThread(r *http.Request) (any, error) {
	m, err := c.douyin()
	if err != nil {
		return nil, err
	}
	return m.DMThread(r.PathValue("id"), r.URL.Query().Get("refresh") == "1")
}

func shareeCacheKey(id string, group bool) string {
	if group {
		return "g|" + id
	}
	return "u|" + id
}

func chatMatchesSharee(ch dy.Chat, u dy.Sharee) bool {
	if u.Group {
		return ch.Group && strconv.FormatUint(ch.ShortID, 10) == u.ID
	}
	return !ch.Group && ch.Peer.ID == u.ID
}

// DouyinShareFriends lists friends and group chats Douyin's share panel offers.
func (m *dyMode) DouyinShareFriends() (DouyinShareFriends, error) {
	if !m.signedIn() {
		return DouyinShareFriends{}, ErrNeedLogin("登录抖音后才能分享给好友")
	}
	list, err := m.api().ShareFriends()
	if err != nil {
		return DouyinShareFriends{}, dyErr(err)
	}
	friends := make([]DouyinShareFriend, 0, len(list))
	cached := make(map[string]dy.Sharee, len(list))
	for _, u := range list {
		if u.ID == "" {
			continue
		}
		cached[shareeCacheKey(u.ID, u.Group)] = u
		friends = append(friends, DouyinShareFriend{
			ID:       u.ID,
			UID:      u.UID,
			Name:     cmp.Or(u.Name, u.Nickname, "抖音用户"),
			Nickname: u.Nickname,
			Avatar:   m.e.ImageURL(ModeDouyin, u.Avatar),
			Group:    u.Group,
		})
	}
	m.dm.mu.Lock()
	m.dm.sharees = cached
	m.dm.mu.Unlock()
	return DouyinShareFriends{Friends: friends}, nil
}

// DouyinShareToFriend sends a Douyin video or live room share card to a friend or group chat,
// and optionally sends a follow-up short message in the same DM conversation.
func (m *dyMode) DouyinShareToFriend(ctx context.Context, req DouyinShareRequest) (DouyinShareResult, error) {
	if !m.signedIn() {
		return DouyinShareResult{}, ErrNeedLogin("登录抖音后才能分享给好友")
	}
	videoID := strings.TrimSpace(req.VideoID)
	targetID := strings.TrimSpace(req.TargetID)
	if videoID == "" {
		return DouyinShareResult{}, errBadRequest("缺少视频 ID")
	}
	if targetID == "" {
		return DouyinShareResult{}, errBadRequest("缺少分享好友 ID")
	}

	m.dm.mu.Lock()
	to := m.dm.sharees[shareeCacheKey(targetID, req.Group)]
	m.dm.mu.Unlock()
	to.ID = targetID
	to.Group = req.Group
	if name := strings.TrimSpace(req.Name); name != "" {
		to.Name = name
	}
	if avatar := strings.TrimSpace(rawCover(req.Avatar)); avatar != "" {
		to.Avatar = avatar
	}
	if to.Name == "" {
		return DouyinShareResult{}, errBadRequest("缺少分享好友名称")
	}

	v := m.resolveShareVideo(ctx, videoID)
	err := m.api().ShareTo(v, to, false)
	res := DouyinShareResult{OK: true}
	switch {
	case errors.Is(err, dy.ErrShareUnconfirmed):
		res.Unconfirmed = true
		res.Message = err.Error()
	case err != nil:
		return DouyinShareResult{}, dyErr(err)
	}

	if note := strings.TrimSpace(req.Note); note != "" {
		if noteErr := m.sendShareNote(to, note); noteErr != nil {
			res.NoteError = dyErr(noteErr).Error()
			if res.Message == "" {
				res.Message = "视频已分享给" + to.Name + "，附言发送失败：" + res.NoteError
			}
		}
	}
	return res, nil
}

func (m *dyMode) resolveShareVideo(ctx context.Context, videoID string) dy.Video {
	if v, ok := m.videos.get(videoID); ok {
		return v
	}
	if rid, ok := strings.CutPrefix(videoID, "live:"); ok {
		if v, _, _, err := m.lookupVideo(ctx, videoID); err == nil {
			return v
		}
		if rid != "" {
			return dy.Video{ID: videoID, Live: &dy.Live{WebRID: rid}}
		}
	}
	if m.fetchVideo != nil || m.c != nil {
		if v, err := m.fetchVideoByID(videoID); err == nil && v.ID != "" {
			m.videos.put(cardID(v), v)
			return v
		}
	}
	return dy.Video{ID: videoID}
}

func (m *dyMode) sendShareNote(to dy.Sharee, note string) error {
	chats, err := m.api().Chats()
	if err != nil {
		return err
	}
	for _, ch := range chats {
		if chatMatchesSharee(ch, to) {
			_, err := m.api().SendDirectMessage(ch, note)
			return err
		}
	}
	return errors.New("私信里没找到和 " + to.Name + " 的会话")
}

func (c *Core) dyShareFriends(r *http.Request) (any, error) {
	m, err := c.douyin()
	if err != nil {
		return nil, err
	}
	return m.DouyinShareFriends()
}

func (c *Core) dyShareToFriend(r *http.Request) (any, error) {
	m, err := c.douyin()
	if err != nil {
		return nil, err
	}
	var req DouyinShareRequest
	if err := decodeBody(r, &req); err != nil {
		return nil, err
	}
	return m.DouyinShareToFriend(r.Context(), req)
}
