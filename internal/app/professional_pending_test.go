package app

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/hooks"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

type parityPendingSession struct {
	fakeSession
	supported bool
	commitErr error
	risks     []repository.CommitRisk
	riskErr   error

	mu           sync.Mutex
	requests     []repository.SelectedCommitRequest
	riskPaths    [][]string
	workingDiffs []string
}

func (s *parityPendingSession) SelectedCommitSupported() bool { return s.supported }

func (s *parityPendingSession) CommitSelected(_ context.Context, request repository.SelectedCommitRequest) (repository.SelectedCommitResult, error) {
	s.mu.Lock()
	s.requests = append(s.requests, request)
	s.mu.Unlock()
	if s.commitErr != nil {
		return repository.SelectedCommitResult{}, s.commitErr
	}
	return repository.SelectedCommitResult{Hash: "d4d4d4d4", Paths: append([]string(nil), request.Paths...)}, nil
}

func (s *parityPendingSession) SelectedCommitRisks(_ context.Context, paths []string) ([]repository.CommitRisk, error) {
	s.mu.Lock()
	s.riskPaths = append(s.riskPaths, append([]string(nil), paths...))
	risks := append([]repository.CommitRisk(nil), s.risks...)
	s.mu.Unlock()
	return risks, s.riskErr
}

func (s *parityPendingSession) WorkingTreeDiff(_ context.Context, file repository.File, _ repository.DiffOptions) (repository.Diff, error) {
	s.mu.Lock()
	s.workingDiffs = append(s.workingDiffs, file.Path)
	s.mu.Unlock()
	patch := "diff --git a/" + file.Path + " b/" + file.Path + "\n" +
		"--- a/" + file.Path + "\n+++ b/" + file.Path + "\n@@ -1 +1 @@\n-old\n+new\n"
	return repository.Diff{Patch: patch, Kind: "WorkingTree"}, nil
}

func (s *parityPendingSession) recordedRequests() []repository.SelectedCommitRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]repository.SelectedCommitRequest(nil), s.requests...)
}

func (s *parityPendingSession) recordedRiskPaths() [][]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([][]string, len(s.riskPaths))
	for i, paths := range s.riskPaths {
		out[i] = append([]string(nil), paths...)
	}
	return out
}

func (s *parityPendingSession) recordedWorkingDiffs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.workingDiffs...)
}

