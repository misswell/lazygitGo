package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The m key turns the whole selecting mode on and off, and the mode (unlike
// the picked lines) outlives a change of file.
func TestSelectingModeKeyAndFileChange(t *testing.T) {
	h, _ := changesTestApp(t, unstagedTrackedFile())
	h.waitFor(t, "the diff", func() bool { return h.app.diffState != nil && h.app.diffPatch != "" })
	focusDiff := func() {
		t.Helper()
		row, ok := h.tester.AccessByRole(ui.RoleListItem, "changed.txt")
		if !ok || row.Offscreen || row.Bounds.W <= 0 || row.Bounds.H <= 0 {
			t.Fatalf("the Changes list has no reachable changed.txt row: %+v", row)
		}
		h.tester.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
		h.refresh()
		h.tester.Key(0, ui.KeyEnter)
		h.refresh()
		if !h.tester.Focused("Diff") {
			t.Fatal("Enter on the Changes list did not focus the diff")
		}
	}
	focusDiff()
	h.tester.Key(0, ui.KeyM)
	h.refresh()
	if !h.app.hunkMode || !h.app.lineSelectMode {
		t.Fatalf("m did not turn selecting on: hunk=%v lines=%v", h.app.hunkMode, h.app.lineSelectMode)
	}
	h.app.resetFileDiff()
	if !h.app.hunkMode || h.app.lineSelectMode {
		t.Fatalf("a new diff should keep hunk mode but drop line picking: hunk=%v lines=%v", h.app.hunkMode, h.app.lineSelectMode)
	}
	h.refresh()
	h.waitFor(t, "the diff again", func() bool { return h.app.diffState != nil && h.app.diffPatch != "" })
	h.refresh()
	focusDiff()
	h.tester.Key(0, ui.KeyM)
	h.refresh()
	if h.app.hunkMode {
		t.Fatal("m did not turn selecting off")
	}
}
