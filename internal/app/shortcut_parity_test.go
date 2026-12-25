package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestUGitWorkspaceAndBranchShortcuts(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.setWorkspaceTab(sectionStash)
	h.refresh()

	h.tester.Key(ui.Cmd, ui.Key1)
	h.refresh()
	if a.workspaceTab != sectionChanges {
		t.Fatalf("Cmd+1 opened %d, want Changes", a.workspaceTab)
	}

	h.tester.Key(ui.Cmd, ui.Key2)
	h.refresh()
	if a.workspaceTab != sectionHistory {
		t.Fatalf("Cmd+2 opened %d, want History", a.workspaceTab)
	}

	a.setWorkspaceTab(sectionStash)
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	if a.workspaceTab != sectionBranches {
		t.Fatalf("Cmd+B opened %d, want the branch list", a.workspaceTab)
	}

	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyR)
	h.refresh()
	if !a.showRenameForm || a.renameBranch == "" {
		t.Fatal("Cmd+Shift+R did not use the existing branch rename command")
	}
	a.showRenameForm = false
	h.refresh()

	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	if a.workspaceTab != sectionCompare {
		t.Fatalf("Cmd+Shift+B opened %d, want Compare refs", a.workspaceTab)
	}
}

func TestUGitGlobalSearchShortcutFocusesThePalette(t *testing.T) {
	s, tt, updated := newShellTester(t, repository.Snapshot{
		Root: "/work/project", Branch: "main", HeadHash: "abc123",
	})
	openShellRepo(t, s, tt, updated, "/work/project")
	a := s.activeApp()
	if a.state != stateReady {
		t.Fatalf("repository did not open: %v %q", a.state, a.errMessage)
	}
	a.setWorkspaceTab(sectionHistory)
	redraw()
	tt.Frame()

	tt.Key(ui.Cmd, ui.KeyK)
	redraw()
	tt.Frame()
	if !s.palette.open {
		t.Fatal("Cmd+K did not open the global search palette")
	}
	if !tt.Focused("Search commands") {
		t.Fatalf("Cmd+K left focus away from global search: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	redraw()
	tt.Frame()
	if s.palette.open {
		t.Fatal("Escape did not close global search")
	}
}

func TestUGitShortcutDefaultsDoNotStealCustomBindings(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.setWorkspaceTab(sectionStash)
	a.settings.KeyBindings = map[string][]string{
		"global/whitespace": {keyChordText(boundKey{ui.Cmd, ui.Key1})},
	}
	h.refresh()
	h.tester.Key(ui.Cmd, ui.Key1)
	h.refresh()
	if a.workspaceTab != sectionStash {
		t.Fatalf("a customized Cmd+1 action was replaced by Changes: %d", a.workspaceTab)
	}

	a.settings.DisableShortcuts = true
	h.refresh()
	h.tester.Key(ui.Cmd, ui.Key2)
	h.refresh()
	if a.workspaceTab != sectionStash {
		t.Fatalf("Cmd+2 fired while shortcuts were disabled: %d", a.workspaceTab)
	}
}
