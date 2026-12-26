package app

import (
	"strconv"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalConflictShellBannerAndNavigation(t *testing.T) {
	for _, size := range []struct{ width, height int }{{1864, 1050}, {760, 700}} {
		t.Run(strconv.Itoa(size.width), func(t *testing.T) {
			h, calls := changesTestAppIn(t, []repository.File{
				{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true},
				{Path: "merged.txt", Status: "M ", Staged: true, Tracked: true},
			}, size.width, size.height)
			h.app.snapshot.Operation = "merge"
			h.app.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge,
				Actions: []repository.OperationAction{repository.OperationActionAbort}}
			h.refresh()
			header, ok := h.tester.Find("Repository header")
			if !ok {
				t.Fatal("repository header missing")
			}
			banner, ok := h.tester.Find("Merge status")
			if !ok || banner.X > 1 || banner.W < float32(size.width)-2 || banner.H != 30 || banner.Y < header.Y+header.H-1 || banner.Y > header.Y+header.H+1 {
				t.Fatalf("banner %+v does not span below header %+v", banner, header)
			}
			rail, ok := h.tester.Find("Directory tree")
			if !ok || rail.Y < banner.Y+banner.H {
				t.Fatalf("rail not below banner: %+v", rail)
			}
			if err := h.tester.Click("View conflicts"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if h.app.selectedFile < 0 || h.app.selectedFile >= len(h.app.changeRows) || !h.app.changeRows[h.app.selectedFile].file.HasMergeConflicts {
				t.Fatal("View conflicts did not select the conflicted file")
			}
			if calls.has("stage:conflict.txt") {
				t.Fatal("viewing a conflict staged it")
			}
			if err := h.tester.Click("Abort"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if h.app.confirm == nil {
				t.Fatal("Abort did not request confirmation")
			}
			if err := h.tester.Click("Cancel"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if h.app.confirm != nil || !hasConflictedFiles(h.app.snapshot.Files) {
				t.Fatal("cancel changed the conflict")
			}
			if check, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving"); !ok || check.Checked || check.Offscreen || check.Bounds.W <= 0 || check.Bounds.H <= 0 {
				t.Fatalf("auto-commit should start unchecked: %+v", check)
			}
		})
	}
}

func TestProfessionalConflictDetailKeepsRoomWithAnOpenTree(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true}}, 1280, 800)
	h.app.toggleParityDirectory()
	h.refresh()
	for _, width := range []float32{720, 960, 1280, 720} {
		h.tester.Resize(width, 800)
		h.refresh()
		details, ok := h.tester.Find("File details")
		if !ok || details.W < 245 {
			t.Fatalf("at width %v, conflict detail pane is too narrow: %+v", width, details)
		}
		if !h.app.professionalWorkspace.treeOpen {
			t.Fatal("resize closed the user's tree")
		}
	}
}
