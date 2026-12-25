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
	if !a.professionalBranchSwitch.open {
		t.Fatal("Cmd+B did not open the professional branch switcher")
	}
	if a.workspaceTab != sectionStash {
		t.Fatalf("Cmd+B changed the page to %d, want Stash", a.workspaceTab)
	}
	if !h.tester.Focused("Search branches") {
		t.Fatalf("Cmd+B left focus away from the branch search: %q", h.tester.Texts())
	}
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Switch branch"); !ok {
		t.Fatal("Cmd+B did not render the branch switch dialog")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.professionalBranchSwitch.open {
		t.Fatal("Escape did not close the branch switcher")
	}
	if a.workspaceTab != sectionStash {
		t.Fatalf("closing the branch switcher changed the page to %d", a.workspaceTab)
	}

	// The side-rail branch page is separate from Cmd+B and still supports the
	// existing rename command.
	if err := h.tester.Click("Branches"); err != nil {
		t.Fatalf("open the side-rail branch page: %v", err)
	}
	h.refresh()
	h.settle(t)
	if a.workspaceTab != sectionStash || !a.professionalAuxShown() ||
		a.professional.auxPanel != professionalAuxBranches {
		t.Fatalf("side-rail branch page: page=%d shown=%v panel=%d",
			a.workspaceTab, a.professionalAuxShown(), a.professional.auxPanel)
	}
	if _, ok := a.branchAt(a.selectedBranchRow); !ok {
		t.Fatalf("the side-rail branch page did not choose a branch: row=%d", a.selectedBranchRow)
	}
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyR)
	h.refresh()
	h.settle(t)
	if !a.showRenameForm || a.renameBranch == "" {
		t.Fatal("Cmd+Shift+R did not use the existing branch rename command from the side rail")
	}
	h.clickButton(t, "Cancel")
	if a.showRenameForm {
		t.Fatal("Cancel did not close the branch rename form")
	}

	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyB)
	h.refresh()
	if a.workspaceTab != sectionCompare {
		t.Fatalf("Cmd+Shift+B opened %d, want Compare refs", a.workspaceTab)
	}

	t.Run("classic layout", func(t *testing.T) {
		h := menuTestApp(t)
		a := h.app
		useClassicRegressionLayout(t, a)
		a.setWorkspaceTab(sectionStash)
		h.refresh()
		h.settle(t)

		h.tester.Key(ui.Cmd, ui.KeyB)
		h.refresh()
		h.settle(t)
		if a.workspaceTab != sectionBranches {
			t.Fatalf("classic Cmd+B opened %d, want the branch list", a.workspaceTab)
		}
		if a.professionalBranchSwitch.open {
			t.Fatal("classic Cmd+B opened the professional branch switcher")
		}
	})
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
