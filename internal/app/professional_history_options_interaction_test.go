package app

import (
	"context"
	"slices"
	"testing"
)

type historySizeRequest struct {
	hash  string
	paths []string
	reply chan map[string]int64
}

type historySizeTestSession struct {
	fakeSession
	publish func(historySizeRequest)
	done    <-chan struct{}
}

func (s historySizeTestSession) CommitFileSizes(_ context.Context, hash string, paths []string) (map[string]int64, error) {
	reply := make(chan map[string]int64, 1)
	s.publish(historySizeRequest{hash: hash, paths: slices.Clone(paths), reply: reply})
	// Deliberately outlive commit cancellation to exercise the stale-result guard.
	select {
	case sizes := <-reply:
		return sizes, nil
	case <-s.done:
		return nil, context.Canceled
	}
}

func TestProfessionalHistorySizeSwitchRejectsLateCommitResult(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	base := h.app.session.(fakeSession)
	// waitFor pumps UI updates. Queue each request there so even coalesced
	// wakeups deliver every read, without racing the worker for a channel.
	var requests []historySizeRequest
	h.app.session = &historySizeTestSession{
		fakeSession: base, done: t.Context().Done(),
		publish: func(req historySizeRequest) {
			h.updates.update(func() { requests = append(requests, req) })
		},
	}
	read := func(index int) historySizeRequest {
		t.Helper()
		h.refresh()
		hash := base.snapshot.Commits[index].Hash
		h.waitFor(t, "size read for "+hash, func() bool { return len(requests) > index })
		req := requests[index]
		if req.hash != hash || !slices.Equal(req.paths, []string{"one.txt", "two.txt"}) {
			t.Fatalf("size read %d: got %q %v, want both files of %q", index, req.hash, req.paths, hash)
		}
		return req
	}
	h.openSection(t, sectionHistory)
	h.waitFor(t, "first commit files", func() bool {
		return h.app.commitFilesHash == base.snapshot.Commits[0].Hash && len(h.app.commitFiles) == 2 && !h.app.commitFilesLoading
	})
	h.refresh()
	if err := h.tester.Click("Show file sizes"); err != nil {
		t.Fatalf("enable sizes: %v", err)
	}
	first := read(0)
	if err := h.tester.Click("Initial commit"); err != nil {
		t.Fatalf("select second commit: %v", err)
	}
	second := read(1)
	if first.hash == second.hash {
		t.Fatalf("reads target same commit %q", first.hash)
	}
	second.reply <- map[string]int64{"one.txt": 23}
	h.waitFor(t, "second commit size", func() bool { return h.tester.HasText("23 B") })
	h.settle(t)
	first.reply <- map[string]int64{"one.txt": 99}
	h.updates.waitForPending(t, 1)
	h.refresh()
	if len(requests) != 2 {
		t.Fatalf("expected one size read per commit, got %d", len(requests))
	}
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
