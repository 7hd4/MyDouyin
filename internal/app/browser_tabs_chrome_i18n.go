package app

func init() {
	for zh, en := range map[string]string{
		"标签页":        "Tabs",
		"复制标签页":      "Duplicate Tab",
		"固定标签页":      "Pin Tab",
		"取消固定标签页":    "Unpin Tab",
		"静音标签页":      "Mute Tab",
		"取消静音标签页":    "Unmute Tab",
		"向左移动":       "Move Left",
		"向右移动":       "Move Right",
		"关闭标签页":      "Close Tab",
		"关闭其他标签页":    "Close Other Tabs",
		"关闭右侧标签页":    "Close Tabs to the Right",
		"恢复刚关闭的标签页":  "Reopen Closed Tab",
		"切换左侧竖向标签栏":  "Switch to Left Vertical Tab Bar",
		"全部标签页":      "All Tabs",
		"切换顶部水平标签栏":  "Switch to Top Horizontal Tab Bar",
		"收起侧边标签栏":    "Collapse Sidebar",
		"展开侧边标签栏":    "Expand Sidebar",
		"新建标签页 / 搜索": "New Tab / Search",
		"搜索全站内容、粘贴视频链接，或快速启动任意平台": "Search across platforms, paste a video URL, or launch any app",
		"前往或搜索":       "Go or Search",
		"B站 b:":       "Bilibili b:",
		"YouTube yt:": "YouTube yt:",
		"抖音 dy:":      "Douyin dy:",
		"红果 hg:":      "Hongguo hg:",
		"番茄 fq:":      "Fanqie fq:",
		"快速启动":        "Quick Launch",
		"中键点击可在后台新标签页打开": "Middle-click to open in a background tab",
		"在当前标签页打开":       "Open in Current Tab",
		"在后台新标签页打开":      "Open in Background Tab",
		"最近观看与阅读":        "Recently Watched & Read",
		"浏览器标签页模式":       "Browser Tab Mode",
		"启用浏览器标签页模式":     "Enable Browser Tab Mode",
		"启用浏览器标签页模式开关":   "Enable Browser Tab Mode toggle",
		"开启多标签工作区，支持顶部或侧边标签栏与快捷新标签页": "Enable a multi-tab workspace with top or vertical tab bars and a quick New Tab page",
		"标签栏布局":   "Tab Bar Layout",
		"标签栏布局选择": "Tab bar layout selection",
		"选择经典顶部水平标签栏，或 Arc 风格左侧竖向标签栏": "Choose a classic top horizontal tab bar or an Arc-style left vertical tab sidebar",
		"收起左侧竖向标签栏":   "Collapse Left Vertical Tab Bar",
		"收起左侧竖向标签栏开关": "Collapse Left Vertical Tab Bar toggle",
		"将左侧标签栏收起以获得更宽画面，鼠标移至左边缘自动滑出":   "Collapse the left tab sidebar for more room; hover the left edge to peek",
		"播放时自动收起左侧标签栏":                  "Auto-Hide Left Tab Bar During Playback",
		"播放时自动收起左侧标签栏开关":                "Auto-Hide Left Tab Bar During Playback toggle",
		"视频播放时自动隐藏左侧竖向标签栏，悬停屏幕左边缘可随时呼出": "Automatically hide the left tab bar while playing video; hover the left edge to reveal",
	} {
		if _, exists := enText[zh]; !exists {
			enText[zh] = en
		}
	}
}
