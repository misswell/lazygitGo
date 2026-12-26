package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalReviewHistoryQuickFiltersAt490(t *testing.T) {
	a := newApp(fakeOpener{})
	a.snapshot.Branch = "main"
	a.historyFilter.applied.Branch = "main"
	a.historyFilter.draft = a.historyFilter.applied
	tt := ui.NewTester(a.professionalHistoryQuickBar, 490, 120)
	t.Cleanup(tt.Close)
	for _, width := range []float32{490, 320, 490} {
		tt.Resize(width, 120)
		for range 4 {
			tt.Frame()
		}
		for _, label := range []string{"User", "Date", "More history actions"} {
			info, ok := tt.AccessNamed(tr(label))
			want := width == 490 || label == "More history actions"
			if ok != want || ok && (info.Disabled || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.X+info.Bounds.W > width+0.5) {
				t.Fatalf("%q at %.0f DIP: found=%v, want=%v, control=%+v", label, width, ok, want, info)
			}
		}
	}
}

func TestProfessionalReviewHistoryGlobMatchesEachRenamePath(t *testing.T) {
	files := []repository.CommitFile{
		{Path: "docs/README"},
		{Path: "app/新.GO"},
		{Path: "lib/new.go", PreviousPath: "old/code.txt"},
		{Path: "other/current.txt", PreviousPath: "lib/old.go"},
	}
	for _, test := range []struct {
		query, fileType string
		want            int
	}{
		{"*.go", "", 3},
		{"*.go", ".go", 2},
		{"app/?.go", ".go", 1},
		{"old/*.txt", ".go", 1},
		{"lib/new*code.txt", "", 0},
		{"*readme", "<none>", 1},
	} {
		if got := historyMatchingFileCount(files, test.query, test.fileType); got != test.want {
			t.Fatalf("glob %q, type %q: got %d matches, want %d", test.query, test.fileType, got, test.want)
		}
	}
	for _, tree := range []bool{false, true} {
		a := newApp(fakeOpener{})
		a.fileTreeMode = tree
		state := a.historyPaneDetailViewState()
		a.commitFiles = files
		a.commitFileRows = a.syncHistoryCommitFileRows(state, files)
		a.selectedCommitFile = 0
		a.historyFilter.fileSearchOpen = true
		a.historyFilter.fileSearchQuery = "OLD/*.TXT"
		for _, fileType := range []string{"", ".go"} {
			a.commitFileRows = a.syncProfessionalHistoryFileRows(state, files, fileType)
			row := a.selectedCommitFileRow
			if row < 0 || row >= len(a.commitFileRows) || a.commitFileRows[row].source != 2 || a.selectedCommitFile != 2 {
				t.Fatalf("tree=%v type=%q: selection=%d row=%d files=%+v", tree, fileType, a.selectedCommitFile, row, a.commitFileRows)
			}
		}
	}
}

func TestProfessionalReviewHistoryFilteredPreviewTargetsSecondFile(t *testing.T) {
	h, _ := historyHarness(t)
	h.waitFor(t, "commit files", func() bool {
		return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	if err := h.tester.Click("Find a file"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.tester.Type("*wo.txt")
	h.waitFor(t, "filtered selection", func() bool {
		return len(h.app.commitFileRows) == 1 && h.app.selectedCommitFile == 1 && h.app.commitDiffPath == "two.txt"
	})
	if err := h.tester.Click("two.txt"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "filtered preview", func() bool {
		preview := h.app.historyFilter.filePreview
		return preview.open && preview.file.Path == "two.txt" && h.app.commitDiffPath == "two.txt" &&
			h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	if err := h.tester.Click("Close file preview"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if h.app.historyFilter.filePreview.open || h.app.historyFilter.fileSearchQuery != "*wo.txt" ||
		len(h.app.commitFileRows) != 1 || h.app.commitFileRows[0].source != 1 || h.app.selectedCommitFile != 1 {
		t.Fatalf("closing preview lost the filter or source: %+v", h.app.commitFileRows)
	}
}
