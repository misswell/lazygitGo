package app

import (
	"context"
	"testing"
)

type historySizeRequest struct {
	hash  string
	reply chan map[string]int64
}

type historySizeTestSession struct {
	fakeSession
	requests chan historySizeRequest
}

func (s historySizeTestSession) CommitFileSizes(_ context.Context, hash string, _ []string) (map[string]int64, error) {
	reply := make(chan map[string]int64, 1)
	s.requests <- historySizeRequest{hash: hash, reply: reply}
	return <-reply, nil
}

func TestProfessionalHistorySizeSwitchRejectsLateCommitResult(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	requests := make(chan historySizeRequest, 4)
	h.app.session = historySizeTestSession{fakeSession: base, requests: requests}
	h.openSection(t, sectionHistory)
	h.waitFor(t, "first commit files", func() bool {
		return h.app.commitFilesHash == base.snapshot.Commits[0].Hash && len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	h.refresh()
	if err := h.tester.Click("Show file sizes"); err != nil {
		t.Fatalf("enable sizes: %v", err)
	}
	h.waitFor(t, "first size read", func() bool { return len(requests) > 0 })
	first := <-requests
	if err := h.tester.Click("Initial commit"); err != nil {
		t.Fatalf("select second commit: %v", err)
	}
	h.waitFor(t, "second size read", func() bool { return len(requests) > 0 })
	second := <-requests
	if first.hash == second.hash {
		t.Fatalf("reads target same commit %q", first.hash)
	}
	second.reply <- map[string]int64{"one.txt": 23}
	h.waitFor(t, "second commit size", func() bool { return h.tester.HasText("23 B") })
	first.reply <- map[string]int64{"one.txt": 99}
	h.settle(t)
	h.refresh()
	if h.tester.HasText("99 B") || !h.tester.HasText("23 B") {
		t.Fatalf("late read replaced current size: %q", h.texts())
	}
}

func TestProfessionalHistoryFileTypeFilterInteraction(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.openSection(t, sectionHistory)
	h.waitFor(t, "commit files", func() bool { return len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading })
	h.refresh()
	if err := h.tester.Click("History file type"); err != nil {
		t.Fatalf("open file types: %v", err)
	}
	h.chooseMenuItem(t, "Files without extension")
	h.settle(t)
	h.refresh()
	if h.tester.HasText("one.txt") || h.tester.HasText("two.txt") {
		t.Fatalf("type filter did not hide txt files: %q", h.texts())
	}
	if err := h.tester.Click("History file type"); err != nil {
		t.Fatalf("reopen file types: %v", err)
	}
	h.chooseMenuItem(t, "All file types")
	h.settle(t)
	h.refresh()
	if !h.tester.HasText("one.txt") || !h.tester.HasText("two.txt") {
		t.Fatalf("clearing type filter did not restore files: %q", h.texts())
	}
}