func parityPendingSnapshot() repository.Snapshot {
	return repository.Snapshot{
		Root:     "/work/project",
		Branch:   "main",
		HeadHash: "c1c1c1c1",
		Files: []repository.File{
			{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
			{Path: "example.go", Status: " M", Unstaged: true, Tracked: true},
			{Path: "notes.txt", Status: "??", Unstaged: true},
			{Path: "selected.txt", Status: " M", Unstaged: true, Tracked: true},
		},
		Branches: []repository.Branch{
			{Name: "main", DisplayName: "main", Head: true},
		},
		Commits: []repository.Commit{
			{Hash: "c1c1c1c1", ShortHash: "c1c1c1c", Subject: "Initial commit"},
		},
	}
}

func parityPendingHarness(t *testing.T, files []repository.File) (*harness, *callRecorder, *parityPendingSession) {
	t.Helper()
	calls := &callRecorder{}
	snapshot := parityPendingSnapshot()
	snapshot.Files = files
	a := newApp(fakeOpener{result: openResult{snapshot: snapshot}, calls: calls})
	a.workspaceTab = sectionChanges
	a.settings.ConflictResolverOff = true
	h := &harness{app: a, updates: newUpdates()}
	h.tester = ui.NewTester(a.view, 1280, 800)
	t.Cleanup(h.tester.Close)
	a.update = h.updates.update
	a.path = snapshot.Root
	h.open(t)
	base, ok := a.session.(fakeSession)
	if !ok {
		t.Fatalf("fixture session has type %T, want fakeSession", a.session)
	}
	session := &parityPendingSession{fakeSession: base, supported: true}
	a.session = session
	h.refresh()
	return h, calls, session
}

func paritySectionCounts(rows []changeRow) (pending, changes int) {
	for _, row := range rows {
		if !row.isHeader() || row.merge {
			continue
		}
		if row.staged {
			pending = row.count
		} else {
			changes = row.count
		}
	}
	return pending, changes
}

func parityRequireNoGitStageCalls(t *testing.T, calls *callRecorder) {
	t.Helper()
	for _, call := range calls.all() {
		if call == "stage-all" || call == "unstage-all" ||
			strings.HasPrefix(call, "stage:") || strings.HasPrefix(call, "unstage:") ||
			strings.HasPrefix(call, "stage-files:") || strings.HasPrefix(call, "unstage-files:") {
			t.Fatalf("independent pending selection touched the Git index: %q", call)
		}
	}
}

// parityExactChangeRowIndex finds a row on the requested side only.
// changeRowIndex deliberately falls back to the other side, which is useful
// for selecting a file but hides whether a Git-staged file leaked into the
// independent pending section.
func parityExactChangeRowIndex(rows []changeRow, path string, staged bool) int {
	for i, row := range rows {
		if row.isFile() && row.file.Path == path && row.staged == staged {
			return i
		}
	}
	return -1
}

func parityChooseChangeRow(t *testing.T, h *harness, path string, staged bool) {
	t.Helper()
	index := parityExactChangeRowIndex(h.app.changeRows, path, staged)
	if index < 0 {
		t.Fatalf("%s is not on the staged=%v side: %+v", path, staged, h.app.changeRows)
	}
	h.app.selectedFile = index
	h.refresh()
}

func parityCountCalls(calls *callRecorder, want string) int {
	count := 0
	for _, call := range calls.all() {
		if call == want {
			count++
		}
	}
	return count
}

func TestParityIndependentPendingLayoutAndDoubleClick(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	h.refresh()
	if !h.app.professionalPendingAvailable() || !h.app.professionalPendingIndependent() {
		t.Fatal("local Git repository did not start in independent pending mode")
	}
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths = %v, want empty", h.app.professionalPendingPaths())
	}
	if parityExactChangeRowIndex(h.app.changeRows, "README.md", true) >= 0 {
		t.Fatal("Git-staged README appeared in pending before the user selected it")
	}
	if parityExactChangeRowIndex(h.app.changeRows, "README.md", false) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "example.go", false) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "notes.txt", false) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "selected.txt", false) < 0 {
		t.Fatalf("initial independent rows = %+v", h.app.changeRows)
	}
	if pending, changes := paritySectionCounts(h.app.changeRows); pending != 0 || changes != 4 {
		t.Fatalf("initial counts pending=%d changes=%d, want 0 and 4", pending, changes)
	}
	body, ok := h.tester.Find("Changes sections")
	if !ok {
		t.Fatal("changes sections body is missing")
	}
	readme, ok := h.tester.Find("README.md")
	if !ok {
		t.Fatal("README.md row is missing")
	}
	example, ok := h.tester.Find("example.go")
	if !ok {
		t.Fatal("example.go row is missing")
	}
	if readme.Y < body.Y || readme.Y+readme.H > body.Y+body.H || example.Y < body.Y || example.Y+example.H > body.Y+body.H {
		t.Fatalf("rows outside changes body: body=%+v README=%+v example=%+v", body, readme, example)
	}

	doubleClickAt(t, h.tester, "example.go")
	h.refresh()
	if got := h.app.professionalPendingPaths(); len(got) != 1 || got[0] != "example.go" {
		t.Fatalf("pending paths after double click = %v, want [example.go]", got)
	}
	if parityExactChangeRowIndex(h.app.changeRows, "example.go", true) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "example.go", false) >= 0 {
		t.Fatalf("example.go did not move to pending: %+v", h.app.changeRows)
	}
	if parityExactChangeRowIndex(h.app.changeRows, "README.md", false) < 0 {
		t.Fatal("README.md moved out of Changes even though it was only staged in Git")
	}
	if pending, changes := paritySectionCounts(h.app.changeRows); pending != 1 || changes != 3 {
		t.Fatalf("counts after move pending=%d changes=%d, want 1 and 3", pending, changes)
	}
	readmeAfter, ok := h.tester.Find("README.md")
	if !ok {
		t.Fatal("README.md row disappeared after moving example.go")
	}
	exampleAfter, ok := h.tester.Find("example.go")
	if !ok {
		t.Fatal("example.go row disappeared after moving it to pending")
	}
	if !(readmeAfter.Y < exampleAfter.Y) {
		t.Fatalf("Changes row at y=%v did not stay above pending row at y=%v", readmeAfter.Y, exampleAfter.Y)
	}
	parityRequireNoGitStageCalls(t, calls)

	if err := h.app.professionalPendingMovePaths([]string{"README.md", "notes.txt"}, true); err != nil {
		t.Fatalf("move whole files to pending: %v", err)
	}
	h.refresh()
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "README.md,example.go,notes.txt" {
		t.Fatalf("pending paths after batch move = %q", got)
	}
	parityRequireNoGitStageCalls(t, calls)

	doubleClickAt(t, h.tester, "example.go")
	h.refresh()
	if h.app.professionalPendingContains("example.go") {
		t.Fatal("second double click did not move example.go back to Changes")
	}
	if err := h.app.professionalPendingMovePaths([]string{"README.md", "notes.txt"}, false); err != nil {
		t.Fatalf("move whole files out of pending: %v", err)
	}
	h.refresh()
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after moving back = %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestParityIndependentPendingPartialOpensIndexMode(t *testing.T) {
	files := []repository.File{
		{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
		{Path: "part.txt", Status: "MM", Staged: true, Unstaged: true, Tracked: true},
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	}
	h, calls, _ := parityPendingHarness(t, files)
	h.refresh()
	if parityExactChangeRowIndex(h.app.changeRows, "part.txt", false) < 0 {
		t.Fatalf("partly staged row missing from Changes: %+v", h.app.changeRows)
	}
	if err := h.app.professionalPendingMovePaths([]string{"work.txt", "part.txt"}, true); err == nil ||
		!strings.Contains(err.Error(), "Partly staged") {
		t.Fatalf("batch move with partial file error = %v", err)
	}
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("partly staged batch left pending paths %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)

	doubleClickAt(t, h.tester, "part.txt")
	h.refresh()
	if h.app.confirm == nil || h.app.confirm.confirmLabel != "Use Git index mode" {
		t.Fatalf("partial file confirmation = %+v, want Git index mode entry", h.app.confirm)
	}
	parityRequireNoGitStageCalls(t, calls)
	h.app.acceptConfirm()
	h.refresh()
	if !h.app.professionalPendingIndexMode() || h.app.professionalPendingIndependent() {
		t.Fatal("accepting the partial-file confirmation did not enter Git index mode")
	}
	if parityExactChangeRowIndex(h.app.changeRows, "README.md", true) < 0 {
		t.Fatalf("Git index mode did not show README on the staged side: %+v", h.app.changeRows)
	}
	if h.app.professionalPendingCanCommit() {
		t.Fatal("pending commit stayed enabled in Git index mode")
	}
	if _, blocker := h.app.professionalPendingCommitRequest(false, false); blocker == "" {
		t.Fatal("pending commit request stayed available in Git index mode")
	}

	doubleClickAt(t, h.tester, "README.md")
	h.waitFor(t, "Git index mode unstage", func() bool { return calls.has("unstage:README.md") })
	h.app.professionalPendingLeaveIndexMode()
	h.refresh()
	if !h.app.professionalPendingIndependent() {
		t.Fatal("leaving Git index mode did not restore independent pending")
	}
}

func TestParityIndependentPendingCommitRequestsSelectedPaths(t *testing.T) {
	h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
	if err := h.app.professionalPendingMovePaths([]string{"example.go", "selected.txt"}, true); err != nil {
		t.Fatalf("select pending paths: %v", err)
	}
	h.refresh()
	h.app.commitSummary = "ship selected"
	h.app.commitBody = "selected body"
	if !h.app.professionalCanCommit() {
		t.Fatal("selected commit should be enabled")
	}
	h.app.submitProfessionalCommit()
	h.waitFor(t, "selected commit", func() bool {
		return len(session.recordedRequests()) == 1 && !h.app.actionBusy && !h.app.commitChecking
	})
	request := session.recordedRequests()[0]
	if request.Summary != "ship selected" || request.Description != "selected body" {
		t.Fatalf("commit message = %+v", request)
	}
	if got := strings.Join(request.Paths, ","); got != "example.go,selected.txt" {
		t.Fatalf("selected commit paths = %q", got)
	}
	if request.ExpectedHead != "c1c1c1c1" || request.ExpectedBranch != "main" || request.Amend || request.SkipHooks {
		t.Fatalf("selected commit request = %+v", request)
	}
	riskPaths := session.recordedRiskPaths()
	if len(riskPaths) != 1 || strings.Join(riskPaths[0], ",") != "example.go,selected.txt" {
		t.Fatalf("risk-checked paths = %v", riskPaths)
	}
	parityRequireNoGitStageCalls(t, calls)
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths survived commit: %v", h.app.professionalPendingPaths())
	}
	if h.app.commitSummary != "" || h.app.commitBody != "" {
		t.Fatalf("commit box survived success: %q %q", h.app.commitSummary, h.app.commitBody)
	}
}

func TestParityIndependentPendingCommitFailureAndGuards(t *testing.T) {
	t.Run("failed commit keeps selection and message", func(t *testing.T) {
		h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
		session.commitErr = errors.New("pre-commit rejected")
		if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
			t.Fatalf("select pending path: %v", err)
		}
		h.refresh()
		h.app.commitSummary = "will fail"
		h.app.submitProfessionalCommit()
		h.waitFor(t, "failed selected commit", func() bool {
			return len(session.recordedRequests()) == 1 && !h.app.actionBusy && !h.app.commitChecking && h.app.actionError != ""
		})
		if !strings.Contains(h.app.actionError, "pre-commit rejected") {
			t.Fatalf("action error = %q", h.app.actionError)
		}
		if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "example.go" {
			t.Fatalf("pending selection after failure = %q", got)
		}
		if h.app.commitSummary != "will fail" {
			t.Fatalf("commit summary after failure = %q", h.app.commitSummary)
		}
		parityRequireNoGitStageCalls(t, calls)
	})

	t.Run("risk check asks before commit", func(t *testing.T) {
		h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
		session.risks = []repository.CommitRisk{{
			Kind: repository.RiskSecretContent, Path: "example.go", Line: 1, What: "AWS access key",
		}}
		if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
			t.Fatalf("select pending path: %v", err)
		}
		h.refresh()
		h.app.commitSummary = "risky"
		h.app.submitProfessionalCommit()
		h.waitFor(t, "selected risk confirmation", func() bool { return h.app.confirm != nil })
		if h.app.confirm.title != "Check before committing" {
			t.Fatalf("risk confirmation title = %q", h.app.confirm.title)
		}
		if got := len(session.recordedRequests()); got != 0 {
			t.Fatalf("commit ran before risk confirmation: %d requests", got)
		}
		parityRequireNoGitStageCalls(t, calls)
		h.app.acceptConfirm()
		h.waitFor(t, "risky selected commit", func() bool {
			return len(session.recordedRequests()) == 1 && !h.app.actionBusy
		})
	})

	t.Run("app hooks require index mode or explicit skip", func(t *testing.T) {
		h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
		h.app.settings.HooksOff = false
		h.app.settings.Hooks = []hooks.Hook{{
			ID: "parity-pre", Name: "Parity pre-commit", Enabled: true, Severity: hooks.Warn,
			Events: []hooks.Event{hooks.EventPreCommit},
		}}
		if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
			t.Fatalf("select pending path: %v", err)
		}
		h.refresh()
		h.app.commitSummary = "with app hook"
		if _, blocker := h.app.professionalPendingCommitRequest(false, false); blocker == "" ||
			!strings.Contains(blocker, "app hooks") {
			t.Fatalf("app hook blocker = %q", blocker)
		}
		if h.app.professionalCanCommit() {
			t.Fatal("selected commit stayed enabled with active app hooks")
		}
		if _, blocker := h.app.professionalPendingCommitRequest(true, false); blocker != "" {
			t.Fatalf("explicit skip-hooks request blocked: %q", blocker)
		}
		h.app.professionalPendingEnterIndexMode()
		h.refresh()
		if !h.app.professionalPendingIndexMode() || h.app.professionalPendingIndependent() {
			t.Fatal("Git index mode was not entered explicitly")
		}
		if _, blocker := h.app.professionalPendingCommitRequest(false, false); blocker == "" {
			t.Fatal("selected commit request remained available in Git index mode")
		}
		if got := len(session.recordedRequests()); got != 0 {
			t.Fatalf("blocked hook path committed %d times", got)
		}
		parityRequireNoGitStageCalls(t, calls)
	})

	t.Run("hunk staging requires Git index mode", func(t *testing.T) {
		h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
		h.refresh()
		parityChooseChangeRow(t, h, "example.go", false)
		h.app.resetFileDiff()
		h.refresh()
		h.waitFor(t, "independent WorkingTreeDiff", func() bool {
			return h.app.diffKind == "WorkingTree" && h.app.diffState != nil && !h.app.diffLoading
		})
		status := h.app.currentHunkActionStatus()
		if !strings.Contains(status.reason, "Git index mode") {
			t.Fatalf("independent hunk status = %+v, want Git index mode reason", status)
		}
		h.app.pendingToasts = nil
		h.app.beginCurrentHunkAction()
		for _, call := range calls.all() {
			if strings.HasPrefix(call, "apply-patch:") || strings.HasPrefix(call, "stage:") ||
				strings.HasPrefix(call, "unstage:") {
				t.Fatalf("independent hunk action touched the index: %q", call)
			}
		}
		if len(h.app.pendingToasts) == 0 ||
			h.app.pendingToasts[len(h.app.pendingToasts)-1].title != tr("Hunk action unavailable") {
			t.Fatalf("independent hunk notice = %+v", h.app.pendingToasts)
		}
	})
}

