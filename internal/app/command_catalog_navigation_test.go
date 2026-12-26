package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCommandCatalogCloneUsesProfessionalURLPage(t *testing.T) {
	s, tt, a := readyPaletteShell(t)
	a.settings.DisableShortcuts = true
	s.openCommandPaletteWithQuery("repository/clone")
	redraw()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	requireProfessionalCloneURLShortcut(t, s, tt)
	if s.palette.open || !s.activeApp().professionalHomeManagerOpen || a.state != stateReady {
		t.Fatal("clone did not leave the palette for the professional manager")
	}
}

func TestCommandCatalogClonePreservesClassicForm(t *testing.T) {
	s := newShell(nil)
	s.settings.ClassicLayout = true
	page := newSettledShellTab(s, "")
	page.app.settings.ClassicLayout = true
	s.tabs = []*tab{page}
	paletteSpec(t, "repository/clone").Run(s.commandContext())
	s.applyPending()
	if !page.app.cloneOpen || page.app.professionalCloneURLRequested {
		t.Fatal("classic clone did not use its standalone form")
	}
}

func TestCommandCatalogRecentEntryAndBranchSwitch(t *testing.T) {
	s, tt, a := readyPaletteShell(t)
	a.recentRepositories = []recentRepository{{Name: "Sample project", Path: nativePath("/work/sample")}}
	s.openCommandPaletteWithQuery("repository/recent")
	redraw()
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	redraw()
	tt.Frame()
	if !s.palette.open || s.palette.query != "~" || !tt.Focused("Search commands") {
		t.Fatalf("recent repository command did not enter focused search: %q", s.palette.query)
	}
	tt.Type("sample")
	redraw()
	tt.Frame()
	rows := s.commandPaletteCandidates()
	if len(rows) != 1 || rows[0].ID != commandID("recent/open/"+nativePath("/work/sample")) {
		t.Fatalf("recent filter returned %+v", rows)
	}
	s.closeCommandPalette(true)
	redraw()
	tt.Frame()
	s.openCommandPaletteWithQuery("branches/open-list")
	redraw()
	tt.Frame()
	if !s.palette.open || !tt.Focused("Search commands") {
		t.Fatal("branch command did not start from the focused palette")
	}
	restore := s.palette.restore
	tt.Key(0, ui.KeyEnter)
	redraw()
	tt.Frame()
	if s.palette.open || a.workspaceTab != sectionChanges || !a.professionalBranchSwitch.open || !tt.Focused("Search branches") {
		t.Fatalf("branch switch handoff: palette=%v section=%d popover=%v searchFocused=%v pending=%d",
			s.palette.open, a.workspaceTab, a.professionalBranchSwitch.open, tt.Focused("Search branches"), len(s.pending))
	}
	if restore.pane != "" && a.professionalBranchSwitch.restore != restore {
		t.Fatal("branch popover lost the original pane for Escape")
	}
	tt.Type("feature")
	if a.professionalBranchSwitch.query != "feature" || s.palette.query != "" {
		t.Fatal("typing after the handoff did not reach the branch filter exclusively")
	}
}

func TestCommandCatalogBranchSwitchQueuesAfterPaletteClose(t *testing.T) {
	s := newShell(nil)
	s.pathUserData = t.TempDir()
	page := readyShellTab(s, "/work/branches")
	a := page.app
	a.session = fakeSession{snapshot: a.snapshot}
	a.workspaceTab = sectionChanges
	s.palette.open = true
	s.palette.restore = focusRestoreTarget{app: a, pane: "changes"}
	paletteSpec(t, "branches/open-list").Run(s.commandContext())
	if s.palette.open || len(s.pending) != 1 || a.professionalBranchSwitch.open || a.keyboardFocus != "" {
		t.Fatal("branch command must close the palette and queue the popover without refocusing the page")
	}
	a.confirm = &confirmRequest{}
	s.applyPending()
	if a.professionalBranchSwitch.open || a.confirm == nil || len(s.pending) != 0 {
		t.Fatal("queued branch switch displaced a new confirmation")
	}
}

func TestCommandCatalogNavigationChordsFollowBindings(t *testing.T) {
	s, _, a := readyPaletteShell(t)
	ctx := s.commandContext()
	catalog := s.catalogFor(ctx)
	cmd := cmdShortcutChord()
	for id, chord := range map[commandID]string{
		commandOpenChanges: cmd + "+1", "workspace/history": cmd + "+2",
		"branches/open-list": cmd + "+B", "repository/clone": cmd + "+Shift+O",
		"workspace/compare": cmd + "+Shift+B", "changes/apply-patch": "Ctrl+I",
	} {
		row, ok := catalogCandidate(catalog.Search(ctx, chord, nil), id)
		if !ok || s.paletteChord(row) != chord {
			t.Errorf("search for %q did not return %s with the same hint: %+v", chord, id, row)
		}
	}
	a.settings.KeyBindings = map[string][]string{"global/whitespace": {keyChordText(boundKey{ui.Cmd, ui.Key1})}}
	a.settings.CustomCommands = []customCommandSetting{{Name: "mine", Key: keyChordText(boundKey{ui.Cmd | ui.Shift, ui.KeyO})}}
	for _, id := range []commandID{commandOpenChanges, "repository/clone"} {
		row, ok := catalogCandidate(catalog.Search(ctx, string(id), nil), id)
		if !ok || !row.Enabled || s.paletteChord(row) != "" {
			t.Errorf("%s must stay clickable without claiming an overridden key: %+v", id, row)
		}
	}
	a.settings.DisableShortcuts = true
	if row, ok := catalogCandidate(catalog.Search(ctx, "workspace/history", nil), "workspace/history"); !ok || row.Chord != "" {
		t.Fatal("disabled shortcuts still advertised the History key")
	}
}

func TestCommandCatalogCompareUsesProfessionalWindow(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	a := h.app
	factory := &parityCompareWindowFactory{}
	a.compare.windowFactory = factory.open
	a.compare.windowParentSize = func() (int, int) { return 1400, 900 }
	tab := a.workspaceTab
	paletteSpec(t, "workspace/compare").Run(commandContext{App: a})
	window := factory.last(t)
	defer window.Close()
	if window.focused == 0 || a.workspaceTab != tab || a.compare.window == nil {
		t.Fatal("comparison command replaced the current section instead of opening the comparison window")
	}
}
