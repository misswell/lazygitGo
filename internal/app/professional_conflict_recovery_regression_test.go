package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalConflictBannerKeepsRecoveryAndDisabledContinue(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true}})
	h.app.snapshot.Operation = "merge"
	h.app.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, Actions: []repository.OperationAction{repository.OperationActionContinue, repository.OperationActionAbort}}
	record := repository.FileRecoveryRecord{OperationID: "saved", Path: "conflict.txt", Status: repository.FileRecoveryReady}
	record.Initial.Index.Stage2.Present = true
	h.app.snapshot.FileRecoveries = []repository.FileRecoveryRecord{record}
	h.refresh()
	if !h.tester.HasText("MERGE") {
		t.Fatalf("missing operation type: %q", h.texts())
	}
	button, ok := h.tester.AccessByRole(ui.RoleButton, "Continue")
	if !ok || !button.Disabled {
		t.Fatalf("unresolved Continue: %+v, found=%v", button, ok)
	}
	if err := h.tester.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if calls.has("continue") {
		t.Fatal("continued with an unresolved conflict")
	}
	if err := h.tester.Click("Conflict recovery"); err != nil {
		t.Fatalf("open recovery: %v", err)
	}
	h.refresh()
	if !h.app.showRecoveryModal {
		t.Fatal("recovery panel did not open")
	}
}
