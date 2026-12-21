package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #1206: standard tabs stop at 124 and scroll; compact ones narrow to an
// icon, the active one staying wide enough for its icon and close button,
// and scroll only once even icons no longer fit.
func TestBrowserTopTabWidths1206(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name            string
		availW          float32
		n               int
		compact, active bool
		wantTab, wantAc float32
	}{
		{"few tabs keep the widest", 900, 3, true, true, browserTabMaxW, browserTabMaxW},
		{"standard stops at 124", 900, 20, false, true, 124, 124},
		{"compact shares the room", 900, 20, true, true, (900 - browserTabActiveMinW) / 19, browserTabActiveMinW},
		{"compact without the active tab among them", 900, 20, true, false, 45, 56},
		{"compact past its least scrolls", 900, 40, true, true, browserTabCompactMinW, browserTabActiveMinW},
	} {
		tab, ac := browserTopTabWidths(tc.availW, tc.n, tc.compact, tc.active)
		if tab != tc.wantTab || ac != tc.wantAc {
			t.Errorf("%s: widths = %v, %v; want %v, %v", tc.name, tab, ac, tc.wantTab, tc.wantAc)
		}
	}
}

func TestBrowserTopTabShows1206(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		w                       float32
		active, hovered, audio  bool
		wantTitle, wantCloseBtn bool
	}{
		{124, false, false, true, true, true},
		{100, false, false, false, true, false},
		{100, false, true, false, true, true},
		{93, false, true, false, true, false},
		{93, false, false, true, false, false},
		{93, true, false, false, false, true},
		{44, false, true, false, false, false},
		{56, true, false, false, false, true},
	} {
		title, closeBtn := browserTopTabShows(tc.w, tc.active, tc.hovered, tc.audio)
		if title != tc.wantTitle || closeBtn != tc.wantCloseBtn {
			t.Errorf("w=%v active=%v hovered=%v audio=%v: title %v close %v; want %v %v",
				tc.w, tc.active, tc.hovered, tc.audio, title, closeBtn, tc.wantTitle, tc.wantCloseBtn)
		}
	}
}

// browserManyTabs is the window 1100 wide with n new tabs, the last active.
func browserManyTabs(t *testing.T, n int, standard bool) (*app, []*browserTab) {
	t.Helper()
	a := newBrowserChromeTestApp()
	a.browser.standardTabs = standard
	a.setBrowserMode(true)
	for len(a.browser.tabs) < n {
		a.openNewBrowserTab()
	}
	tabs := a.browser.tabs
	if tabs[len(tabs)-1].id != a.browser.activeID {
		t.Fatalf("active tab is not the last of %d", len(tabs))
	}
	return a, tabs
}

func TestBrowserTopTabsCompactFitIconsOnly1206(t *testing.T) {
	t.Parallel()
	a, tabs := browserManyTabs(t, 16, false)
	tt := newTester(a)
	tt.Frame()
	tt.Frame()

	first := a.browser.dragBounds[tabs[0].id]
	last := a.browser.dragBounds[tabs[len(tabs)-1].id]
	if title, _ := browserTopTabShows(first.W, false, false, false); title || first.W < browserTabCompactMinW {
		t.Fatalf("inactive tab %v wide, want an icon's width", first.W)
	}
	if last.W < browserTabActiveMinW {
		t.Fatalf("active tab %v wide, want at least %v", last.W, browserTabActiveMinW)
	}
	plus, ok := tt.Find("新建标签页")
	if !ok || last.X+last.W > plus.X || plus.X+plus.W > 1100 {
		t.Fatalf("16 compact tabs overflow: last tab %+v, + at %+v", last, plus)
	}
	cb, ok := tt.Find("关闭标签页")
	if !ok || cb.X < last.X || cb.X+cb.W > last.X+last.W {
		t.Fatalf("first close button %+v is not the active tab's %+v", cb, last)
	}

	tt.Move(first.X+first.W/2, first.Y+first.H/2)
	tt.Frame()
	if cb, _ := tt.Find("关闭标签页"); cb.X < last.X {
		t.Fatalf("hovering an icon-only tab grew a close button at %+v", cb)
	}
	tt.ClickAt(first.X+first.W/2, first.Y+first.H/2)
	tt.Frame()
	if a.browser.activeID != tabs[0].id {
		t.Fatalf("clicking the first icon-only tab activated %d, want %d", a.browser.activeID, tabs[0].id)
	}
}

func TestBrowserTopTabsStandardKeeps124AndScrolls1206(t *testing.T) {
	t.Parallel()
	a, tabs := browserManyTabs(t, 16, true)
	tt := newTester(a)
	tt.Frame()
	tt.Frame()

	first := a.browser.dragBounds[tabs[0].id]
	if first.W != browserTabStandardMinW {
		t.Fatalf("standard tab %v wide, want %v", first.W, browserTabStandardMinW)
	}
	if last := a.browser.dragBounds[tabs[len(tabs)-1].id]; last.X+last.W <= 1100 {
		t.Fatalf("16 standard tabs fit in 1100: last at %+v, want them to scroll", last)
	}
	cb, ok := tt.Find("关闭标签页")
	if !ok || cb.X > first.X+first.W {
		t.Fatalf("standard inactive tab lost its close button: %+v, tab %+v", cb, first)
	}
}

func TestBrowserTabsCompactPersists1206(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	a := newBrowserOpenTestApp(t)
	a.loadSettings(file)
	t.Cleanup(a.settingsSave.cancel)
	if a.browser.standardTabs {
		t.Fatal("compact mode should be on by default")
	}
	if err := a.flushSettings(); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(file); strings.Contains(string(raw), "browserTabsCompact") {
		t.Fatalf("default compact mode written out: %s", raw)
	}

	setter := newBrowserChromeTestApp()
	setter.openSettings(settingsLook)
	tt := newTester(setter)
	tt.Frame()
	clickScrolled(t, tt, "顶部标签栏压缩模式开关")
	tt.Frame()
	if !setter.browser.standardTabs {
		t.Fatal("the switch did not turn compact mode off")
	}

	a.browser.standardTabs = true
	a.saveSettings()
	if err := a.flushSettings(); err != nil {
		t.Fatal(err)
	}
	var saved settings
	raw, _ := os.ReadFile(file)
	if err := json.Unmarshal(raw, &saved); err != nil || saved.BrowserTabsCompact == nil || *saved.BrowserTabsCompact {
		t.Fatalf("browserTabsCompact not saved off: %s", raw)
	}
	next := newBrowserOpenTestApp(t)
	next.loadSettings(file)
	t.Cleanup(next.settingsSave.cancel)
	if !next.browser.standardTabs {
		t.Fatal("standard tabs did not survive a restart")
	}
}
