package app

import "testing"

func TestProfessionalHistoryDetailActionsOpenRealViews(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	commit := base.snapshot.Commits[0]
	h.openSection(t, sectionHistory)
	h.waitFor(t, "history details", func() bool {
		return !h.app.historyFilter.loading && h.app.commitFilesHash == commit.Hash &&
			len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	h.refresh()
	if err := h.tester.Click("Edit commit message"); err != nil {
		t.Fatalf("open message editor: %v", err)
	}
	h.waitFor(t, "commit message editor", func() bool {
		return h.app.showCommitRewordForm && !h.app.commitRewordLoading
	})
	if h.app.commitRewordCommit.Hash != commit.Hash {
		t.Fatalf("editor targets %q, want %q", h.app.commitRewordCommit.Hash, commit.Hash)
	}
	if err := h.tester.Click("Close the reword form"); err != nil {
		t.Fatalf("close message editor: %v", err)
	}
	h.refresh()
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("open file preview: %v", err)
	}
	h.waitFor(t, "file preview", func() bool {
		return h.app.historyFilter.filePreview.open && h.app.commitDiffPath == "one.txt" &&
			h.app.commitDiffState != nil && !h.app.commitDiffLoading
	})
	h.refresh()
	for _, label := range []string{"Previous diff hunk", "Next diff hunk", "Blame in a tab", "Find file histories"} {
		if _, ok := h.tester.AccessNamed(label); !ok {
			t.Fatalf("preview action %q missing: %q", label, h.texts())
		}
	}
	if err := h.tester.Click("Find file histories"); err != nil {
		t.Fatalf("open file history: %v", err)
	}
	h.waitFor(t, "file history", func() bool { return h.app.fileHistoryOpen })
	if h.app.fileHistoryPath != "one.txt" || h.app.fileHistoryOrigin.Hash != commit.Hash {
		t.Fatalf("file history targets %q at %q", h.app.fileHistoryPath, h.app.fileHistoryOrigin.Hash)
	}
}
