package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func useClassicConflictLayout(h *harness) {
	h.app.settings.ClassicLayout = true
	h.app.syncClassicLayout()
	h.refresh()
}

func clickConflictControl(t *testing.T, h *harness, action, trigger string) {
	t.Helper()
	if err := h.tester.Click(action); err == nil {
		h.refresh()
		return
	}
	info, found := h.tester.AccessNamed(trigger)
	if !found || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("conflict control %q is missing and its %q trigger is unavailable: %q", action, trigger, h.texts())
	}
	h.tester.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	h.tester.Frame()
	item, found := h.tester.AccessNamed(action)
	if !found || item.Bounds.W <= 0 || item.Bounds.H <= 0 {
		t.Fatalf("conflict control %q is not reachable from %q: %q", action, trigger, h.texts())
	}
	h.tester.ClickAt(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
	h.refresh()
}

func TestProfessionalConflictCompactKeepsGitOperationsReachable(t *testing.T) {
	const content = "a\n<<<<<<< HEAD\n1\n||||||| base\n0\n=======\n2\n>>>>>>> topic\nb\n<<<<<<< HEAD\n3\n=======\n4\n>>>>>>> topic\n"
	originalRead, originalWrite := readWorkingFile, writeWorkingFile
	t.Cleanup(func() {
		readWorkingFile, writeWorkingFile = originalRead, originalWrite
	})
	readWorkingFile = func(string) ([]byte, error) { return []byte(content), nil }
	writeWorkingFile = func(string, []byte) error { return nil }

	h, _ := changesTestApp(t, []repository.File{{
		Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true,
	}})
	if h.app.settings.ClassicLayout {
		t.Fatal("professional layout must be the default")
	}
	h.waitFor(t, "the professional conflict", func() bool {
		return !h.app.diffLoading && h.app.conflictState != nil
	})
	h.refresh()

	details, found := h.tester.Find("File details")
	if !found {
		t.Fatal("professional file details pane is missing")
	}
	for _, action := range []string{"Base", "Current", "Incoming", "Result", "Use current", "Use incoming", "Mark resolved"} {
		rect, ok := h.tester.Find(action)
		if !ok || rect.W <= 0 || rect.H <= 0 {
			t.Fatalf("professional compact conflict lost %q: %q", action, h.texts())
		}
		if rect.X < details.X-1 || rect.X+rect.W > details.X+details.W+1 {
			t.Fatalf("professional compact %q is outside its %+v-wide detail pane: %+v", action, details.W, rect)
		}
	}

	clickConflictControl(t, h, "Next conflict", "Hunk")
	if h.app.conflictState.selected != 1 || !slices.Contains(h.texts(), "2 / 2") {
		t.Fatalf("Next conflict did not advance in the compact toolbar: selected=%d texts=%q", h.app.conflictState.selected, h.texts())
	}
	clickConflictControl(t, h, "Previous conflict", "Hunk")
	if h.app.conflictState.selected != 0 || !slices.Contains(h.texts(), "1 / 2") {
		t.Fatalf("Previous conflict did not move back in the compact toolbar: selected=%d texts=%q", h.app.conflictState.selected, h.texts())
	}

	if err := h.tester.Click("Use current"); err != nil {
		t.Fatalf("Use current in the compact toolbar: %v", err)
	}
	h.refresh()
	clickConflictControl(t, h, "Reset", "More conflict actions")
	if h.app.confirm == nil || h.app.confirm.title != "Reset conflict" {
		t.Fatalf("Reset from the compact overflow did not ask: %#v", h.app.confirm)
	}
	h.app.cancelConfirm()
	h.refresh()
	before := h.app.conflictView.Buffer.String()
	if before == content {
		t.Fatalf("Use current did not change Result: %q", before)
	}

	if err := h.tester.Click("Incoming"); err != nil {
		t.Fatalf("read the immutable Incoming stage: %v", err)
	}
	h.refresh()
	if got := h.app.conflictView.Buffer.String(); got != before {
		t.Fatalf("reading Incoming changed Result to %q, want %q", got, before)
	}
	if err := h.tester.Click("Result"); err != nil {
		t.Fatalf("return to Result: %v", err)
	}
	h.refresh()
	if h.app.conflictView.ReadOnly {
		t.Fatal("Result is no longer editable after visiting a Git stage")
	}
}

func TestProfessionalMergeStatusDefaultsAutoCommitOff(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{
		{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true},
		{Path: "merged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	h.app.snapshot.Operation = "merge"
	h.app.snapshot.OperationState = &repository.OperationState{
		Type:    repository.OperationTypeMerge,
		Actions: []repository.OperationAction{repository.OperationActionContinue, repository.OperationActionAbort},
	}
	h.refresh()

	status, found := h.tester.Find("Merge status")
	if !found {
		t.Fatalf("the professional merge status strip is missing: %q", h.texts())
	}
	for _, text := range []string{"1 unresolved", "1 merged", "Auto-commit after resolving", "View conflicts", "Abort"} {
		if !slices.Contains(h.texts(), text) {
			t.Fatalf("professional merge status lost %q: %q", text, h.texts())
		}
	}
	if status.W <= 0 || status.H < 29 {
		t.Fatalf("professional merge status strip has no usable size: %+v", status)
	}
	check, found := h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving")
	if !found || check.Checked {
		t.Fatalf("auto-commit checkbox = %+v, found=%v; want unchecked", check, found)
	}
	if !check.Disabled {
		t.Fatalf("auto-commit checkbox is enabled before the merge commit checks are wired: %+v", check)
	}
	if check.Description != tr("Finish the merge with the commit button") {
		t.Fatalf("auto-commit tooltip = %q, want %q", check.Description, tr("Finish the merge with the commit button"))
	}
	_ = h.tester.Click("Auto-commit after resolving")
	h.refresh()
	if after, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving"); !ok || after.Checked {
		t.Fatalf("disabled auto-commit checkbox changed state: found=%v info=%+v", ok, after)
	}
	if calls.has("commit") {
		t.Fatalf("displaying the merge status committed without the user: %v", calls.all())
	}
}
