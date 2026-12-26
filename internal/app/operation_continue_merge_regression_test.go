package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestMergeContinueVisibilityRetainsConflictAndLegacyProtection(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.snapshot.Operation = "merge"
	h.app.snapshot.OperationState = &repository.OperationState{
		Type:    repository.OperationTypeMerge,
		Actions: []repository.OperationAction{repository.OperationActionContinue, repository.OperationActionAbort},
	}
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Continue"); ok {
		t.Fatal("a resolved merge must use the commit box")
	}

	h.app.snapshot.Files = []repository.File{{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true}}
	h.app.snapshotSeq++
	h.refresh()
	if !h.tester.HasText("MERGE") {
		t.Fatal("merge conflict lost its operation label")
	}
	button, ok := h.tester.AccessByRole(ui.RoleButton, "Continue")
	if !ok || !button.Disabled {
		t.Fatalf("rich merge conflict Continue: %+v, found=%v", button, ok)
	}
	if err := h.tester.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if calls.has("continue") {
		t.Fatal("continued with unresolved conflicts")
	}

	h.app.snapshot.OperationState = nil
	h.refresh()
	button, ok = h.tester.AccessByRole(ui.RoleButton, "Continue")
	if !ok || !button.Disabled {
		t.Fatalf("legacy merge conflict Continue: %+v, found=%v", button, ok)
	}
	if err := h.tester.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if calls.has("continue") {
		t.Fatal("legacy operation continued with unresolved conflicts")
	}

	h.app.snapshot.Operation = "rebase"
	h.app.snapshot.OperationState = &repository.OperationState{
		Type:    repository.OperationTypeRebase,
		Actions: []repository.OperationAction{repository.OperationActionContinue, repository.OperationActionAbort},
	}
	h.app.snapshot.Files = nil
	h.app.snapshotSeq++
	h.refresh()
	button, ok = h.tester.AccessByRole(ui.RoleButton, "Continue")
	if !ok || button.Disabled {
		t.Fatalf("resolved rebase Continue: %+v, found=%v", button, ok)
	}
}
