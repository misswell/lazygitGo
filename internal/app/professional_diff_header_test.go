package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui/editor"
)

func TestProfessionalDiffHeaderLayoutAndOptions(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	}, 1864, 1050)
	h.waitFor(t, "the side-by-side diff", func() bool {
		return h.app.diffState != nil && h.app.diffState.Layout == editor.DiffSplit
	})
	for _, label := range []string{"Toggle diff layout", "Previous diff hunk", "Next diff hunk", "File actions", "Blame", "File history", "More diff options"} {
		if _, ok := h.tester.Find(label); !ok {
			t.Fatalf("professional diff header missing %q: %q", label, h.texts())
		}
	}
	if err := h.tester.Click("Toggle diff layout"); err != nil {
		t.Fatalf("switch to unified diff: %v", err)
	}
	h.waitFor(t, "unified diff", func() bool { return !h.app.diffSplit })
	if err := h.tester.Click("Toggle diff layout"); err != nil {
		t.Fatalf("restore side-by-side diff: %v", err)
	}
	h.waitFor(t, "side-by-side diff", func() bool { return h.app.diffSplit })
	if err := h.tester.Click("More diff options"); err != nil {
		t.Fatalf("open diff options: %v", err)
	}
	h.refresh()
	if _, ok := h.tester.Find("Toggle whitespace-only diff changes"); !ok {
		t.Fatalf("more options did not expose whitespace toggle: %q", h.texts())
	}
	before := h.app.diffOptions.IgnoreWhitespace
	if err := h.tester.Click("Toggle whitespace-only diff changes"); err != nil {
		t.Fatalf("toggle whitespace: %v", err)
	}
	h.waitFor(t, "whitespace option", func() bool { return h.app.diffOptions.IgnoreWhitespace != before })
}

func TestProfessionalDiffHeaderReturnsAfterConflictSelection(t *testing.T) {
	h, calls := changesTestAppIn(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "conflict.txt", Status: "UU", Unstaged: true, HasMergeConflicts: true},
	}, 1864, 1050)
	if err := h.tester.Click("conflict.txt"); err != nil {
		t.Fatalf("select conflict: %v", err)
	}
	h.waitFor(t, "conflict controls", func() bool {
		change, ok := h.app.detailChange()
		_, visible := h.tester.Find("Conflict")
		return ok && change.file.Path == "conflict.txt" && visible
	})
	if err := h.tester.Click("work.txt"); err != nil {
		t.Fatalf("return to normal diff: %v", err)
	}
	h.waitFor(t, "professional diff options", func() bool {
		change, ok := h.app.detailChange()
		_, visible := h.tester.Find("More diff options")
		return ok && change.file.Path == "work.txt" && visible
	})
	if err := h.tester.Click("More diff options"); err != nil {
		t.Fatalf("open diff options after conflict: %v", err)
	}
	h.refresh()
	if _, ok := h.tester.Find("Toggle whitespace-only diff changes"); !ok {
		t.Fatal("diff options are missing after returning from a conflict")
	}
	if calls.has("stage:conflict.txt") || calls.has("stage:work.txt") {
		t.Fatal("selecting files changed the index")
	}
}
