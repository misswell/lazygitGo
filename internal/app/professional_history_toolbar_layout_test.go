package app

import "testing"

func TestProfessionalHistoryDetailToolbarSharesOneRow(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.refresh()
	var firstY float32
	for i, label := range []string{"History file type", "Show branches", "Show file sizes", "Show files as tree", "Find a file", "More history detail actions"} {
		item, ok := h.tester.AccessNamed(label)
		if !ok || item.Offscreen || item.Bounds.W <= 0 {
			t.Fatalf("missing toolbar control %q: %q", label, h.texts())
		}
		center := item.Bounds.Y + item.Bounds.H/2
		if i == 0 {
			firstY = center
		} else if center < firstY-3 || center > firstY+3 {
			t.Fatalf("%q is on a different toolbar row", label)
		}
	}
	edit, ok := h.tester.AccessNamed("Edit commit message")
	if !ok || edit.Bounds.W <= 0 || edit.Bounds.W > 48 {
		t.Fatalf("message edit action should be a compact icon: %+v", edit)
	}
}

func TestProfessionalHistoryNarrowDetailKeepsActionsInMore(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.tester.Resize(700, 800)
	h.app.historyFilter.paneSplitPercent = 70
	h.app.historyFilter.paneSplitReady = true
	h.refresh()
	if err := h.tester.Click("More history detail actions"); err != nil {
		t.Fatalf("open narrow detail menu: %v", err)
	}
	h.requireMenuLabels(t, "Show branches", "Show file sizes", "Show files as tree", "Find a file", "Commit actions")
}

func TestProfessionalHistoryFileModesRemainAvailable(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.refresh()
	for _, step := range []struct {
		label string
		tree  bool
	}{
		{"Show files as tree", true},
		{"Show files as a flat list", false},
		{"Show files as tree", true},
	} {
		if err := h.tester.Click(step.label); err != nil {
			t.Fatalf("click %q: %v", step.label, err)
		}
		h.refresh()
		if h.app.fileTreeMode != step.tree {
			t.Fatalf("%q selected tree=%v, want %v", step.label, h.app.fileTreeMode, step.tree)
		}
		for _, label := range []string{"Show files as a flat list", "Show files as tree"} {
			if _, ok := h.tester.AccessNamed(label); !ok {
				t.Fatalf("mode %q disappeared after choosing %q", label, step.label)
			}
		}
	}
}
