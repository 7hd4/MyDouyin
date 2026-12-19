package app

import "github.com/egoist/mygo/ui"

// browser_tabs_switcher.go (scaffold contracts — implemented by Worker 2).
// Owns the searchable All-Tabs Switcher popover (Cmd+Shift+A / '⌄') and the
// Tab Hover Preview floating card.

func (a *app) openBrowserTabSwitcher()                   {}
func (a *app) closeBrowserTabSwitcher()                  {}
func (a *app) browserTabSwitcherOverlay(_ *ui.Context)   {}
func (a *app) browserTabHoverPreviewOverlay(_ *ui.Context) {}
