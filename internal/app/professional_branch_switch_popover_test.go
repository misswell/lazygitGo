package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchSwitchAnchoredPopoverAndSelectedMerge(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches, repository.Branch{Name: "feature/demo", DisplayName: "feature/demo"})
	a.snapshotSeq++
	a.session = fakeSession{snapshot: a.snapshot, calls: calls}
	h.refresh()
	anchor := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Switch branch")
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	panel := parityBranchSwitchAccessible(t, h.tester, ui.RoleDialog, "Switch branch")
	if panel.Bounds.W > 400 || panel.Bounds.X > anchor.Bounds.X+anchor.Bounds.W || panel.Bounds.X+panel.Bounds.W < anchor.Bounds.X ||
		panel.Bounds.Y < anchor.Bounds.Y+anchor.Bounds.H-1 {
		t.Fatalf("branch panel %+v is not compact and below its anchor %+v", panel.Bounds, anchor.Bounds)
	}
	if !h.tester.Focused("Search branches") {
		t.Fatal("branch filter did not receive focus")
	}
	merge := parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if !merge.Disabled {
		t.Fatal("merge was enabled for the current branch")
	}
	count := 0
	for _, node := range h.tester.AccessAll() {
		if node.Role == ui.RoleButton && node.Name == "Merge into current" && !node.Offscreen {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d visible merge buttons, want one", count)
	}
	h.tester.Type("feature/demo")
	h.refresh()
	merge = parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if merge.Disabled {
		t.Fatal("filtered non-current branch cannot be merged")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleButton, "Merge into current")
	h.refresh()
	if a.confirm == nil || !strings.Contains(a.confirm.message, "feature/demo") {
		t.Fatalf("merge confirmation does not target the selected full ref: %+v", a.confirm)
	}
	if calls.has("merge:feature/demo") {
		t.Fatal("merge ran before confirmation")
	}
	h.clickButton(t, "Cancel")
	h.refresh()
	if a.confirm != nil || !a.professionalBranchSwitch.open {
		t.Fatal("cancel did not return to the branch panel")
	}
	if err := h.tester.Click("Search branches"); err != nil {
		t.Fatalf("focus branch filter: %v", err)
	}
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("no-such-branch")
	h.refresh()
	merge = parityBranchSwitchAccessible(t, h.tester, ui.RoleButton, "Merge into current")
	if !merge.Disabled {
		t.Fatal("merge remained enabled with no matching branch")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.professionalBranchSwitch.open {
		t.Fatal("Escape did not close the branch panel")
	}
}
