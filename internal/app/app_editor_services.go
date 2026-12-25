package app

// attachUI joins the embedded UI state and captures the desktop browser
// action before the professional shell builds links that use it after render.
func (a *app) attachUI() {
	a.uiState.attachUI()
	if a.openExternalURL == nil {
		a.openExternalURL = currentServices().OpenURL
	}
}

// leaveProfessionalWorkspaceForEditor returns the Workspace page from its
// file browser to the retained built-in editor.
func (a *app) leaveProfessionalWorkspaceForEditor() {
	a.professionalWorkspace.active = false
	a.professionalWorkspace.pending = false
}
