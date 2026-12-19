package app

import (
	"time"

	"github.com/egoist/mygo"
)

// browser_tabs_audio.go (scaffold contracts — implemented by Worker 1).
// Owns true simultaneous background playback ticks, per-tab independent audio/mute,
// sleeping tabs, auto-PiP handoff, tab groups, per-tab back/forward/reload,
// window detachment, and macOS Cmd+W close handling.

func (a *app) browserApplyTabVolume(_ *browserTab)       {}
func (a *app) browserApplyAllBackgroundVolumes()         {}
func (a *app) browserTickBackgroundTabs(_ time.Time)     {}
func (a *app) muteOtherBrowserTabs(_ uint64)             {}
func (a *app) sleepBrowserTab(_ uint64)                  {}
func (a *app) wakeBrowserTab(_ uint64)                   {}
func (a *app) browserTabPreview(t *browserTab) browserTabPreviewInfo {
	if t == nil {
		return browserTabPreviewInfo{}
	}
	return browserTabPreviewInfo{
		title:    a.browserTabTitle(t),
		platform: tl(a.modeTitle(t.mode)),
		muted:    t.muted,
		sleeping: t.sleeping,
	}
}
func (a *app) browserGroupByID(_ uint64) *browserTabGroup                        { return nil }
func (a *app) createBrowserTabGroup(_, _ string, _ uint64) *browserTabGroup      { return nil }
func (a *app) setBrowserTabGroup(_, _ uint64)                                    {}
func (a *app) toggleBrowserTabGroupCollapsed(_ uint64)                           {}
func (a *app) renameBrowserTabGroup(_ uint64, _ string)                          {}
func (a *app) recolorBrowserTabGroup(_ uint64, _ string)                         {}
func (a *app) muteBrowserTabGroup(_ uint64, _ bool)                              {}
func (a *app) ungroupBrowserTabGroup(_ uint64)                                   {}
func (a *app) closeBrowserTabGroup(_ uint64)                                     {}
func (a *app) detachBrowserTabToWindow(_ uint64) bool                            { return false }
func (a *app) browserTabGoBack() bool                                            { return false }
func (a *app) browserTabGoForward() bool                                         { return false }
func (a *app) browserTabCanGoBack(_ *browserTab) bool                            { return false }
func (a *app) browserTabCanGoForward(_ *browserTab) bool                         { return false }
func (a *app) browserReloadActiveTab() bool                                      { return false }
func (a *app) browserHandleCloseShortcut(w *mygo.Window) bool {
	if a.browser.on && (w == nil || w == a.win) {
		if cur := a.browserActiveTab(); cur != nil {
			if len(a.browser.tabs) == 1 && cur.kind == browserTabNew {
				return false
			}
			a.closeBrowserTab(cur.id)
			return true
		}
	}
	return false
}
