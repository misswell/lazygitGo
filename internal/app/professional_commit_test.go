package app

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func professionalCommitSnapshot() repository.Snapshot {
	return repository.Snapshot{
		Root:     "/work/project",
		Branch:   "main",
		HeadHash: "c2c2c2c2",
		Files: []repository.File{
			{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
		},
		Branches: []repository.Branch{
			{Name: "main", DisplayName: "main", Head: true, UpstreamRemote: "origin", UpstreamBranch: "main"},
		},
		Commits: []repository.Commit{
			{Hash: "c2c2c2c2", ShortHash: "c2c2c2c", Subject: "Second commit", AuthorName: "Ada", AuthorEmail: "ada@example.com",
				UnixTimestamp: time.Now().Add(-2 * time.Hour).Unix(), Parents: []string{"c1c1c1c1"}},
			{Hash: "c1c1c1c1", ShortHash: "c1c1c1c", Subject: "Initial commit", AuthorName: "Ada", AuthorEmail: "ada@example.com"},
		},
		Remotes: []repository.Remote{
			{Name: "origin", URLs: []string{"git@example.com:team/project.git"}},
		},
	}
}

func professionalCountCalls(calls *callRecorder, prefix string) int {
	count := 0
	for _, call := range calls.all() {
		if strings.HasPrefix(call, prefix) {
			count++
		}
	}
	return count
}

func waitForProfessionalCommitStart(t *testing.T, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for the commit to start")
	}
}

func requirePaintedButtonText(t *testing.T, tt *ui.Tester, button ui.Rect) {
	t.Helper()
	img := tt.Image()
	background := img.RGBAAt(int(button.X+8), int(button.Y+button.H/2))
	x0, x1 := int(button.X+button.W/4), int(button.X+button.W*3/4)
	y0, y1 := int(button.Y+6), int(button.Y+button.H-6)
	changed := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			got := img.RGBAAt(x, y)
			if absChannel(got.R, background.R)+absChannel(got.G, background.G)+absChannel(got.B, background.B) > 30 {
				changed++
			}
		}
	}
	if changed < 10 {
		t.Fatalf("commit button has no painted label in %+v: %d contrasting pixels", button, changed)
	}
}

