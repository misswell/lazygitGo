package app

import "github.com/egoist/mygo/ui"

const professionalCloneShortcutID = "repository/clone-url-shortcut"

// A configured binding takes precedence even when Home's search has focus.
func (a *app) professionalCloneShortcutAvailable(homeSearch bool) bool {
	if a.settings.ClassicLayout || a.settings.DisableShortcuts || a.keyIsCustomized(ui.Cmd|ui.Shift, ui.KeyO) ||
		!a.branchCommandUsesDefaultKey(professionalCloneShortcutID) || a.terminalFocused() || a.fileEditing ||
		a.shellOverlayOpen != nil && a.shellOverlayOpen() || a.modalOpen() {
		return false
	}
	for _, command := range a.settings.CustomCommands {
		if mods, key, ok := parseCustomCommandKey(command.Key); ok && mods == ui.Cmd|ui.Shift && key == ui.KeyO {
			return false
		}
	}
	if a.textFocused() && !homeSearch {
		return false
	}
	if a.state == stateEmpty || a.state == stateError {
		return a.utilityTab == nil && a.workbench == nil && !a.cloneOpen && !a.professionalHomeManagerOpen && !a.anyFormOpen()
	}
	return a.professionalShellActive() && !a.anyFormOpen()
}

func (a *app) requestProfessionalCloneURL(homeSearch bool) {
	if !a.professionalCloneShortcutAvailable(homeSearch) {
		return
	}
	if a.state == stateEmpty || a.state == stateError {
		a.professionalCloneURLRequested = true
		redraw()
		return
	}
	if a.openProfessionalCloneURLTab != nil {
		a.openProfessionalCloneURLTab()
	}
}

func (a *app) registerProfessionalCloneShortcut(bind keyBinder) {
	if !a.professionalCloneShortcutAvailable(false) {
		return
	}
	a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyO, professionalCloneShortcutID,
		cmdShortcutChord()+"+Shift+O", tr("Clone repository"), func() { a.requestProfessionalCloneURL(false) })
}
