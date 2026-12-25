package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// openHistoryMoreActionsMenu opens the one-row History toolbar's More menu
// through the real button, where secondary commit-list actions now live.
func openHistoryMoreActionsMenu(t *testing.T, tester *ui.Tester) {
	t.Helper()
	for _, info := range tester.AccessAll() {
		if info.Name != tr("More history actions") || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		switch info.Role {
		case ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton:
			tester.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
			tester.Frame()
			return
		}
	}
	t.Fatal("the History toolbar has no More actions button")
}

// openRepositoryMoreActionsMenu opens the workspace repository header's More
// menu, not a page toolbar's same-named button lower in the window.
func openRepositoryMoreActionsMenu(t *testing.T, tester *ui.Tester) {
	t.Helper()
	var best ui.Rect
	found := false
	for _, info := range tester.AccessAll() {
		if info.Name != "More actions" || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		if !found || info.Bounds.Y < best.Y {
			best, found = info.Bounds, true
		}
	}
	if !found {
		t.Fatal("the workspace header has no More actions button")
	}
	tester.ClickAt(ui.Point{X: best.X + best.W/2, Y: best.Y + best.H/2})
	tester.Frame()
}

// pickHistoryMenuAction chooses one action from the openable History More
// menu without settling harness updates.
func pickHistoryMenuAction(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	openHistoryMoreActionsMenu(t, tester)
	if err := chooseMenuPath(tester, label); err != nil {
		t.Fatalf("the History More menu has no %q action", label)
	}
	tester.Frame()
}

// pickHistoryMenuActionFor is pickHistoryMenuAction for a harness, settling
// the updates the chosen action queued.
func pickHistoryMenuActionFor(t *testing.T, h *harness, label string) {
	t.Helper()
	pickHistoryMenuAction(t, h.tester, label)
	h.settle(t)
}

// drawnMenuItemAccess returns the named item of a menu drawn inside the window.
func drawnMenuItemAccess(t *testing.T, tester *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	for _, info := range tester.AccessAll() {
		switch info.Role {
		case ui.RoleMenuItem, ui.RoleMenuItemCheckBox, ui.RoleMenuItemRadio:
			if info.Name == label && info.Bounds.W > 0 && info.Bounds.H > 0 {
				return info
			}
		}
	}
	t.Fatalf("the open menu has no %q item", label)
	return ui.AccessInfo{}
}

// clickCommitSelectionToggle turns multi-select on or off through the real
// control: History keeps it in More history actions, Graph on its header.
func clickCommitSelectionToggle(t *testing.T, h *harness) {
	t.Helper()
	if h.app.workspaceTab == sectionHistory {
		pickHistoryMenuActionFor(t, h, "Select multiple commits")
		return
	}
	if err := h.tester.Click("Select multiple commits"); err != nil {
		t.Fatal(err)
	}
}
