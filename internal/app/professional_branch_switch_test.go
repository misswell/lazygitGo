package app

import (
	"slices"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func parityBranchSwitchAccessible(t *testing.T, tester *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tester.AccessByRole(role, name)
	if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("branch switch control %q is not visible: found=%v offscreen=%v bounds=%+v",
			name, ok, info.Offscreen, info.Bounds)
	}
	return info
}

func parityBranchSwitchClick(t *testing.T, tester *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	info := parityBranchSwitchAccessible(t, tester, role, name)
	if info.Disabled {
		t.Fatalf("branch switch control %q is disabled", name)
	}
	tester.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tester.Frame()
	return info
}

func parityBranchSwitchCallCount(calls *callRecorder, want string) int {
	count := 0
	for _, call := range calls.all() {
		if call == want {
			count++
		}
	}
	return count
}

func TestParityBranchSwitchButtonAndShortcutShareRealDialog(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	h, _ := menuTestAppWithCalls(t)
	a := h.app
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	h.settle(t)
	if a.focusedKeyboardPane() == "" {
		h.tester.Key(0, ui.KeyF6)
		h.refresh()
		h.settle(t)
	}
	pane := a.focusedKeyboardPane()
	if pane == "" {
		t.Fatal("History did not give a real keyboard pane to restore")
	}

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.settle(t)
	if !a.professionalBranchSwitch.open || a.workspaceTab != sectionHistory {
		t.Fatalf("Cmd+B status: open=%v page=%d, want open switch over History",
			a.professionalBranchSwitch.open, a.workspaceTab)
	}
	if !h.tester.Focused(tr("Search branches")) {
		t.Fatalf("Cmd+B left focus away from the branch search: %q", h.texts())
	}
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, tr("Switch branch")); !ok {
		t.Fatal("Cmd+B did not render the real branch switch dialog")
	}
	current := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "main (local)")
	if !current.Selected || !current.Selectable || !current.Disabled {
		t.Fatalf("current branch row = selected %v selectable %v disabled %v, want all true",
			current.Selected, current.Selectable, current.Disabled)
	}
	if mark, ok := h.tester.AccessByRole(ui.RoleImage, tr("Current branch")); !ok ||
		mark.Offscreen || mark.Bounds.W <= 0 || mark.Bounds.H <= 0 {
		t.Fatalf("current branch check mark is not visible: found=%v offscreen=%v bounds=%+v",
			ok, mark.Offscreen, mark.Bounds)
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	h.settle(t)
	if a.professionalBranchSwitch.open {
		t.Fatal("Escape did not close the branch switch dialog")
	}
	if got := a.focusedKeyboardPane(); got != pane {
		t.Fatalf("Escape restored focus to %q, want %q", got, pane)
	}

	button, ok := professionalControlInfo(h.tester, tr("Switch branch"))
	if !ok || button.Disabled || button.Offscreen || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
		t.Fatalf("the header branch button is unavailable: found=%v disabled=%v offscreen=%v bounds=%+v",
			ok, button.Disabled, button.Offscreen, button.Bounds)
	}
	clickProfessionalButton(t, h.tester, tr("Switch branch"))
	h.refresh()
	h.settle(t)
	if !a.professionalBranchSwitch.open || a.workspaceTab != sectionHistory {
		t.Fatalf("header branch button status: open=%v page=%d",
			a.professionalBranchSwitch.open, a.workspaceTab)
	}
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, tr("Switch branch")); !ok {
		t.Fatal("the header branch button did not open the shared branch switch dialog")
	}
}

func TestParityBranchSwitchFilterKeyboardAndCheckout(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches,
		repository.Branch{Name: "feature/nav", DisplayName: "feature/nav", Subject: "Keyboard navigation"},
	)
	a.snapshotSeq++
	a.session = fakeSession{snapshot: a.snapshot, calls: calls}
	a.setWorkspaceTab(sectionStash)
	h.refresh()
	h.settle(t)

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.tester.Type("feature")
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleListItem, "main (local)"); ok {
		t.Fatal("the search query did not filter out main")
	}
	first := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "feature")
	if !first.Selected {
		t.Fatal("the first filtered branch was not selected")
	}
	h.tester.Key(0, ui.KeyDown)
	h.refresh()
	second := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "feature/nav")
	if !second.Selected {
		t.Fatal("Down did not select the second filtered branch")
	}
	h.tester.Key(0, ui.KeyUp)
	h.refresh()
	first = parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "feature")
	if !first.Selected {
		t.Fatal("Up did not return to the first filtered branch")
	}
	h.tester.Key(0, ui.KeyDown)
	h.refresh()
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	h.settle(t)
	h.waitForCall(t, calls, "checkout:feature/nav")
	if count := parityBranchSwitchCallCount(calls, "checkout:feature/nav"); count != 1 {
		t.Fatalf("Enter recorded %d checkout calls, want one", count)
	}
	if a.professionalBranchSwitch.open {
		t.Fatal("switching branches left the dialog open")
	}
}

