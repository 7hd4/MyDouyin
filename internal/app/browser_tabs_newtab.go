package app

import "github.com/egoist/mygo/ui"

// browser_tabs_newtab.go renders the Browser New Tab Page (Omnibox URL / search
// input, 10-platform quick launch grid, and recent cross-platform history).

func (a *app) browserNewTabView(c *ui.Context) {
	t := a.browserActiveTab()
	if t == nil {
		return
	}
	ui.Column(c.Key("browser-newtab")).Fill().Padding(40, 32).Gap(20).
		AlignItems(ui.Center).Background(pal.bg).Children(func() {
		ui.Text(c, tl("新标签页")).FontSize(22).FontWeight(700).TextColor(pal.strong)
		in := ui.TextInput(c.Key("browser-omnibox"), &t.omnibox).Bind(&t.omniboxBox).
			Width(520).Height(40).
			Placeholder(tl("输入关键词搜索或粘贴视频链接")).Label(tl("地址与搜索栏"))
		if t.focusOmni {
			t.focusOmni = false
			in.Focus()
		}
		if in.Submitted() {
			a.browserOpenOmnibox(t.omnibox, false)
		}
		ui.Row(c.Key("browser-newtab-modes")).Gap(10).Wrap().Justify(ui.Center).Children(func() {
			for _, m := range a.modes.shown() {
				mode := m
				if ui.Button(c.Key("nt-"+mode.String()), tl(a.modeTitle(mode))).Clicked() {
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
				}
			}
		})
	})
}
