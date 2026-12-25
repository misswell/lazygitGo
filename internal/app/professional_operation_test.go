package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func professionalMergeSnapshot(files []repository.File) repository.Snapshot {
	snapshot := parityPendingSnapshot()
	snapshot.Operation = "merge"
	snapshot.OperationState = &repository.OperationState{
		Type:         repository.OperationTypeMerge,
		IncomingSHA:  "incoming",
		MergeMessage: "Merge branch 'side'\n",
	}
	snapshot.Files = files
	return snapshot
}

func parityPendingHarnessWithSnapshot(t *testing.T, snapshot repository.Snapshot) (*harness, *callRecorder, *parityPendingSession) {
	t.Helper()
	h, calls, session := parityPendingHarness(t, snapshot.Files)
	h.app.snapshot = snapshot
	session.snapshot = snapshot
	h.refresh()
	return h, calls, session
}

func TestProfessionalPendingDefersMergeToGitIndex(t *testing.T) {
	t.Run("MERGE_HEAD without conflicts commits through Git index", func(t *testing.T) {
		files := []repository.File{
			{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
			{Path: "docs/guide/example.txt", Status: "A ", Staged: true, Tracked: true, Added: true},
		}
		h, calls, session := parityPendingHarnessWithSnapshot(t, professionalMergeSnapshot(files))
		if h.app.professionalPendingAvailable() || h.app.professionalPendingIndependent() || h.app.professionalPendingIndexMode() {
			t.Fatal("merge state kept independent pending mode")
		}
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("merge state had pending paths: %v", h.app.professionalPendingPaths())
		}
		if !h.app.mergeInProgress() || h.app.commitBlockedByOperation() {
			t.Fatalf("merge state = mergeInProgress:%v blocked:%v", h.app.mergeInProgress(), h.app.commitBlockedByOperation())
		}
		h.app.commitSummary = "Finish merge"
		if h.app.professionalPendingCanCommit() {
			t.Fatal("merge state enabled independent pending commit")
		}
		if !h.app.professionalCanCommit() {
			t.Fatal("merge commit button stayed disabled with staged files and no conflicts")
		}
		h.app.submitProfessionalCommit()
		h.waitFor(t, "merge commit through Git index", func() bool {
			return calls.has("commit:Finish merge") && !h.app.actionBusy && !h.app.commitChecking
		})
		if got := len(session.recordedRequests()); got != 0 {
			t.Fatalf("merge commit used selected commit %d times", got)
		}
	})

	t.Run("unresolved conflict keeps commit disabled", func(t *testing.T) {
		files := []repository.File{
			{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
			{Path: "docs/guide/example.txt", Status: "A ", Staged: true, Tracked: true, Added: true},
			{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
		}
		h, calls, session := parityPendingHarnessWithSnapshot(t, professionalMergeSnapshot(files))
		if h.app.professionalPendingAvailable() || h.app.professionalPendingIndependent() || h.app.professionalPendingIndexMode() {
			t.Fatal("conflicted merge kept independent pending mode")
		}
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("conflicted merge had pending paths: %v", h.app.professionalPendingPaths())
		}
		h.app.commitSummary = "Finish merge"
		if h.app.professionalPendingCanCommit() || h.app.professionalCanCommit() {
			t.Fatal("unresolved conflict enabled commit")
		}
		if _, blocker := h.app.professionalPendingCommitRequest(false, false); blocker == "" {
			t.Fatal("unresolved conflict allowed independent pending commit request")
		}
		h.app.submitProfessionalCommit()
		if len(session.recordedRequests()) != 0 || calls.has("commit:Finish merge") {
			t.Fatal("unresolved conflict reached commit")
		}
	})

	t.Run("ordinary repository keeps independent pending", func(t *testing.T) {
		h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
		if !h.app.professionalPendingAvailable() || !h.app.professionalPendingIndependent() {
			t.Fatal("ordinary repository lost independent pending mode")
		}
		if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
			t.Fatalf("select example.go: %v", err)
		}
		h.refresh()
		h.app.commitSummary = "ship selected"
		if !h.app.professionalCanCommit() {
			t.Fatal("ordinary selected commit stayed disabled")
		}
		h.app.submitProfessionalCommit()
		h.waitFor(t, "ordinary selected commit", func() bool {
			return len(session.recordedRequests()) == 1 && !h.app.actionBusy && !h.app.commitChecking
		})
		if calls.has("commit:ship selected") {
			t.Fatal("ordinary selected commit used the Git index path")
		}
		if got := session.recordedRequests()[0].Paths; len(got) != 1 || got[0] != "example.go" {
			t.Fatalf("selected commit paths = %v", got)
		}
	})
}
