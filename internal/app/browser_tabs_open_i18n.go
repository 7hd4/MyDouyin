package app

func init() {
	for zh, en := range map[string]string{
		"在后台新标签页打开": "Open in New Background Tab",
		"在新标签页打开":   "Open in New Tab",
		"快速预览":      "Quick Preview",
		"小红书":       "Xiaohongshu",
	} {
		if _, exists := enText[zh]; !exists {
			enText[zh] = en
		}
	}
}
