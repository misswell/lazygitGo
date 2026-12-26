package app

import "testing"

func TestProfessionalHistoryOriginalControlsRemainVisibleWithPreview(t *testing.T) {
	h, _ := historyHarness(t)
	h.waitFor(t, "commit details", func() bool {
		return len(h.app.commitFiles) > 0 && h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()
	for _, label := range []string{"Copy commit hash", "Cherry-pick this commit", "Create a branch here", "Compare commit with HEAD", "More commit actions", "Toggle whitespace-only diff changes", "Show whole file", "Switch layout (Left/Right)", "Switch layout (Top/Bottom)", "Toggle diff layout", "Toggle diff line wrapping", "Toggle moved-line notes", "Save diff", "Filter commits", "Collapse changed files"} {
		if item, ok := h.tester.AccessNamed(label); !ok || item.Offscreen || item.Bounds.W <= 0 {
			t.Fatalf("original control %q is not directly available: %q", label, h.texts())
		}
	}
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open file preview: %v", err)
	}
	h.waitFor(t, "file preview", func() bool {
		return h.app.historyFilter.filePreview.open && h.app.commitDiffPath == "one.txt" && !h.app.commitDiffLoading
	})
	h.refresh()
	for _, label := range []string{"Copy commit hash", "More commit actions", "Save diff", "Close file preview"} {
		if item, ok := h.tester.AccessNamed(label); !ok || item.Offscreen || item.Bounds.W <= 0 {
			t.Fatalf("control %q disappeared with preview open", label)
		}
	}
	if err := h.tester.Click("Switch layout (Top/Bottom)"); err != nil {
		t.Fatalf("switch history layout: %v", err)
	}
	h.refresh()
	if h.app.commitDetailsLayout != commitDetailsTopBottom || !h.app.historyFilter.filePreview.open || h.app.historyFilter.filePreview.file.Path != "one.txt" {
		t.Fatalf("layout switch lost the open preview: layout=%d preview=%+v", h.app.commitDetailsLayout, h.app.historyFilter.filePreview)
	}
}
