package app

import (
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// A commit list's title row puts the buttons a narrow pane has no room for in
// its "⋯" menu, instead of running past the pane's edge.
func TestCommitListHeaderPutsButtonsAwayWhenNarrow(t *testing.T) {
	for _, section := range []int{sectionHistory, sectionGraph} {
		t.Run(workspaceSectionIDs[section], func(t *testing.T) {
			h, _ := historyHarness(t)
			h.app.workspaceTab = section
			h.tester.Resize(1600, 900)
			for i := 0; i < 6; i++ {
				h.refresh()
			}
			if section == sectionHistory {
				// History's single toolbar keeps the view switch and batch
				// selection in its More menu at every width.
				openHistoryMoreActionsMenu(t, h.tester)
				drawnMenuItemAccess(t, h.tester, "Show graph")
				drawnMenuItemAccess(t, h.tester, "Select multiple commits")
				h.tester.Key(0, ui.KeyEscape)
				h.tester.Frame()

				h.tester.Resize(520, 900)
				for i := 0; i < 6; i++ {
					h.refresh()
				}
				if _, ok := h.tester.AccessNamed("Select multiple commits"); ok {
					t.Fatal("a narrow list still draws the selection button")
				}
				wantInPane(t, h, "More history actions")
				more, _ := h.tester.Find("More history actions")
				search, ok := h.tester.AccessNamed("Search commits")
				if !ok {
					t.Fatalf("the History toolbar has no search field inside the pane")
				}
				if more.Y > search.Bounds.Y+search.Bounds.H/2 ||
					more.Y+more.H < search.Bounds.Y+search.Bounds.H/2 {
					t.Fatalf("the History toolbar left its one line: search %+v, More %v", search.Bounds, more)
				}
				openHistoryMoreActionsMenu(t, h.tester)
				drawnMenuItemAccess(t, h.tester, "Show graph")
				h.chooseMenuItem(t, "Select multiple commits")
				if !h.app.commitSelecting() {
					t.Fatal("the menu entry did not start selecting commits")
				}
				return
			}
			if _, ok := h.tester.AccessNamed("Select multiple commits"); !ok {
				t.Fatal("a wide list lost its selection button")
			}
			h.tester.Resize(520, 900)
			for i := 0; i < 6; i++ {
				h.refresh()
			}
			if _, ok := h.tester.AccessNamed("Select multiple commits"); ok {
				t.Fatal("a narrow list still draws the selection button")
			}
			more := listMoreActions(t, h)
			// The mode switch and the buttons stay on one line.
			title, _ := h.tester.Find("Show graph")
			if more.Y > title.Y+title.H/2 || more.Y+more.H < title.Y+title.H/2 {
				t.Fatalf("the buttons left the title's line: switch %v, More %v", title, more)
			}
			h.tester.ClickAt(ui.Point{X: more.X + more.W/2, Y: more.Y + more.H/2})
			h.tester.Frame()
			h.chooseMenuItem(t, "Select multiple commits")
			if !h.app.commitSelecting() {
				t.Fatal("the menu entry did not start selecting commits")
			}
		})
	}
}

// While files are being chosen, the Changes header carries the batch menu and
// leaves out the stage-all and discard-all icons it duplicates, so the row
// stays inside its bar.
func TestChangesHeaderInSelectionModeKeepsToTheBatchMenu(t *testing.T) {
	h, _ := historyHarness(t)
	h.app.workspaceTab = sectionChanges
	for i := 0; i < 4; i++ {
		h.refresh()
	}
	if _, ok := h.tester.AccessNamed("Stage all changes"); !ok {
		t.Fatal("the Changes header lost its stage-all icon outside selection mode")
	}
	h.app.changesBatch.mode = true
	for i := 0; i < 4; i++ {
		h.refresh()
	}
	if _, ok := h.tester.AccessNamed("Stage all changes"); ok {
		t.Fatal("the stage-all icon still crowds the header in selection mode")
	}
	if _, ok := h.tester.AccessNamed("Batch actions"); !ok {
		t.Fatal("the batch menu is missing in selection mode")
	}
}

// In batch mode a click anywhere on a changed file's row checks it, and the
// checkbox itself still toggles it once.
func TestChangesRowClickTogglesInSelectionMode(t *testing.T) {
	h, _ := historyHarness(t)
	h.app.workspaceTab = sectionChanges
	// The fixture's file is staged, so it is the staged section's to check.
	h.app.stagedBatch.mode = true
	for i := 0; i < 6; i++ {
		h.refresh()
	}
	files := h.app.snapshot.Files
	if len(files) == 0 {
		t.Skip("the fixture has no changed files")
	}
	path := files[0].Path
	name := displayPathFor(h.app.fileTreeMode, path)
	if err := h.tester.Click(name); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !h.app.stagedBatch.paths[path] {
		t.Fatalf("clicking the row of %s did not check it: %v", path, h.app.stagedBatch.paths)
	}
	if err := h.tester.Click(name); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if h.app.stagedBatch.paths[path] {
		t.Fatal("clicking the row again did not uncheck it")
	}
}

// A right-click on a changed file chooses its row, so the highlight names the
// file the menu acts on.
func TestChangesRightClickChoosesTheRow(t *testing.T) {
	h, _ := historyHarness(t)
	h.app.snapshot.Files = []repository.File{
		{Path: "alpha.txt", Status: " M", Tracked: true, Unstaged: true},
		{Path: "beta.txt", Status: " M", Tracked: true, Unstaged: true},
	}
	h.app.fileTreeMode = false
	h.app.workspaceTab = sectionChanges
	for i := 0; i < 8; i++ {
		h.refresh()
	}
	h.rightClick(t, "beta.txt")
	h.refresh()
	got := h.app.selectedFile
	if got < 0 || got >= len(h.app.changeRows) || h.app.changeRows[got].file.Path != "beta.txt" {
		t.Fatalf("a right-click on beta.txt left %d chosen", got)
	}
}

// wantInPane fails unless the button is drawn whole inside the window.
func wantInPane(t *testing.T, h *harness, label string) {
	t.Helper()
	h.tester.Advance(time.Second)
	r, ok := h.tester.Find(label)
	if !ok || r.W <= 0 || r.X+r.W > 520 {
		t.Fatalf("%q is not on screen: %v %v", label, ok, r)
	}
}

// listMoreActions finds the list pane's More actions button rather than the
// repository header's same-named button above it in the professional shell.
func listMoreActions(t *testing.T, h *harness) ui.Rect {
	t.Helper()
	h.tester.Advance(time.Second)
	var best ui.Rect
	found := false
	for _, info := range h.tester.AccessAll() {
		if info.Name != "More actions" || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			continue
		}
		if info.Bounds.Y < professionalHeaderHeight {
			continue
		}
		if !found || info.Bounds.X < best.X {
			best, found = info.Bounds, true
		}
	}
	if !found || best.X < 0 || best.X+best.W > 520 {
		t.Fatalf("the list pane has no More actions button inside the window: %+v", best)
	}
	return best
}

// The Branches title row does the same.
func TestBranchListHeaderPutsButtonsAwayWhenNarrow(t *testing.T) {
	h, _ := historyHarness(t)
	useClassicRegressionLayout(t, h.app)
	h.app.workspaceTab = sectionBranches
	h.tester.Resize(1600, 900)
	for i := 0; i < 6; i++ {
		h.refresh()
	}
	if _, ok := h.tester.AccessNamed("Select multiple branches"); !ok {
		t.Fatal("a wide list lost its selection button")
	}
	h.tester.Resize(520, 900)
	for i := 0; i < 6; i++ {
		h.refresh()
	}
	wantInPane(t, h, "More actions")
	if err := h.tester.Click("More actions"); err != nil {
		t.Fatal(err)
	}
	h.tester.Frame()
	h.chooseMenuItem(t, "Select multiple branches")
	if !h.app.branchSelectionMode {
		t.Fatal("the menu entry did not start selecting branches")
	}
}