func TestParityBranchSwitchWorktreeAndMergeConfirmation(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches,
		repository.Branch{Name: "elsewhere", DisplayName: "elsewhere", Subject: "Other worktree"},
	)
	a.snapshot.Worktrees = []repository.Worktree{
		{Name: "other", Path: "/work/other", Branch: "elsewhere"},
	}
	a.snapshotSeq++
	a.session = fakeSession{snapshot: a.snapshot, calls: calls}
	a.setWorkspaceTab(sectionChanges)
	h.refresh()
	h.settle(t)

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.tester.Type("elsewhere")
	h.refresh()
	row := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "elsewhere")
	if !row.Disabled {
		t.Fatal("a branch checked out in another worktree is not disabled")
	}
	h.tester.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
	h.refresh()
	h.settle(t)
	if parityBranchSwitchCallCount(calls, "checkout:elsewhere") != 0 || !a.professionalBranchSwitch.open {
		t.Fatal("clicking the other-worktree branch checked it out or closed the dialog")
	}

	parityBranchSwitchClick(t, h.tester, ui.RoleButton, tr("Merge into current"))
	h.refresh()
	if a.confirm == nil || a.confirm.title != tr("Merge Branch") {
		t.Fatalf("merge did not open the existing confirmation: %+v", a.confirm)
	}
	if parityBranchSwitchCallCount(calls, "merge:elsewhere") != 0 {
		t.Fatal("opening the merge confirmation ran the merge")
	}
	h.clickButton(t, "Cancel")
	h.refresh()
	if a.confirm != nil || !a.professionalBranchSwitch.open {
		t.Fatal("Cancel closed the branch switch instead of only the confirmation")
	}
	if parityBranchSwitchCallCount(calls, "merge:elsewhere") != 0 {
		t.Fatal("Cancel ran the merge")
	}

	parityBranchSwitchClick(t, h.tester, ui.RoleButton, tr("Merge into current"))
	h.refresh()
	if a.confirm == nil {
		t.Fatal("the second Merge click did not reopen the confirmation")
	}
	h.clickButton(t, "Merge")
	h.refresh()
	h.settle(t)
	h.waitForCall(t, calls, "merge:elsewhere")
	if a.professionalBranchSwitch.open {
		t.Fatal("accepting Merge left the branch switch dialog open")
	}
}

func TestParityBranchSwitchDoubleClickPreferencePersists(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches,
		repository.Branch{Name: "double-click", DisplayName: "double-click", Subject: "Double click target"},
		repository.Branch{Name: "single", DisplayName: "single", Subject: "Single click target"},
	)
	a.snapshotSeq++
	a.session = fakeSession{snapshot: a.snapshot, calls: calls}
	a.setWorkspaceTab(sectionChanges)
	h.refresh()
	h.settle(t)

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	box := parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	if box.Checked {
		t.Fatal("double-click switching started enabled")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	h.refresh()
	box = parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	if !box.Checked {
		t.Fatal("the real checkbox did not enable double-click switching")
	}

	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "double-click")
	h.refresh()
	h.settle(t)
	if !a.professionalBranchSwitch.open || parityBranchSwitchCallCount(calls, "checkout:double-click") != 0 {
		t.Fatal("one click switched while double-click preference was on")
	}
	row := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "double-click")
	if !row.Selected {
		t.Fatal("one click did not select the row while double-click preference was on")
	}
	doubleClickAt(t, h.tester, "double-click")
	h.refresh()
	h.settle(t)
	h.waitForCall(t, calls, "checkout:double-click")
	if parityBranchSwitchCallCount(calls, "checkout:double-click") != 1 || a.professionalBranchSwitch.open {
		t.Fatal("double click did not switch exactly once and close")
	}

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	box = parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	if !box.Checked {
		t.Fatal("the double-click preference was lost after closing the dialog")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	h.refresh()
	box = parityBranchSwitchAccessible(t, h.tester, ui.RoleCheckBox, tr("Double-click to switch branches"))
	if box.Checked {
		t.Fatal("the real checkbox did not turn double-click switching off")
	}
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "single")
	h.refresh()
	h.settle(t)
	h.waitForCall(t, calls, "checkout:single")
	if parityBranchSwitchCallCount(calls, "checkout:single") != 1 || a.professionalBranchSwitch.open {
		t.Fatal("one click did not switch after turning double-click preference off")
	}
}

func TestParityBranchSwitchRelativeTimeAndUserBinding(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	h, _ := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches,
		repository.Branch{Name: "timed", DisplayName: "timed", Subject: "Relative time target"},
	)
	a.snapshotSeq++
	a.branchTips = map[string]repository.BranchTip{
		"timed": {Unix: time.Now().Add(-2 * time.Hour).Unix()},
	}
	a.branchTipsSeq = a.snapshotSeq
	h.refresh()

	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.tester.Type("timed")
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleListItem, "timed"); !ok {
		t.Fatal("the timed local branch is missing from the filtered list")
	}
	if !slices.Contains(h.texts(), "2 hours ago") {
		t.Fatalf("the branch row did not show its relative time: %q", h.texts())
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()

	customKey := boundKey{ui.Cmd, ui.KeyB}
	a.settings.KeyBindings = map[string][]string{
		"global/whitespace": {keyChordText(customKey)},
	}
	a.setWorkspaceTab(sectionHistory)
	h.refresh()
	h.settle(t)
	if !a.keyIsCustomized(customKey.mods, customKey.key) {
		t.Fatal("customized Cmd+B binding was not recognized")
	}
	h.tester.Key(customKey.mods, customKey.key)
	h.refresh()
	if a.professionalBranchSwitch.open {
		t.Fatal("the default Cmd+B branch shortcut overrode the user's binding")
	}
	if a.workspaceTab != sectionHistory {
		t.Fatalf("the customized Cmd+B pressed changed the page to %d", a.workspaceTab)
	}
}
