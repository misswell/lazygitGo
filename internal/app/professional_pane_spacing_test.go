package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalDiffToolbarSpacingKeepsDirectActions(t *testing.T) {
	f := newDiffEditFixture(t)
	edit, ok := f.tester.AccessNamed("Edit in diff")
	if !ok || edit.Offscreen {
		t.Fatal("diff editing action is not visible")
	}
	editor, ok := f.tester.AccessNamed("Open file in editor")
	if !ok || editor.Offscreen || editor.Bounds.X < edit.Bounds.X+edit.Bounds.W {
		t.Fatalf("editor action overlaps diff editing: edit=%+v editor=%+v", edit.Bounds, editor.Bounds)
	}
	save, ok := f.tester.AccessNamed("Save diff")
	if !ok || save.Offscreen {
		t.Fatal("save diff action is not visible")
	}
	menu, ok := f.tester.AccessNamed("File actions")
	if !ok || menu.Offscreen || menu.Bounds.X < save.Bounds.X+save.Bounds.W ||
		menu.Bounds.Y >= save.Bounds.Y+save.Bounds.H || save.Bounds.Y >= menu.Bounds.Y+menu.Bounds.H {
		t.Fatalf("file actions do not follow save on its row: save=%+v menu=%+v", save.Bounds, menu.Bounds)
	}
	before := f.app.diffWrap
	if err := f.tester.Click("Toggle diff line wrapping"); err != nil {
		t.Fatalf("toggle diff wrapping: %v", err)
	}
	f.refresh()
	if f.app.diffWrap == before {
		t.Fatal("the visible wrap action did not change the diff")
	}
}

func TestProfessionalHistoryPreviewSpacingAndActions(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open history file: %v", err)
	}
	h.waitFor(t, "history file preview", func() bool {
		return h.app.historyFilter.filePreview.open && h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()
	previous, ok := h.tester.AccessNamed("Previous diff hunk")
	if !ok || previous.Offscreen {
		t.Fatal("previous hunk control missing from preview")
	}
	next, ok := h.tester.AccessNamed("Next diff hunk")
	if !ok || next.Offscreen || next.Bounds.X < previous.Bounds.X+previous.Bounds.W {
		t.Fatalf("preview hunk controls overlap: previous=%+v next=%+v", previous.Bounds, next.Bounds)
	}
	for _, label := range []string{"Blame in a tab", "Find file histories", "Toggle diff layout", "Save diff", "Close file preview"} {
		if info, ok := h.tester.AccessNamed(label); !ok || info.Offscreen {
			t.Fatalf("preview action %q is not visible", label)
		}
	}
	if err := h.tester.Click("Close file preview"); err != nil {
		t.Fatalf("close file preview: %v", err)
	}
	h.refresh()
	if h.app.historyFilter.filePreview.open {
		t.Fatal("close action did not restore the history list")
	}
}

func TestProfessionalHistoryDetailToolbarFitsDraggedNarrowPane(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.tester.Resize(700, 800)
	h.app.historyFilter.paneSplitPercent = 70
	h.app.historyFilter.paneSplitReady = true
	h.refresh()
	for _, label := range []string{"History file type", "More history detail actions"} {
		info, ok := h.tester.AccessNamed(label)
		if !ok || info.Offscreen || info.Bounds.W <= 0 {
			t.Fatalf("narrow history toolbar control %q is unavailable", label)
		}
	}
	if err := h.tester.Click("More history detail actions"); err != nil {
		t.Fatalf("open narrow history options: %v", err)
	}
	h.requireMenuLabels(t, "Show branches", "Show file sizes", "Show files as tree", "Find a file", "Commit actions")
}

func TestProfessionalConflictStageControlsRemainUsableAtNarrowWidth(t *testing.T) {
	a := newApp(fakeOpener{})
	a.conflictState = newConflictState("file.txt", "<<<<<<< HEAD\nours\n=======\ntheirs\n>>>>>>> topic\n", 0)
	tt := ui.NewTester(a.professionalConflictToolbar, 487, 300)
	t.Cleanup(tt.Close)
	tt.Frame()
	finishFrames(tt)
	if err := tt.Click("Incoming"); err != nil {
		t.Fatalf("select incoming conflict stage: %v", err)
	}
	tt.Frame()
	if a.conflictStageTab != 2 {
		t.Fatalf("selected conflict stage = %d, want incoming", a.conflictStageTab)
	}
	for _, label := range []string{"Base", "Current", "Incoming", "Result"} {
		info, ok := tt.AccessNamed(label)
		if !ok || info.Offscreen || info.Bounds.W <= 0 {
			t.Fatalf("conflict stage %q is unavailable", label)
		}
	}
}
