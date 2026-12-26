package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestClassicBranchSelectionPreservesFastForwardAndForceConfirmation(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	useClassicRegressionLayout(t, h.app)
	h.openSection(t, sectionBranches)
	if err := h.tester.Click("feature"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if calls.has("checkout:feature") {
		t.Fatal("classic selection checked out the branch")
	}
	h.tester.Key(0, ui.KeyF)
	h.refresh()
	if h.app.confirm == nil {
		t.Fatal("fast-forward confirmation is missing")
	}
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("feature"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.tester.Key(ui.Shift, ui.KeyF)
	h.refresh()
	if h.app.confirm == nil || !h.app.confirm.destructive {
		t.Fatal("force checkout confirmation is missing")
	}
	if calls.has("fast-forward:feature") || calls.has("force-checkout:feature") {
		t.Fatal("branch action ran without confirmation")
	}
}
