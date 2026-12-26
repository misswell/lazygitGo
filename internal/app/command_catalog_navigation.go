package app

import "github.com/egoist/mygo/ui"

func pullCommandState(ctx commandContext) commandState {
	// The professional toolbar disables Update while there is no remote.
	if ctx.App != nil && ctx.App.professionalShellActive() {
		return fetchState(ctx)
	}
	return repositoryState(ctx)
}

// These aliases belong to the page, not the customizable Git command table.
// A palette can be open while its own input owns focus, so check the underlying
// page and user bindings here, not the temporary focus of the search field.
func (spec commandSpec) navigationChord(a *app) string {
	if a == nil {
		return spec.Chord
	}
	mods := ui.Cmd
	var key ui.Key
	var suffix string
	switch spec.ID {
	case commandOpenChanges:
		key, suffix = ui.Key1, "+1"
	case "workspace/history":
		key, suffix = ui.Key2, "+2"
	case "commands/palette-search":
		key, suffix = ui.KeyK, "+K"
	case "branches/open-list":
		key, suffix = ui.KeyB, "+B"
	case "workspace/compare":
		if !a.professionalShellActive() || a.session == nil {
			return ""
		}
		mods, key, suffix = ui.Cmd|ui.Shift, ui.KeyB, "+Shift+B"
	case "repository/clone":
		home := !a.settings.ClassicLayout && (a.state == stateEmpty || a.state == stateError) &&
			a.utilityTab == nil && a.workbench == nil && !a.professionalHomeManagerOpen
		if (!home && !a.professionalShellActive()) || !a.branchCommandUsesDefaultKey(professionalCloneShortcutID) {
			return ""
		}
		mods, key, suffix = ui.Cmd|ui.Shift, ui.KeyO, "+Shift+O"
	case "global/scheduled-tasks":
		if ui.Cmd == ui.Ctrl || a.state != stateReady {
			return ""
		}
		key, suffix = ui.KeyI, "+I"
	case "changes/apply-patch":
		const id = "git/Changes/Preview and apply a patch or diff file"
		if a.settings.DisableShortcuts || a.workspaceTab != sectionChanges {
			return ""
		}
		if keys := a.keysOf(id); len(keys) != 0 {
			return boundKeyLabel(keys[0])
		}
		return ""
	default:
		return spec.Chord
	}
	if a.settings.DisableShortcuts || a.keyIsCustomized(mods, key) {
		return ""
	}
	for _, custom := range a.settings.CustomCommands {
		if m, k, ok := parseCustomCommandKey(custom.Key); ok && m == mods && k == key {
			return ""
		}
	}
	return cmdShortcutChord() + suffix
}

func navigationCommandSpecs() []commandSpec {
	utility := func(id commandID, label, tab string, render func(*app)) commandSpec {
		return commandSpec{ID: id, Label: label, Group: commandGroupApplication,
			Resolve: func(ctx commandContext) commandState {
				if ctx.App == nil || ctx.App.openUtilityTab == nil {
					return commandState{}
				}
				return appState(ctx)
			},
			Run: func(ctx commandContext) { ctx.App.openUtilityTab(tab, tr(label), render) },
		}
	}
	return []commandSpec{
		utility("global/scheduled-tasks", "Scheduled tasks", "scheduled-tasks", (*app).professionalSchedulePage),
		utility("global/table-compare", "Table compare", "table-compare", (*app).professionalTableComparePage),
		{ID: "repository/recent", Label: "Recent repositories", Group: commandGroupNavigation, Glyph: folderOpenIcon,
			Keywords: []string{"switch", "repository", "recent", "folders"}, KeepOpen: true,
			Resolve: func(ctx commandContext) commandState {
				if ctx.Shell == nil || ctx.App == nil || ctx.App.state != stateReady {
					return commandState{}
				}
				return shellState(ctx)
			},
			Run: func(ctx commandContext) {
				s := ctx.Shell
				if !s.palette.open {
					s.openCommandPaletteWithQuery("~")
					return
				}
				s.palette.query = "~"
				s.paletteQueryEdited()
				if s.palette.search.Valid() {
					s.palette.search.Focus()
				}
			}},
		{ID: "branches/open-list", Label: "Switch branch", Group: commandGroupNavigation, Glyph: branchesIcon,
			Resolve: func(ctx commandContext) commandState {
				if ctx.Shell == nil || ctx.App == nil || !ctx.App.professionalShellActive() {
					return commandState{}
				}
				return repositoryStateAllowBusy(ctx)
			},
			Run: openBranchSwitchCommand},
	}
}

func openBranchSwitchCommand(ctx commandContext) {
	s, a := ctx.Shell, ctx.App
	// Hand the original pane to the popover for Escape. Restoring it as the
	// palette closes would take focus back from the new search field.
	fromPalette, restore := s.palette.open, s.palette.restore
	if fromPalette {
		s.closeCommandPalette(false)
	}
	s.request(func() {
		if s.activeApp() != a || !a.professionalShellActive() || s.palette.open || s.activity.open || a.modalOpen() {
			return
		}
		a.openProfessionalBranchSwitch()
		if !fromPalette || !a.professionalBranchSwitch.open {
			return
		}
		if restore.app == a && restore.pane != "" {
			a.professionalBranchSwitch.restore = restore
		}
		// The shell drains its queue before the overlay bindings finish
		// unmounting the palette and attaching the branch search.
		if window := a.keyWindow; window != nil {
			window.Post(safeEvent0(func() {
				branch := &a.professionalBranchSwitch
				if s.activeApp() == a && a.keyWindow == window && branch.open && branch.search.Valid() &&
					!s.palette.open && !s.activity.open && !a.modalOpen() {
					branch.search.Focus()
				}
			}))
		}
	})
}
