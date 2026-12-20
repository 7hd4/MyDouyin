package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"douyin/internal/media"
	"douyin/internal/plugin"
)

func installInsAppPlugin(t *testing.T, a *app, baseURL string) *pluginApp {
	t.Helper()
	reg := a.ensurePluginRegistry()
	bundle, ok := plugin.BuiltinBundle("ins")
	if !ok {
		t.Fatal("missing builtin ins bundle")
	}
	if _, err := reg.Install(bundle); err != nil {
		t.Fatalf("Install(ins): %v", err)
	}
	inst, err := reg.Open("ins")
	if err != nil {
		t.Fatalf("Open(ins): %v", err)
	}
	if err := inst.Reconfigure(plugin.RuntimeConfig{
		BaseURL:    baseURL,
		ProfileDir: t.TempDir(),
		Direct:     true,
	}); err != nil {
		t.Fatalf("Reconfigure(ins): %v", err)
	}
	m := inst.Manifest()
	internPluginManifest(m)
	p := a.ensurePlugin("ins")
	if p == nil {
		t.Fatal("ensurePlugin(ins) returned nil")
	}
	return p
}

func TestPluginInsPastedPhotoURLTransitionsToGallery(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	const shortcode = "DC1a2b3c4d5"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql/query" {
			http.NotFound(w, r)
			return
		}
		var vars struct {
			Shortcode string `json:"shortcode"`
		}
		_ = json.Unmarshal([]byte(r.URL.Query().Get("variables")), &vars)
		if vars.Shortcode != shortcode {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"xdt_shortcode_media": map[string]any{
					"__typename":  "GraphSidecar",
					"shortcode":   shortcode,
					"dimensions":  map[string]any{"width": 1080, "height": 1350},
					"display_url": "https://scontent.cdninstagram.com/p/cover.jpg",
					"edge_media_to_caption": map[string]any{
						"edges": []map[string]any{
							{"node": map[string]any{"text": "Alpine sunrise carousel #photography"}},
						},
					},
					"edge_media_preview_like": map[string]any{"count": 1280},
					"owner": map[string]any{
						"id":              "1001",
						"username":        "natgeo",
						"full_name":       "National Geographic",
						"profile_pic_url": "https://scontent.cdninstagram.com/avatar/natgeo.jpg",
					},
					"edge_sidecar_to_children": map[string]any{
						"edges": []map[string]any{
							{
								"node": map[string]any{
									"__typename":  "GraphImage",
									"display_url": "https://scontent.cdninstagram.com/p/slide-1.jpg",
									"dimensions":  map[string]any{"width": 1080, "height": 1350},
								},
							},
							{
								"node": map[string]any{
									"__typename":  "GraphImage",
									"display_url": "https://scontent.cdninstagram.com/p/slide-2.jpg",
									"dimensions":  map[string]any{"width": 1080, "height": 1350},
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	env := newPluginTestEnv(t)
	a := env.a
	p := installInsAppPlugin(t, a, srv.URL)
	a.mode = p.mode()

	a.pluginSearchFor(p, "https://www.instagram.com/p/"+shortcode+"/?igsh=xyz")

	drainPostedUntil(t, a, 5*time.Second, func() bool {
		top := p.top()
		return top != nil && (top.kind == pluginPageGallery || (top.kind == pluginPagePlayer && top.player != nil && top.player.errMsg != ""))
	})

	top := p.top()
	if top == nil || top.kind != pluginPageGallery {
		errMsg := ""
		if top != nil && top.player != nil {
			errMsg = top.player.errMsg
		}
		t.Fatalf("expected transition to pluginPageGallery, got page=%+v playerErr=%q", top, errMsg)
	}
	if p.player != nil {
		t.Fatal("expected p.player to be cleared after transitioning to gallery")
	}
	if top.gallery == nil || top.gallery.err != "" {
		t.Fatalf("unexpected gallery state: %+v", top.gallery)
	}
	if len(top.gallery.images) != 2 {
		t.Fatalf("gallery images = %d, want 2: %+v", len(top.gallery.images), top.gallery.images)
	}
	if top.gallery.images[0].URL != "https://scontent.cdninstagram.com/p/slide-1.jpg" ||
		top.gallery.images[1].URL != "https://scontent.cdninstagram.com/p/slide-2.jpg" {
		t.Fatalf("unexpected gallery image URLs: %+v", top.gallery.images)
	}
	if top.gallery.detail == nil || top.gallery.detail.Card.ContentKind != plugin.ContentKindGallery {
		t.Fatalf("unexpected gallery detail: %+v", top.gallery.detail)
	}
	if top.gallery.detail.Social == nil || top.gallery.detail.Social.AuthorName != "National Geographic" {
		t.Fatalf("unexpected gallery detail social: %+v", top.gallery.detail.Social)
	}
}

func TestPluginInsReelPlaybackFailoverAndPreload(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	const (
		reelA = "DC2reelVidA"
		reelB = "DC2reelVidB"
		galC  = "DC2galleryC"
	)

	var mu sync.Mutex
	var fetchedCodes, opened []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql/query" {
			http.NotFound(w, r)
			return
		}
		var vars struct {
			Shortcode string `json:"shortcode"`
		}
		_ = json.Unmarshal([]byte(r.URL.Query().Get("variables")), &vars)
		mu.Lock()
		fetchedCodes = append(fetchedCodes, vars.Shortcode)
		mu.Unlock()

		tag := "a"
		if vars.Shortcode == reelB {
			tag = "b"
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":{"xdt_shortcode_media":{
			"__typename":"GraphVideo",
			"shortcode":%[1]q,
			"is_video":true,
			"video_duration":30,
			"dimensions":{"width":1080,"height":1920},
			"display_url":"https://scontent.cdninstagram.com/p/%[2]s.jpg",
			"edge_media_to_caption":{"edges":[{"node":{"text":"Reel %[2]s"}}]},
			"owner":{"id":"1001","username":"natgeo","full_name":"National Geographic"},
			"video_versions":[
				{"width":720,"height":1280,"url":"https://ok/%[2]s/720.mp4"},
				{"width":1080,"height":1920,"url":"https://bad/%[2]s/1080-main.mp4"},
				{"width":1080,"height":1920,"url":"https://ok/%[2]s/1080-backup.mp4"}
			]
		}}}`, vars.Shortcode, tag)
	}))
	defer srv.Close()

	env := newPluginTestEnv(t)
	a := env.a
	p := installInsAppPlugin(t, a, srv.URL)
	if !pluginIsWaterfall(p) {
		t.Fatal("expected ins plugin to be recognized as waterfall")
	}
	a.mode = p.mode()
	a.volume, a.muted = 0.7, false
	a.openPluginStream = func(_ context.Context, url string, opts media.StreamOptions, _ bool) (players, error) {
		mu.Lock()
		opened = append(opened, url)
		mu.Unlock()
		if opts.Headers["Referer"] != "https://www.instagram.com/" {
			t.Errorf("missing Instagram playback Referer header for %s: %+v", url, opts.Headers)
		}
		if strings.HasPrefix(url, "https://bad/") || url == "https://ok/b/1080-backup.mp4" {
			return players{}, errors.New("stream unavailable")
		}
		vp := newFakePluginClockVideo(time.Minute)
		vp.SetMuted(true)
		return players{vp: vp}, nil
	}

	p.wf.seq = &pluginCardList{
		items: []plugin.CatalogCard{
			{ID: "ins:" + reelA, Title: "Reel A", Playable: true},
			{ID: "ins:" + reelB, Title: "Reel B", Playable: true},
			{ID: "ins:" + galC, Title: "Gallery C", ContentKind: plugin.ContentKindGallery},
		},
	}

	waitVideo := func(wantURL string) {
		t.Helper()
		drainPostedUntil(t, a, 5*time.Second, func() bool {
			return p.player != nil && p.player.detailLoaded && !p.player.loading && (p.player.pl.vp != nil || p.player.errMsg != "")
		})
		pl := p.player
		if pl.stream.StreamURL != wantURL || len(pl.lines) != 2 {
			t.Fatalf("stream = %q, lines=%d err=%q, want %q", pl.stream.StreamURL, len(pl.lines), pl.errMsg, wantURL)
		}
		v := pl.pl.vp.(*fakePluginClockVideo)
		if !v.Playing() || v.muted || v.vol != a.volume {
			t.Fatalf("playing=%v muted=%v vol=%v", v.Playing(), v.muted, v.vol)
		}
	}

	a.pluginOpenCardFor(p, p.wf.seq.items[0])
	waitVideo("https://ok/a/1080-backup.mp4")

	for range 3 {
		a.pluginTick(p, p.player, 2*time.Second, time.Minute)
	}
	drainPostedUntil(t, a, 5*time.Second, func() bool { return !p.preloadingNote })

	mu.Lock()
	afterPreload := slices.Clone(fetchedCodes)
	mu.Unlock()
	if !slices.Contains(afterPreload, reelA) || !slices.Contains(afterPreload, reelB) {
		t.Fatalf("expected reelA and preloaded reelB to be fetched, got %v", afterPreload)
	}

	a.pluginNoteStep(p, "ins:"+reelA, 1)
	waitVideo("https://ok/b/720.mp4")

	a.pluginTick(p, p.player, 2*time.Second, time.Minute)
	if p.preloadingNote {
		t.Fatal("must not preload a gallery card")
	}

	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(opened, []string{
		"https://bad/a/1080-main.mp4",
		"https://ok/a/1080-backup.mp4",
		"https://bad/b/1080-main.mp4",
		"https://ok/b/1080-backup.mp4",
		"https://ok/b/720.mp4",
	}) {
		t.Fatalf("unexpected opened stream sequence: %v", opened)
	}
}

func TestPluginInsClipboardAndOmniboxRouting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	clipCases := []struct {
		raw      string
		wantCand string
		wantPlat string
		wantOK   bool
	}{
		{
			raw:      "https://www.instagram.com/reel/DC1a2b3c4d5/",
			wantCand: "https://www.instagram.com/reel/DC1a2b3c4d5/",
			wantPlat: "Instagram",
			wantOK:   true,
		},
		{
			raw:      "Check this post https://instagr.am/p/DC1a2b3c4d5/",
			wantCand: "https://instagr.am/p/DC1a2b3c4d5/",
			wantPlat: "Instagram",
			wantOK:   true,
		},
		{
			raw:      "www.instagram.com/p/DC1a2b3c4d5/",
			wantCand: "https://www.instagram.com/p/DC1a2b3c4d5/",
			wantPlat: "Instagram",
			wantOK:   true,
		},
	}
	for _, tc := range clipCases {
		cand, plat, ok := browserMatchClipboardURL(tc.raw)
		if ok != tc.wantOK || cand != tc.wantCand || plat != tc.wantPlat {
			t.Errorf("browserMatchClipboardURL(%q) = (%q, %q, %v), want (%q, %q, %v)",
				tc.raw, cand, plat, ok, tc.wantCand, tc.wantPlat, tc.wantOK)
		}
	}

	const shortcode = "DC1a2b3c4d5"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql/query" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"xdt_shortcode_media": map[string]any{
					"__typename":  "GraphImage",
					"shortcode":   shortcode,
					"display_url": "https://scontent.cdninstagram.com/p/omnibox.jpg",
					"dimensions":  map[string]any{"width": 1080, "height": 1080},
					"owner":       map[string]any{"id": "1001", "username": "natgeo", "full_name": "National Geographic"},
				},
			},
		})
	}))
	defer srv.Close()

	env := newPluginTestEnv(t)
	a := env.a
	a.setBrowserMode(true)
	_ = installInsAppPlugin(t, a, srv.URL)

	nt := a.openNewBrowserTab()
	if !a.browserOpenOmnibox("https://www.instagram.com/p/"+shortcode+"/", false) {
		t.Fatal("browserOpenOmnibox returned false for Instagram URL")
	}

	if nt.kind != browserTabMode || nt.mode != pluginMode("ins") {
		t.Fatalf("expected tab routed to ins plugin mode, got kind=%v mode=%v", nt.kind, nt.mode)
	}
	if nt.customTitle != "Instagram" {
		t.Fatalf("tab customTitle = %q, want Instagram", nt.customTitle)
	}

	drainPostedUntil(t, a, 5*time.Second, func() bool {
		ap := a.plugins["ins"]
		if ap == nil {
			return false
		}
		top := ap.top()
		return top != nil && top.kind == pluginPageGallery && top.gallery != nil && len(top.gallery.images) == 1
	})
}
