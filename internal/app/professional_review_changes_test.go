package app

import (
	"slices"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalReviewPendingButtonsFollowSelectionAndCommit(t *testing.T) {
	for _, file := range parityPendingSnapshot().Files[:2] {
		t.Run(file.Path, func(t *testing.T) {
			h, calls, _ := parityPendingHarness(t, []repository.File{file})
			h.app.commitSummary = "Only the chosen file"
			h.refresh()
			check := func(pending bool) {
				t.Helper()
				for label, enabled := range map[string]bool{
					"Stage all changes": !pending, "Unstage all changes": pending, "Commit to main": pending,
				} {
					button, ok := h.tester.AccessByRole(ui.RoleButton, label)
					if !ok || button.Offscreen || button.Disabled == enabled {
						t.Fatalf("%s should be enabled=%v with pending=%v: %+v", label, enabled, pending, button)
					}
				}
				if parityExactChangeRowIndex(h.app.changeRows, file.Path, pending) < 0 ||
					parityExactChangeRowIndex(h.app.changeRows, file.Path, !pending) >= 0 {
					t.Fatalf("wrong side for %q: %+v", file.Path, h.app.changeRows)
				}
				if h.app.snapshot.Files[0] != file {
					t.Fatal("moving a pending file rewrote its Git status")
				}
				parityRequireNoGitStageCalls(t, calls)
			}
			check(false)
			for i, label := range []string{"Stage all changes", "Unstage all changes"} {
				if err := h.tester.Click(label); err != nil {
					t.Fatal(err)
				}
				h.refresh()
				check(i == 0)
			}
		})
	}
}

func TestProfessionalReviewPendingDiffUsesWorktree(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	parityChooseChangeRow(t, h, "example.go", true)
	row, ok := h.app.selectedChange()
	if !ok || !row.staged || h.app.professionalDiffUsesIndex(row.staged) {
		t.Fatalf("pending file must use worktree metadata: %+v", row)
	}
	h.app.professionalPendingEnterIndexMode()
	h.refresh()
	parityChooseChangeRow(t, h, "README.md", true)
	row, ok = h.app.selectedChange()
	if !ok || !h.app.professionalDiffUsesIndex(row.staged) {
		t.Fatalf("Git staged file lost index metadata: %+v", row)
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalReviewChangesSortAndLayout(t *testing.T) {
	files := []repository.File{
		{Path: "a/z.go", Status: " M", Unstaged: true, Tracked: true},
		{Path: "b/a.go", Status: " M", Unstaged: true, Tracked: true},
		{Path: "selected.txt", Status: "M ", Staged: true, Tracked: true},
	}
	h, calls := changesTestAppIn(t, slices.Clone(files), 1864, 1050)
	h.refresh()
	sort, ok := h.tester.Find("Sort changed files")
	flat, flatOK := h.tester.Find("Show files as a flat list")
	tree, treeOK := h.tester.Find("Show files as tree")
	toolbar, toolbarOK := h.tester.Find("Changes toolbar")
	// The activity rail also has a button named "Search files".
	field, searchOK := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	search := field.Bounds
	if !toolbarOK || !searchOK || field.Offscreen || search.W <= 0 || search.H <= 0 ||
		search.X < toolbar.X || search.X+search.W > toolbar.X+toolbar.W ||
		search.Y < toolbar.Y || search.Y+search.H > toolbar.Y+toolbar.H {
		t.Fatalf("expected visible search field inside Changes toolbar: field=%+v toolbar=%+v", field, toolbar)
	}
	if !ok || !flatOK || !treeOK || sort.X+sort.W > flat.X || flat.X+flat.W > tree.X || tree.X+tree.W > search.X {
		t.Fatalf("expected sort, modes, search in order: %+v %+v %+v %+v", sort, flat, tree, search)
	}
	if err := h.tester.Click("Show files as a flat list"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	parityChooseChangeRow(t, h, "a/z.go", false)
	checkSort := func(label, first string) {
		t.Helper()
		h.refresh()
		chosen, ok := h.app.selectedChange()
		if !ok || chosen.file.Path != "a/z.go" || chosen.staged || len(h.app.changesRows) != 2 ||
			h.app.changesRows[0].file.Path != first || len(h.app.stagedRows) != 1 ||
			h.app.stagedRows[0].file.Path != "selected.txt" || !slices.Equal(files, h.app.snapshot.Files) {
			t.Fatalf("sort %q changed the selection or sections: %+v %+v", label, chosen, h.app.changeRows)
		}
	}
	for _, step := range []struct{ label, first string }{{"File name", "b/a.go"}, {"Default order", "a/z.go"}} {
		if err := h.tester.Click("Sort changed files"); err != nil {
			t.Fatal(err)
		}
		h.chooseMenuItem(t, step.label)
		checkSort(step.label, step.first)
	}
	h.tester.Resize(800, 720)
	for range 4 {
		h.refresh()
	}
	// The compact repository header is shorter and the Changes toolbar
	// spans the page, so use its measured bounds after the resize.
	toolbar, toolbarOK = h.tester.Find("Changes toolbar")
	if !toolbarOK || toolbar.W <= 0 || toolbar.H <= 0 || toolbar.X+toolbar.W > 800 {
		t.Fatalf("missing or clipped compact Changes toolbar: %+v", toolbar)
	}
	var more ui.Rect
	for _, info := range h.tester.AccessAll() {
		r := info.Bounds
		if info.Name != "More actions" || info.Disabled || info.Offscreen || r.W <= 0 || r.H <= 0 ||
			r.X < toolbar.X || r.X+r.W > toolbar.X+toolbar.W || r.Y < toolbar.Y || r.Y+r.H > toolbar.Y+toolbar.H {
			continue
		}
		switch info.Role {
		case ui.RoleButton, ui.RoleMenuButton, ui.RolePopUpButton:
			more = r
		}
	}
	if more.W == 0 {
		t.Fatalf("no visible More actions button in Changes toolbar %+v", toolbar)
	}
	h.tester.ClickAt(ui.Point{X: more.X + more.W/2, Y: more.Y + more.H/2})
	h.tester.Frame()
	h.requireMenuLabels(t, "Sort changed files", "Sections and files", "Stash")
	if h.tester.SystemMenu() != nil {
		if err := h.tester.ChooseMenuItem("Sort changed files", "File name"); err != nil {
			t.Fatal(err)
		}
	} else {
		if !clickDrawnItem(h.tester, "Sort changed files") {
			t.Fatal("compact Changes menu did not open the sort submenu")
		}
		h.chooseMenuItem(t, "File name")
	}
	checkSort("compact File name", "b/a.go")
	parityRequireNoGitStageCalls(t, calls)
}

func TestProfessionalReviewConflictNavigationRevealsHiddenFile(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{
		{Path: "src/sub/conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true, Tracked: true},
		{Path: "merged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	a := h.app
	a.snapshot.Operation = "merge"
	a.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge}
	a.fileTreeMode, a.mergeExpanded = true, false
	a.fileSearch, a.fileStatusFilter = "merged.txt", changesStatusStaged
	a.setAllFileTreeDirectories(fileTreeMergeScope, []string{"src/sub/conflict.txt", "other/hidden"}, true)
	a.professionalChangesStashOpen, a.filePaneCollapsed = true, true
	h.refresh()
	if err := h.tester.Click("View conflicts"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	row, ok := a.selectedChange()
	if !ok || !row.merge || row.file.Path != "src/sub/conflict.txt" || a.filePaneCollapsed ||
		a.professionalChangesStashOpen || !a.mergeExpanded || !a.fileTreeCollapsed[fileTreeCollapseKey(fileTreeMergeScope, "other")] {
		t.Fatalf("View conflicts failed to reveal only the target: %+v", a.changeRows)
	}
	parityRequireNoGitStageCalls(t, calls)
}