func TestParityIndependentPendingKeyboardAndRowStage(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	h.refresh()

	if err := h.tester.Click("example.go"); err != nil {
		t.Fatalf("select example.go: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeySpace)
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "example.go" {
		t.Fatalf("pending paths after Space = %q, want example.go", got)
	}
	if parityExactChangeRowIndex(h.app.changeRows, "example.go", true) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "example.go", false) >= 0 {
		t.Fatalf("example.go did not move to Pending: %+v", h.app.changeRows)
	}
	parityRequireNoGitStageCalls(t, calls)

	for range 3 {
		if row, ok := h.app.selectedChange(); ok && row.file.Path == "example.go" {
			break
		}
		h.press(t, ui.KeyDown)
	}
	if row, ok := h.app.selectedChange(); !ok || row.file.Path != "example.go" {
		t.Fatalf("keyboard did not choose pending example.go: %+v", h.app.changeRows)
	}
	h.press(t, ui.KeySpace)
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after second Space = %v, want empty", h.app.professionalPendingPaths())
	}
	if parityExactChangeRowIndex(h.app.changeRows, "example.go", false) < 0 ||
		parityExactChangeRowIndex(h.app.changeRows, "example.go", true) >= 0 {
		t.Fatalf("example.go did not move back to Changes: %+v", h.app.changeRows)
	}
	parityRequireNoGitStageCalls(t, calls)

	if err := h.tester.Click("notes.txt"); err != nil {
		t.Fatalf("select notes.txt: %v", err)
	}
	h.settle(t)
	if err := h.tester.Click("Stage notes.txt"); err != nil {
		t.Fatalf("click row stage: %v", err)
	}
	h.refresh()
	if !h.app.professionalPendingContains("notes.txt") {
		t.Fatalf("row stage button did not add notes.txt: %+v", h.app.changeRows)
	}
	parityChooseChangeRow(t, h, "notes.txt", true)
	if err := h.tester.Click("Unstage notes.txt"); err != nil {
		t.Fatalf("click row unstage: %v", err)
	}
	h.refresh()
	if h.app.professionalPendingContains("notes.txt") {
		t.Fatalf("row unstage button did not remove notes.txt: %+v", h.app.changeRows)
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestParityIndependentPendingBatchAllAndFilteredStage(t *testing.T) {
	h, calls, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	h.refresh()
	parityRequireNoGitStageCalls(t, calls)

	if err := h.tester.Click("Stage all changes"); err != nil {
		t.Fatalf("click Stage all changes: %v", err)
	}
	h.refresh()
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "README.md,example.go,notes.txt,selected.txt" {
		t.Fatalf("pending paths after Stage all = %q", got)
	}
	parityRequireNoGitStageCalls(t, calls)
	if err := h.tester.Click("Unstage all changes"); err != nil {
		t.Fatalf("click Unstage all changes: %v", err)
	}
	h.refresh()
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after Unstage all = %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)

	// "a" decides by the independent set, not by Git's staged README.
	if err := h.tester.Click("notes.txt"); err != nil {
		t.Fatalf("focus Changes list: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeyA)
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "README.md,example.go,notes.txt,selected.txt" {
		t.Fatalf("pending paths after a = %q", got)
	}
	for _, path := range []string{"README.md", "example.go", "notes.txt", "selected.txt"} {
		if parityExactChangeRowIndex(h.app.changeRows, path, true) < 0 ||
			parityExactChangeRowIndex(h.app.changeRows, path, false) >= 0 {
			t.Fatalf("%s did not move to Pending after a: %+v", path, h.app.changeRows)
		}
	}
	if err := h.tester.Click("example.go"); err != nil {
		t.Fatalf("focus Pending list: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeyA)
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after second a = %v", h.app.professionalPendingPaths())
	}
	for _, path := range []string{"README.md", "example.go", "notes.txt", "selected.txt"} {
		if parityExactChangeRowIndex(h.app.changeRows, path, false) < 0 ||
			parityExactChangeRowIndex(h.app.changeRows, path, true) >= 0 {
			t.Fatalf("%s did not move back to Changes after second a: %+v", path, h.app.changeRows)
		}
	}
	parityRequireNoGitStageCalls(t, calls)

	h.app.fileSearch = "notes"
	h.settle(t)
	if err := h.tester.Click("Stage matching changes"); err != nil {
		t.Fatalf("click Stage matching changes: %v", err)
	}
	h.refresh()
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "notes.txt" {
		t.Fatalf("pending paths after filtered stage = %q", got)
	}
	if err := h.tester.Click("Unstage matching changes"); err != nil {
		t.Fatalf("click Unstage matching changes: %v", err)
	}
	h.refresh()
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after filtered unstage = %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)

	h.app.fileSearch = ""
	h.app.fileStatusFilter = changesStatusUntracked
	h.app.changesFilterStateChanged()
	h.settle(t)
	if err := h.tester.Click("Stage matching changes"); err != nil {
		t.Fatalf("click Stage matching changes for untracked: %v", err)
	}
	h.refresh()
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "notes.txt" {
		t.Fatalf("pending paths after status-filtered stage = %q", got)
	}
	h.app.clearChangesFileFilters()
	h.settle(t)
	if err := h.tester.Click("Unstage all changes"); err != nil {
		t.Fatalf("click Unstage all changes after clearing filter: %v", err)
	}
	h.refresh()
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after clearing pending = %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)

	h.app.changesBatch = changeBatch{mode: true, paths: map[string]bool{"example.go": true, "notes.txt": true}}
	h.app.fileSearch = "example"
	h.app.changesFilterStateChanged()
	h.settle(t)
	selected := h.app.selectedChangeFiles(false)
	if len(selected) != 1 || selected[0].Path != "example.go" {
		t.Fatalf("visible batch selection = %+v, want example.go only", selected)
	}
	h.app.beginBatchStage(selected, true)
	h.refresh()
	if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "example.go" {
		t.Fatalf("pending paths after filtered batch stage = %q", got)
	}
	if h.app.changesBatch.mode || h.app.changesBatch.paths != nil {
		t.Fatalf("batch mode survived independent stage: %+v", h.app.changesBatch)
	}
	h.app.fileSearch = ""
	h.app.changesFilterStateChanged()
	h.settle(t)
	h.app.stagedBatch = changeBatch{mode: true, paths: map[string]bool{"example.go": true}}
	selected = h.app.selectedChangeFiles(true)
	if len(selected) != 1 || selected[0].Path != "example.go" {
		t.Fatalf("pending batch selection = %+v, want example.go only", selected)
	}
	h.app.beginBatchStage(selected, false)
	h.refresh()
	if got := len(h.app.professionalPendingPaths()); got != 0 {
		t.Fatalf("pending paths after batch unstage = %v", h.app.professionalPendingPaths())
	}
	parityRequireNoGitStageCalls(t, calls)

	h.app.stageOrUnstageFile("README.md")
	if !h.app.professionalPendingContains("README.md") {
		t.Fatal("stageOrUnstageFile did not add Git-staged README to pending")
	}
	h.app.stageOrUnstageFile("README.md")
	if h.app.professionalPendingContains("README.md") {
		t.Fatal("stageOrUnstageFile did not remove README from pending")
	}
	parityRequireNoGitStageCalls(t, calls)
}

func TestParityIndependentPendingModeSwitchAndDiffSession(t *testing.T) {
	h, calls, session := parityPendingHarness(t, parityPendingSnapshot().Files)
	h.refresh()

	parityChooseChangeRow(t, h, "example.go", false)
	h.app.resetFileDiff()
	h.refresh()
	h.waitFor(t, "independent WorkingTreeDiff", func() bool {
		return h.app.diffKind == "WorkingTree" && h.app.diffState != nil && !h.app.diffLoading
	})
	if h.app.diffState.LineSelection {
		t.Fatal("independent WorkingTreeDiff offered line staging")
	}
	if got := session.recordedWorkingDiffs(); len(got) == 0 || got[len(got)-1] != "example.go" {
		t.Fatalf("WorkingTreeDiff calls = %v, want example.go", got)
	}
	diffCalls := parityCountCalls(calls, "diff:example.go:unstaged")

	if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
		t.Fatalf("move example.go to pending: %v", err)
	}
	h.refresh()
	parityChooseChangeRow(t, h, "example.go", true)
	h.app.resetFileDiff()
	h.refresh()
	h.waitFor(t, "pending WorkingTreeDiff", func() bool {
		return h.app.diffKind == "WorkingTree" && h.app.diffState != nil && !h.app.diffLoading
	})
	if got := parityCountCalls(calls, "diff:example.go:unstaged"); got != diffCalls {
		t.Fatalf("independent pending used one-sided Diff: %v", calls.all())
	}

	h.app.changesBatch.mode = true
	h.app.professionalPendingEnterIndexMode()
	h.refresh()
	if !h.app.professionalPendingIndexMode() || h.app.professionalPendingIndependent() {
		t.Fatal("entering Git index mode did not switch mode")
	}
	if h.app.changesBatch.mode {
		t.Fatal("mode switch kept the batch selection")
	}
	if parityExactChangeRowIndex(h.app.changeRows, "README.md", true) < 0 {
		t.Fatalf("Git index mode did not show Git-staged README: %+v", h.app.changeRows)
	}
	parityChooseChangeRow(t, h, "example.go", false)
	h.app.resetFileDiff()
	h.refresh()
	h.waitFor(t, "index-mode Diff", func() bool {
		return h.app.diffKind == "Unstaged" && h.app.diffState != nil &&
			parityCountCalls(calls, "diff:example.go:unstaged") > diffCalls
	})
	if !h.app.diffState.LineSelection {
		t.Fatal("Git index mode did not restore line staging")
	}

	workingBeforeLeave := len(session.recordedWorkingDiffs())
	h.app.professionalPendingLeaveIndexMode()
	h.refresh()
	if !h.app.professionalPendingIndependent() || !h.app.professionalPendingContains("example.go") {
		t.Fatalf("leaving Git index mode lost independent pending selection: %v", h.app.professionalPendingPaths())
	}
	parityChooseChangeRow(t, h, "example.go", true)
	h.app.resetFileDiff()
	h.refresh()
	h.waitFor(t, "restored WorkingTreeDiff", func() bool {
		return h.app.diffKind == "WorkingTree" && h.app.diffState != nil &&
			!h.app.diffLoading && len(session.recordedWorkingDiffs()) > workingBeforeLeave
	})
}

func TestParityIndependentPendingFileHeaderShowsRealIndexState(t *testing.T) {
	h, _, _ := parityPendingHarness(t, []repository.File{
		{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
		{Path: "part.txt", Status: "MM", Staged: true, Unstaged: true, Tracked: true},
		{Path: "example.go", Status: " M", Unstaged: true, Tracked: true},
	})
	if !h.app.professionalPendingIndependent() {
		t.Fatal("fixture did not start in independent pending mode")
	}

	parityChooseChangeRow(t, h, "README.md", false)
	h.refresh()
	if !h.tester.HasExactText("Staged") || h.tester.HasExactText("Unstaged") {
		t.Fatalf("Git-staged README header badges are wrong: %q", h.texts())
	}

	parityChooseChangeRow(t, h, "part.txt", false)
	h.refresh()
	if !h.tester.HasExactText("Staged") || !h.tester.HasExactText("Unstaged") {
		t.Fatalf("partly staged file header does not show both real index states: %q", h.texts())
	}

	if err := h.app.professionalPendingMovePaths([]string{"example.go"}, true); err != nil {
		t.Fatalf("move example.go to pending: %v", err)
	}
	h.refresh()
	if parityExactChangeRowIndex(h.app.changeRows, "example.go", true) < 0 ||
		!h.app.professionalPendingContains("example.go") {
		t.Fatalf("independent pending distinction was lost: %+v", h.app.changeRows)
	}
	parityChooseChangeRow(t, h, "example.go", true)
	h.refresh()
	if !h.tester.HasExactText("Unstaged") || h.tester.HasExactText("Staged") {
		t.Fatalf("pending example.go header used its virtual side instead of the real index: %q", h.texts())
	}
}

func TestParityIndependentPendingCommitButtonTooltip(t *testing.T) {
	h, _, _ := parityPendingHarness(t, parityPendingSnapshot().Files)
	h.refresh()

	button, ok := h.tester.AccessByRole(ui.RoleButton, "Commit to main")
	if !ok {
		t.Fatalf("commit button is missing: %q", h.texts())
	}
	if button.Description != tr("Commit pending files only") {
		t.Fatalf("independent pending commit tooltip = %q, want %q", button.Description, tr("Commit pending files only"))
	}
	if button.Description == tr("Commit the staged changes") {
		t.Fatal("independent pending commit tooltip still claims to commit staged changes")
	}

	h.app.professionalPendingEnterIndexMode()
	h.refresh()
	button, ok = h.tester.AccessByRole(ui.RoleButton, "Commit to main")
	if !ok {
		t.Fatalf("commit button is missing in Git index mode: %q", h.texts())
	}
	if button.Description != tr("Commit the staged changes") {
		t.Fatalf("Git index mode commit tooltip = %q, want %q", button.Description, tr("Commit the staged changes"))
	}
}

func TestParityIndependentPendingStageGuards(t *testing.T) {
	t.Run("partial file rejects whole-file stage all", func(t *testing.T) {
		files := []repository.File{
			{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
			{Path: "part.txt", Status: "MM", Staged: true, Unstaged: true, Tracked: true},
			{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		}
		h, calls, _ := parityPendingHarness(t, files)
		h.refresh()
		h.app.pendingToasts = nil
		h.app.stageAllShown()
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("partial Stage all moved pending paths: %v", h.app.professionalPendingPaths())
		}
		if len(h.app.pendingToasts) == 0 ||
			h.app.pendingToasts[len(h.app.pendingToasts)-1].title != tr("Cannot change pending selection") ||
			!strings.Contains(h.app.pendingToasts[len(h.app.pendingToasts)-1].description, "Partly staged") {
			t.Fatalf("partial Stage all toast = %+v", h.app.pendingToasts)
		}
		parityRequireNoGitStageCalls(t, calls)

		if err := h.tester.Click("work.txt"); err != nil {
			t.Fatalf("select work.txt: %v", err)
		}
		h.settle(t)
		h.press(t, ui.KeySpace)
		if got := strings.Join(h.app.professionalPendingPaths(), ","); got != "work.txt" {
			t.Fatalf("safe whole-file Space = %q, want work.txt", got)
		}
		parityRequireNoGitStageCalls(t, calls)

		h.app.snapshot.HeadHash = "c2c2c2c2"
		h.refresh()
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("stale pending selection survived HEAD change: %v", h.app.professionalPendingPaths())
		}
	})

	t.Run("conflict stays on the real Git index", func(t *testing.T) {
		files := []repository.File{
			{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
			{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
			{Path: "fresh.txt", Status: "??", Unstaged: true},
			{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
		}
		h, calls, _ := parityPendingHarness(t, files)
		h.refresh()
		if h.app.settings.ClassicLayout {
			t.Fatal("conflict guard must be covered in the default professional layout")
		}
		if h.app.professionalPendingAvailable() || h.app.professionalPendingIndependent() {
			t.Fatal("conflicted repository kept independent pending mode")
		}
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("conflicted repository had pending paths: %v", h.app.professionalPendingPaths())
		}

		// Stage All takes the files that can be staged without touching the
		// conflict, and never hands the conflict to git add.
		h.app.stageAllShown()
		h.waitFor(t, "conflicted Stage all to stage only the other files", func() bool {
			return calls.has("stage-files:work.txt,fresh.txt")
		})
		h.settle(t)
		if calls.has("stage-all") {
			t.Fatalf("conflicted Stage all reached git add -A: %v", calls.all())
		}
		for _, call := range calls.all() {
			if strings.HasPrefix(call, "stage:") || call == "stage-all" ||
				(strings.HasPrefix(call, "stage-files:") && strings.Contains(call, "clash.txt")) {
				t.Fatalf("Stage all touched the conflicted file through Git: %q", call)
			}
		}
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("conflicted Stage all moved pending paths: %v", h.app.professionalPendingPaths())
		}
		if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
			t.Fatal("Stage all resolved clash.txt")
		}

		// Space on the conflict points at the conflict actions instead of
		// staging the file as resolved.
		if err := h.tester.Click("clash.txt"); err != nil {
			t.Fatalf("select clash.txt: %v", err)
		}
		h.settle(t)
		h.press(t, ui.KeySpace)
		if !h.tester.HasText(tr("Resolve this conflict first")) ||
			!h.tester.HasText(tr("Use the conflict actions to choose a side or mark it resolved.")) {
			t.Fatalf("conflict Space did not point at the conflict actions: %q", h.texts())
		}
		if calls.has("stage:clash.txt") {
			t.Fatalf("conflict Space staged clash.txt through Git: %v", calls.all())
		}
		if h.app.professionalPendingContains("clash.txt") {
			t.Fatal("conflict entered pending selection")
		}
		if got := len(h.app.professionalPendingPaths()); got != 0 {
			t.Fatalf("conflicted Space moved pending paths: %v", h.app.professionalPendingPaths())
		}
		if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
			t.Fatal("Space resolved clash.txt")
		}
	})
}