func absChannel(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestProfessionalCommitBoxLayoutAndOptInPushControl(t *testing.T) {
	snapshot := professionalCommitSnapshot()
	a := newApp(fakeOpener{})
	a.snapshot = snapshot
	a.session = fakeSession{snapshot: snapshot}
	a.generation = 1
	a.commitSummary = "ready to commit"
	a.commitBody = strings.Repeat("a long commit description line\n", 16)
	tt := ui.NewTester(func() {
		ui.Column().Label("Professional commit box").Style(s.Width(s.Fill)).Children(a.professionalCommitBox)
	}, 480, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()

	box := requireRect(t, tt, "Professional commit box")
	if box.H < professionalCommitBoxMaxHeight-1 || box.H > professionalCommitBoxMaxHeight+1 {
		t.Fatalf("commit box height = %v, want %v", box.H, professionalCommitBoxMaxHeight)
	}
	input := requireRect(t, tt, "Commit message")
	if input.H < professionalCommitMessageHeight-1 || input.H > professionalCommitMessageHeight+1 {
		t.Fatalf("message height = %v, want %v", input.H, professionalCommitMessageHeight)
	}
	if input.Y < box.Y+professionalCommitOptionsHeight-1 ||
		input.Y+input.H > box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight+1 {
		t.Fatalf("message %+v is outside its 100px row below options in %+v", input, box)
	}
	expand, ok := tt.AccessByRole(ui.RoleButton, "Write a longer commit message")
	if !ok {
		t.Fatalf("missing expanded commit form button: %q", tt.Texts())
	}
	if expand.Bounds.Y < input.Y || expand.Bounds.Y+expand.Bounds.H > input.Y+input.H+0.5 {
		t.Fatalf("expand button %+v is not inside the message box %+v", expand.Bounds, input)
	}

	avatar, ok := tt.Find("Ada")
	if !ok || avatar.W < 24 || avatar.W > 32 || avatar.H < 24 || avatar.H > 32 {
		t.Fatalf("commit author avatar = %+v found=%v: %q", avatar, ok, tt.Texts())
	}
	if avatar.Y < box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight-1 ||
		avatar.Y+avatar.H > box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight+professionalCommitActionHeight+1 {
		t.Fatalf("avatar %+v is outside the 46px action row in %+v", avatar, box)
	}

	button := requireRect(t, tt, "Commit to main")
	requireRectInside(t, "commit button", button, box)
	if button.H < professionalCommitActionHeight-1 || button.H > professionalCommitActionHeight+1 {
		t.Fatalf("commit button height = %v, want %v", button.H, professionalCommitActionHeight)
	}
	if button.Y < box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight-1 ||
		button.Y+button.H > box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight+professionalCommitActionHeight+1 {
		t.Fatalf("commit button %+v is outside the 46px action row in %+v", button, box)
	}
	if button.X <= avatar.X+avatar.W-1 || button.X+button.W < box.X+box.W-13 {
		t.Fatalf("commit button %+v does not fill the row after avatar %+v in %+v", button, avatar, box)
	}
	if !tt.HasText("Commit to main") {
		t.Fatalf("commit button has no visible branch label: %q", tt.Texts())
	}
	requirePaintedButtonText(t, tt, button)
	if button.W < box.W-80 {
		t.Fatalf("commit button is not full width: %+v inside %+v", button, box)
	}
	push, ok := tt.AccessByRole(ui.RoleCheckBox, "Push to the remote")
	if !ok || push.Checked || push.Disabled {
		t.Fatalf("push checkbox = %+v found=%v, want unchecked and enabled", push, ok)
	}
	if push.Bounds.Y < box.Y || push.Bounds.Y+push.Bounds.H > box.Y+professionalCommitOptionsHeight+0.5 {
		t.Fatalf("push checkbox %+v is outside the 35px options row in %+v", push.Bounds, box)
	}
	amend, ok := tt.AccessByRole(ui.RoleCheckBox, "Amend commit")
	if !ok || amend.Checked || amend.Disabled {
		t.Fatalf("amend checkbox = %+v found=%v, want unchecked and enabled", amend, ok)
	}
	if amend.Bounds.Y < box.Y || amend.Bounds.Y+amend.Bounds.H > box.Y+professionalCommitOptionsHeight+0.5 {
		t.Fatalf("amend checkbox %+v is outside the 35px options row in %+v", amend.Bounds, box)
	}
	if !tt.HasText("Second commit") || !tt.HasText("ago") {
		t.Fatalf("last commit time and summary are missing: %q", tt.Texts())
	}
	last, ok := tt.Find("Second commit")
	if !ok || last.Y < box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight+professionalCommitActionHeight-1 ||
		last.Y+last.H > box.Y+professionalCommitBoxMaxHeight+0.5 {
		t.Fatalf("last commit %+v is outside the 44px row in %+v", last, box)
	}
	undo, ok := tt.AccessByRole(ui.RoleButton, "Undo")
	if !ok {
		t.Fatalf("missing safe undo entry: %q", tt.Texts())
	}
	if undo.Bounds.Y < box.Y+professionalCommitOptionsHeight+professionalCommitMessageHeight+professionalCommitActionHeight-1 ||
		undo.Bounds.Y+undo.Bounds.H > box.Y+professionalCommitBoxMaxHeight+0.5 {
		t.Fatalf("undo button %+v is outside the 44px last-commit row in %+v", undo.Bounds, box)
	}

	if err := tt.Click("Push to the remote"); err != nil {
		t.Fatalf("check push: %v", err)
	}
	if !a.professionalPush {
		t.Fatal("push checkbox did not write its state")
	}
	if err := tt.Click("Push to the remote"); err != nil {
		t.Fatalf("uncheck push: %v", err)
	}
	if a.professionalPush {
		t.Fatal("push checkbox did not clear its state")
	}

	// Without a remote the explicit push choice is disabled and cannot arm.
	a.snapshot.Remotes = nil
	a.professionalPush = true
	redraw()
	tt.Frame()
	push, ok = tt.AccessByRole(ui.RoleCheckBox, "Push to the remote")
	if !ok || !push.Disabled || push.Checked {
		t.Fatalf("push checkbox without a remote = %+v found=%v", push, ok)
	}
}

func TestProfessionalCommitBoxUnifiedMessageBindings(t *testing.T) {
	snapshot := professionalCommitSnapshot()
	a := newApp(fakeOpener{})
	a.snapshot = snapshot
	a.session = fakeSession{snapshot: snapshot}
	tt := ui.NewTester(a.professionalCommitBox, 520, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Focus("Commit message"); err != nil {
		t.Fatalf("focus the multiline commit message: %v", err)
	}
	tt.Type("first\nsecond")
	tt.Frame()
	if a.commitSummary != "first" || a.commitBody != "second" {
		t.Fatalf("typed message split = %q / %q, want first / second", a.commitSummary, a.commitBody)
	}
	for range len("second") {
		tt.Key(0, ui.KeyBackspace)
	}
	if a.commitSummary != "first" || a.commitBody != "" || !tt.HasText("first\n") {
		t.Fatalf("removing the body lost the newline: summary=%q body=%q texts=%q",
			a.commitSummary, a.commitBody, tt.Texts())
	}
	tt.Key(0, ui.KeyBackspace)
	if a.commitSummary != "first" || a.commitBody != "" || tt.HasText("first\n") {
		t.Fatalf("removing the newline did not join the summary: summary=%q body=%q texts=%q",
			a.commitSummary, a.commitBody, tt.Texts())
	}

	a.commitSummary = "restored"
	a.commitBody = "\nline\n"
	redraw()
	tt.Frame()
	if !tt.HasText("restored\n\nline\n") {
		t.Fatalf("restored draft was not shown losslessly: %q", tt.Texts())
	}

	if err := tt.Click("Write a longer commit message"); err != nil {
		t.Fatalf("open the advanced commit form: %v", err)
	}
	if !a.showCommitForm {
		t.Fatal("the expand button did not open the original commit form")
	}
}

type recordingPushSession struct{ fakeSession }

func (s recordingPushSession) Push(ctx context.Context) error {
	s.calls.record("push")
	return s.fakeSession.Push(ctx)
}

func TestProfessionalCommitBoxPushAfterCommitCanRetryWithoutRecommitting(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	base, ok := h.app.session.(fakeSession)
	if !ok {
		t.Fatalf("unexpected fixture session %T", h.app.session)
	}
	h.app.session = recordingPushSession{fakeSession: base}
	h.app.settings.PushWithoutAsking = false
	h.app.commitSummary = "ship with push"
	h.app.professionalPush = true

	h.app.submitProfessionalCommit()
	h.waitFor(t, "the commit", func() bool {
		return calls.has("commit:ship with push") && !h.app.actionBusy
	})
	h.waitFor(t, "the safe push confirmation", func() bool {
		return h.app.confirm != nil && !h.app.confirm.disabled
	})
	if professionalCountCalls(calls, "commit:") != 1 {
		t.Fatalf("commit calls = %q", calls.all())
	}
	if h.app.commitSummary != "" || h.app.professionalPush {
		t.Fatalf("commit state survived: summary=%q push=%v", h.app.commitSummary, h.app.professionalPush)
	}

	// Cancelling the push leaves the commit alone and allows a separate retry.
	h.app.cancelConfirm()
	if h.app.confirm != nil {
		t.Fatal("push confirmation did not close")
	}
	if professionalCountCalls(calls, "commit:") != 1 {
		t.Fatalf("cancelling the push repeated the commit: %q", calls.all())
	}
	h.app.confirmPush()
	h.waitFor(t, "the retried push confirmation", func() bool {
		return h.app.confirm != nil && !h.app.confirm.disabled
	})
	h.app.acceptConfirm()
	h.waitFor(t, "the retried push", func() bool { return calls.has("push") && !h.app.actionBusy })
	if professionalCountCalls(calls, "commit:") != 1 {
		t.Fatalf("retrying the push repeated the commit: %q", calls.all())
	}
}

func TestProfessionalCommitBoxOtherCommitEntryDoesNotPush(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.settings.PushWithoutAsking = false
	h.app.commitSummary = "via shortcut"
	h.app.professionalPush = true

	h.app.beginCommit()
	h.waitFor(t, "the shortcut commit", func() bool {
		return calls.has("commit:via shortcut") && !h.app.actionBusy
	})
	h.settle(t)
	if h.app.confirm != nil || h.app.pushReview.open {
		t.Fatalf("another commit entry started a push: confirm=%v review=%v", h.app.confirm != nil, h.app.pushReview.open)
	}
}

func TestProfessionalCommitBoxAmendUsesExistingConfirmation(t *testing.T) {
	h, calls := guardedTestApp(t, nil)
	h.app.commitSummary = "reword the latest"
	h.app.professionalAmend = true

	h.app.submitProfessionalCommit()
	h.waitFor(t, "the amend confirmation", func() bool { return h.app.confirm != nil })
	if h.app.confirm.title != "Amend commit" {
		t.Fatalf("confirmation title = %q, want Amend commit", h.app.confirm.title)
	}
	if professionalCountCalls(calls, "commit:") != 0 {
		t.Fatalf("commit ran before the amend confirmation: %q", calls.all())
	}
	h.app.acceptConfirm()
	h.waitFor(t, "the amended commit", func() bool {
		return calls.has("amend:reword the latest") && !h.app.actionBusy
	})
	if h.app.commitSummary != "" || h.app.professionalAmend {
		t.Fatalf("amend state survived: summary=%q amend=%v", h.app.commitSummary, h.app.professionalAmend)
	}
}

type professionalBlockingSession struct {
	fakeSession
	started     chan struct{}
	release     chan struct{}
	once        sync.Once
	releaseOnce sync.Once
	after       repository.Snapshot
}

func (s *professionalBlockingSession) Commit(_ context.Context, summary, _ string, amend bool) error {
	s.once.Do(func() { close(s.started) })
	<-s.release
	s.calls.record("commit:" + summary)
	if amend {
		s.calls.record("amend:" + summary)
	}
	return nil
}

func (s *professionalBlockingSession) releaseCommit() {
	s.releaseOnce.Do(func() { close(s.release) })
}

func (s *professionalBlockingSession) Snapshot(context.Context) (repository.Snapshot, error) {
	return s.after, nil
}

func TestProfessionalCommitBoxIgnoresDuplicateSubmitAndCrossBranchPush(t *testing.T) {
	t.Run("duplicate submit while busy", func(t *testing.T) {
		h, calls := menuTestAppWithCalls(t)
		base := h.app.session.(fakeSession)
		session := &professionalBlockingSession{
			fakeSession: base,
			started:     make(chan struct{}),
			release:     make(chan struct{}),
			after:       h.app.snapshot,
		}
		t.Cleanup(session.releaseCommit)
		h.app.session = session
		h.app.commitSummary = "only once"
		h.app.professionalPush = true

		h.app.submitProfessionalCommit()
		waitForProfessionalCommitStart(t, session.started)
		h.app.submitProfessionalCommit()
		session.releaseCommit()
		h.waitFor(t, "the commit", func() bool {
			return calls.has("commit:only once") && !h.app.actionBusy
		})
		h.waitFor(t, "the push confirmation", func() bool { return h.app.confirm != nil })
		if got := professionalCountCalls(calls, "commit:"); got != 1 {
			t.Fatalf("commit ran %d times: %q", got, calls.all())
		}
	})

	t.Run("branch switched before snapshot landed", func(t *testing.T) {
		h, calls := menuTestAppWithCalls(t)
		base := h.app.session.(fakeSession)
		after := h.app.snapshot
		after.Branch = "feature"
		after.Branches = []repository.Branch{{Name: "feature", DisplayName: "feature", Head: true}}
		session := &professionalBlockingSession{
			fakeSession: base,
			started:     make(chan struct{}),
			release:     make(chan struct{}),
			after:       after,
		}
		t.Cleanup(session.releaseCommit)
		h.app.session = session
		h.app.commitSummary = "branch guard"
		h.app.professionalPush = true

		h.app.submitProfessionalCommit()
		waitForProfessionalCommitStart(t, session.started)
		session.releaseCommit()
		h.waitFor(t, "the commit snapshot", func() bool {
			return calls.has("commit:branch guard") && !h.app.actionBusy && h.app.snapshot.Branch == "feature"
		})
		h.settle(t)
		if h.app.confirm != nil || h.app.pushReview.open {
			t.Fatalf("push started after the branch changed: confirm=%v review=%v", h.app.confirm != nil, h.app.pushReview.open)
		}
	})
}

func TestProfessionalCommitPushAllowedRequiresSameGenerationBranchAndRoot(t *testing.T) {
	snapshot := professionalCommitSnapshot()
	a := newApp(fakeOpener{})
	a.snapshot = snapshot
	a.session = fakeSession{snapshot: snapshot}
	a.generation = 7
	if !a.professionalCommitPushAllowed(7, "main", snapshot.Root) {
		t.Fatal("same generation, branch and root should allow the push continuation")
	}
	if a.professionalCommitPushAllowed(8, "main", snapshot.Root) {
		t.Fatal("a changed repository generation allowed the push continuation")
	}
	if a.professionalCommitPushAllowed(7, "feature", snapshot.Root) {
		t.Fatal("a changed branch allowed the push continuation")
	}
	if a.professionalCommitPushAllowed(7, "main", "/work/other") {
		t.Fatal("a changed repository root allowed the push continuation")
	}
	a.snapshot.Remotes = nil
	if a.professionalCommitPushAllowed(7, "main", snapshot.Root) {
		t.Fatal("a repository without remotes allowed the push continuation")
	}
}

func TestProfessionalCommitBoxOffersSafeUndoForHead(t *testing.T) {
	h, calls := historyHarness(t)
	tt := ui.NewTester(h.app.professionalCommitBox, 480, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("click Undo: %v", err)
	}
	if h.app.confirm == nil || h.app.confirm.title != "Undo Latest Commit" {
		t.Fatalf("undo confirmation = %+v", h.app.confirm)
	}
	if calls.has("reset-soft:c1c1c1c1") {
		t.Fatal("the latest commit was undone before confirmation")
	}
	h.app.acceptConfirm()
	h.waitFor(t, "the latest commit undo", func() bool {
		return calls.has("reset-soft:c1c1c1c1") && !h.app.actionBusy
	})
}
