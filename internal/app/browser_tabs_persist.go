package app

// browser_tabs_persist.go (scaffold contracts — implemented by Worker 3).
// Owns Session Restore export/import for open tabs and groups across restarts.

func (a *app) browserExportSavedSession() ([]browserSavedTab, []browserSavedGroup, int) {
	return nil, nil, 0
}
func (a *app) browserRestoreSavedSession(_ []browserSavedTab, _ []browserSavedGroup, _ int) {}
func (a *app) browserMaybeRestoreOnReady()                                                 {}
