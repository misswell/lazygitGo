package app

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestProfessionalChangesLayoutOrderStashAndCommitArea(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	h.app.snapshot.Stashes = []repository.Stash{{Index: 0, Name: "WIP on main", Hash: "abc"}}
	for range 3 {
		h.refresh()
	}

	changes, ok := h.tester.Find("Collapse Changes")
	if !ok {
		t.Fatalf("changes section is missing: %q", h.texts())
	}
	staged, ok := h.tester.Find("Collapse Staged Changes")
	if !ok {
		t.Fatalf("staged section is missing: %q", h.texts())
	}
	if !(changes.Y < staged.Y) {
		t.Fatalf("section order is changes=%v staged=%v", changes.Y, staged.Y)
	}

	body, ok := h.tester.Find("Changes sections")
	if !ok {
		t.Fatal("the changes sections body is missing")
	}
	stash, ok := h.tester.Find("Stashed Changes")
	if !ok || stash.Y < body.Y+body.H-1 {
		t.Fatalf("stashed changes at %+v is not below the list %+v", stash, body)
	}
	commit, ok := h.tester.Find("Commit area")
	if !ok || commit.Y < stash.Y+stash.H-1 {
		t.Fatalf("commit area at %+v is not below stashed changes at %+v", commit, stash)
	}
	if commit.H < professionalCommitBoxMinHeight-1 || commit.H > professionalCommitBoxHeight+12 {
		t.Fatalf("commit area height = %v, want about %v", commit.H, professionalCommitBoxHeight)
	}

	details, ok := h.tester.Find("File details")
	if !ok || details.X <= body.X+body.W-1 {
		t.Fatalf("file details at %+v is not to the right of the list at %+v", details, body)
	}
}

func TestProfessionalChangesDividerAndStashEntry(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	for range 3 {
		h.refresh()
	}
	body, ok := h.tester.Find("Changes sections")
	if !ok {
		t.Fatal("the changes sections body is missing")
	}
	before := h.app.changesTopHeight
	if before <= 0 || before >= body.H {
		t.Fatalf("initial divider height = %v in a %v tall body", before, body.H)
	}
	dragTo(t, h.tester, body.X+body.W/2, body.Y+before, 0, 30)
	if h.app.changesTopHeight <= before {
		t.Fatalf("dragging the divider down left it at %v, was %v", h.app.changesTopHeight, before)
	}
	if h.app.changesTopAuto {
		t.Fatal("dragging the divider did not leave automatic height")
	}

	if err := h.tester.Click("Stashed Changes"); err != nil {
		t.Fatalf("open stashed changes: %v", err)
	}
	h.refresh()
	if !h.app.professionalChangesStashOpen {
		t.Fatal("clicking Stashed Changes did not open the right-hand stash pane")
	}
	if h.app.workspaceTab != sectionChanges {
		t.Fatalf("workspace tab = %v, want changes", h.app.workspaceTab)
	}
	if _, ok := h.tester.AccessByRole(ui.RoleRegion, "Stashed Changes"); !ok {
		t.Fatal("the right-hand stash pane is missing")
	}
}

func TestProfessionalChangesSingleClickPreviewsAndDoubleClickTogglesTarget(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	if err := h.tester.Click("work.txt"); err != nil {
		t.Fatalf("preview work.txt: %v", err)
	}
	h.waitFor(t, "single click preview", func() bool { return calls.has("diff:work.txt:unstaged") })
	h.settle(t)
	if calls.has("stage:work.txt") || calls.has("unstage:work.txt") {
		t.Fatalf("a single click changed staging: %v", calls.all())
	}

	doubleClickAt(t, h.tester, "work.txt")
	h.waitFor(t, "double click stage", func() bool { return calls.has("stage:work.txt") })
	h.settle(t)
	doubleClickAt(t, h.tester, "staged.txt")
	h.waitFor(t, "double click unstage", func() bool { return calls.has("unstage:staged.txt") })
	if calls.has("unstage:work.txt") || calls.has("stage:staged.txt") {
		t.Fatalf("double click touched another file: %v", calls.all())
	}
}

func TestProfessionalChangesDoubleClickGuardsPartialConflictsBatchAndLines(t *testing.T) {
	t.Run("partial staging asks first", func(t *testing.T) {
		h, calls := changesTestApp(t, []repository.File{
			{Path: "part.txt", Status: "MM", Staged: true, Unstaged: true, Tracked: true},
		})
		index := changeRowIndex(h.app.changeRows, "part.txt", false)
		if index < 0 {
			t.Fatalf("part.txt is not in the unstaged list: %+v", h.app.changeRows)
		}
		h.app.professionalToggleChange(h.app.changeRows[index])
		if h.app.confirm == nil || !strings.Contains(h.app.confirm.detail, "both staged and unstaged") {
			t.Fatalf("partial file did not ask first: %+v", h.app.confirm)
		}
		if calls.has("stage:part.txt") || calls.has("unstage:part.txt") {
			t.Fatalf("partial file changed before confirmation: %v", calls.all())
		}
		h.app.confirm.run()
		h.waitFor(t, "confirmed stage", func() bool { return calls.has("stage:part.txt") })
	})

	t.Run("conflict is not resolved by double click", func(t *testing.T) {
		h, calls := changesTestApp(t, []repository.File{
			{Path: "conflict.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
		})
		change, ok := h.app.selectedChange()
		if !ok || !change.merge {
			t.Fatalf("selected change = %+v, want the conflict", change)
		}
		h.app.professionalToggleChange(change)
		if calls.has("stage:conflict.txt") || calls.has("unstage:conflict.txt") {
			t.Fatalf("conflict was staged: %v", calls.all())
		}
		if h.app.confirm != nil {
			t.Fatalf("conflict opened an ordinary staging confirmation: %+v", h.app.confirm)
		}
	})

	t.Run("batch selection is not bypassed", func(t *testing.T) {
		h, calls := changesTestApp(t, []repository.File{
			{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		})
		h.app.changesBatch.mode = true
		h.app.professionalToggleChange(h.app.changeRows[changeRowIndex(h.app.changeRows, "work.txt", false)])
		if calls.has("stage:work.txt") || calls.has("unstage:work.txt") {
			t.Fatalf("batch mode was bypassed: %v", calls.all())
		}
	})

	t.Run("selected lines are not replaced by a whole-file action", func(t *testing.T) {
		h, calls := changesTestApp(t, unstagedTrackedFile())
		h.waitFor(t, "the diff", func() bool { return h.app.diffState != nil && h.app.diffPatch != "" })
		h.app.diffState.SetSelectedLines(editor.DiffLineRange{Side: editor.DiffNew, Start: 1, End: 1}, true)
		h.refresh()
		h.app.professionalToggleChange(h.app.changeRows[changeRowIndex(h.app.changeRows, "changed.txt", false)])
		if calls.has("stage:changed.txt") || calls.has("unstage:changed.txt") {
			t.Fatalf("selected lines were bypassed: %v", calls.all())
		}
	})
}

func TestProfessionalChangesRebuildsWhenSectionsFoldOrConflictChanges(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "conflict.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	})
	h.refresh()
	before, ok := h.tester.Find("Collapse Changes")
	if !ok {
		t.Fatalf("changes header is missing: %q", h.texts())
	}
	if err := h.tester.Click("Collapse Merge Changes"); err != nil {
		t.Fatalf("collapse merge: %v", err)
	}
	h.refresh()
	if h.app.mergeExpanded {
		t.Fatal("merge section did not collapse")
	}
	after, ok := h.tester.Find("Collapse Changes")
	if !ok || after.Y >= before.Y {
		t.Fatalf("collapsing the conflict section did not move the changes list up: %v -> %v", before, after)
	}
	h.app.snapshot.Files = []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	}
	h.refresh()
	if _, ok := h.tester.Find("Collapse Merge Changes"); ok {
		t.Fatal("resolved conflict section remained visible")
	}
	if _, ok := h.tester.Find("work.txt"); !ok {
		t.Fatalf("remaining change disappeared: %q", h.texts())
	}
}

func TestParityProfessionalChangesFlatToolbarAndDiffRatio(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	for range 3 {
		h.refresh()
	}
	toolbar, ok := h.tester.Find("Changes toolbar")
	if !ok || toolbar.H < professionalChangesToolbarHeight-1 || toolbar.H > professionalChangesToolbarHeight+1 {
		t.Fatalf("changes toolbar = %+v, found=%v, want height %v", toolbar, ok, professionalChangesToolbarHeight)
	}
	for _, label := range []string{"Refresh changes", "Search files", "More actions", "Collapse file list"} {
		if _, ok := h.tester.Find(label); !ok {
			t.Fatalf("toolbar is missing %q: %q", label, h.texts())
		}
	}
	if _, ok := h.tester.Find("Default"); !ok {
		t.Fatalf("the unstaged list has no Default group: %q", h.texts())
	}
	body, ok := h.tester.Find("Changes sections")
	if !ok {
		t.Fatalf("changes sections missing: %q", h.texts())
	}
	details, ok := h.tester.Find("File details")
	if !ok {
		t.Fatalf("file details missing: %q", h.texts())
	}
	if details.X <= body.X+body.W-2 {
		t.Fatalf("file details at %+v is not right of the list at %+v", details, body)
	}
	if details.W < professionalDiffWidthDefault-20 || details.W > professionalDiffWidthDefault+20 {
		t.Fatalf("right diff width = %v, want about %v", details.W, professionalDiffWidthDefault)
	}
}

func TestParityProfessionalChangesSideBySideAndCtrlHStashOverlay(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	})
	h.waitFor(t, "the side-by-side Changes diff", func() bool {
		return h.app.diffState != nil && h.app.diffState.Layout == editor.DiffSplit
	})
	if err := h.tester.Click("Toggle diff layout"); err != nil {
		t.Fatalf("toggle diff layout: %v", err)
	}
	h.waitFor(t, "the unified diff toggle", func() bool { return !h.app.diffSplit })
	if err := h.tester.Click("Toggle diff layout"); err != nil {
		t.Fatalf("restore diff layout: %v", err)
	}
	h.waitFor(t, "the restored side-by-side diff", func() bool { return h.app.diffSplit })

	leftBefore, _ := h.tester.Find("Changes sections")
	commitBefore, _ := h.tester.Find("Commit area")
	h.app.snapshot.Stashes = []repository.Stash{
		{Index: 0, Name: "WIP on main", Hash: "aaaa1111", AuthorName: "Ada"},
		{Index: 1, Name: "older work", Hash: "bbbb2222", AuthorName: "Ada"},
	}
	h.refresh()
	h.tester.Key(ui.Ctrl, ui.KeyH)
	h.waitFor(t, "the right-hand stash overlay", func() bool {
		return h.app.professionalChangesStashOpen && h.tester.HasText("Stashes")
	})
	if h.app.workspaceTab != sectionChanges {
		t.Fatalf("Ctrl+H changed the workspace tab to %d", h.app.workspaceTab)
	}
	overlay, ok := h.tester.AccessByRole(ui.RoleRegion, "Stashed Changes")
	if !ok || overlay.Bounds.X <= leftBefore.X+leftBefore.W-2 {
		t.Fatalf("stash overlay = %+v found=%v, left list = %+v", overlay.Bounds, ok, leftBefore)
	}
	leftDuring, _ := h.tester.Find("Changes sections")
	commitDuring, _ := h.tester.Find("Commit area")
	if leftDuring != leftBefore || commitDuring != commitBefore {
		t.Fatalf("Ctrl+H moved the left pane or commit area: list %+v -> %+v, commit %+v -> %+v",
			leftBefore, leftDuring, commitBefore, commitDuring)
	}
	h.waitFor(t, "the chosen stash details", func() bool {
		return h.app.stashFilesHash != "" && h.tester.HasText("one.txt")
	})
	if _, ok := h.tester.Find("Apply"); !ok {
		t.Fatalf("stash details have no Apply action: %q", h.texts())
	}
	if err := h.tester.Click("Pop"); err != nil {
		t.Fatalf("open pop confirmation: %v", err)
	}
	if h.app.confirm == nil || h.app.confirm.title != "Pop Stash" {
		t.Fatalf("Pop did not ask first: %+v", h.app.confirm)
	}
	h.app.cancelConfirm()
	if h.app.actionBusy {
		t.Fatal("cancelling Pop started a stash mutation")
	}
	h.refresh()
	h.tester.Key(ui.Ctrl, ui.KeyH)
	h.waitFor(t, "return to the file diff", func() bool {
		details, ok := h.tester.Find("File details")
		return !h.app.professionalChangesStashOpen && ok && details.W > 0 && details.H > 0
	})
	leftAfter, _ := h.tester.Find("Changes sections")
	commitAfter, _ := h.tester.Find("Commit area")
	if leftAfter != leftBefore || commitAfter != commitBefore {
		t.Fatalf("returning from stash changed the left pane: list %+v -> %+v, commit %+v -> %+v",
			leftBefore, leftAfter, commitBefore, commitAfter)
	}
}

func TestParityProfessionalChangesCtrlHStashEmptyStates(t *testing.T) {
	h, _ := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
	})
	h.refresh()
	h.tester.Key(ui.Ctrl, ui.KeyH)
	h.waitFor(t, "the empty stash overlay", func() bool {
		return h.app.professionalChangesStashOpen && h.tester.HasText("No stashes") &&
			h.tester.HasText("No stash selected")
	})
}

func TestParityProfessionalChangesContextMenuPrimaryCommands(t *testing.T) {
	h, calls := changesTestApp(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	})
	h.refresh()
	if err := h.tester.RightClick("work.txt"); err != nil {
		t.Fatalf("right click unstaged file: %v", err)
	}
	h.refresh()
	if !h.tester.HasText("Add to pending commit") || !h.tester.HasText("Discard changes") {
		t.Fatalf("unstaged menu lacks the primary or advanced entries: %q", h.texts())
	}
	if calls.has("stage:work.txt") || calls.has("unstage:work.txt") {
		t.Fatalf("opening the menu changed staging: %v", calls.all())
	}
	h.chooseMenuItem(t, "Add to pending commit")
	h.waitFor(t, "the primary add command", func() bool { return calls.has("stage:work.txt") })

	h.refresh()
	if err := h.tester.RightClick("staged.txt"); err != nil {
		t.Fatalf("right click staged file: %v", err)
	}
	h.refresh()
	if !h.tester.HasText("Remove from pending commit") || !h.tester.HasText("Discard changes") {
		t.Fatalf("staged menu lacks the primary or advanced entries: %q", h.texts())
	}
	h.chooseMenuItem(t, "Remove from pending commit")
	h.waitFor(t, "the primary remove command", func() bool { return calls.has("unstage:staged.txt") })
	if calls.has("stage:staged.txt") || calls.has("unstage:work.txt") {
		t.Fatalf("the primary menu touched another file: %v", calls.all())
	}
}

func TestParityProfessionalChangesCommitAreaFitsSmallWindow(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "a.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "b.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "c.txt", Status: "M ", Staged: true, Tracked: true},
	}, 900, 560)
	for range 3 {
		h.refresh()
	}
	body, ok := h.tester.Find("Changes sections")
	if !ok || body.H < 60 {
		t.Fatalf("changes list was squeezed to %+v found=%v", body, ok)
	}
	if top := h.app.changesTopHeight; top <= 0 || top >= body.H {
		t.Fatalf("automatic divider height = %v in a %v tall body", top, body.H)
	}
	pending, ok := h.tester.Find("Collapse Staged Changes")
	if !ok || pending.Y < body.Y+h.app.changesTopHeight-0.5 {
		t.Fatalf("pending header %+v is clipped above the divider at %v", pending, body.Y+h.app.changesTopHeight)
	}
	if pending.Y+pending.H > body.Y+body.H+0.5 {
		t.Fatalf("pending header %+v escapes the %+v changes body", pending, body)
	}
	commit, ok := h.tester.Find("Commit area")
	if !ok || commit.H < professionalCommitBoxMinHeight-1 || commit.H > professionalCommitBoxHeight+2 {
		t.Fatalf("commit area = %+v found=%v, want about %v", commit, ok, professionalCommitBoxHeight)
	}
	message := requireRect(t, h.tester, "Commit message")
	if message.Y < commit.Y || message.Y+message.H > commit.Y+commit.H+0.5 {
		t.Fatalf("commit message %+v is clipped by %+v in a 560px window", message, commit)
	}
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Write a longer commit message"); !ok {
		t.Fatal("the expand button is unreachable in a 560px window")
	}
	button, ok := h.tester.Find("Commit to main")
	if !ok || button.Y < commit.Y || button.Y+button.H > commit.Y+commit.H+0.5 || button.Y+button.H > 560 {
		t.Fatalf("commit button %+v is clipped by %+v in a 560px window", button, commit)
	}
	if h.tester.HasText("Commit to main") {
		info, _ := h.tester.AccessByRole(ui.RoleButton, "Commit to main")
		if !info.Disabled {
			t.Fatal("the commit button was enabled without a commit message")
		}
	}
}

func TestParityProfessionalChangesCommitAreaMatchesLargeReferenceLayout(t *testing.T) {
	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged.txt", Status: "M ", Staged: true, Tracked: true},
	}, 1864, 1050)
	h.app.snapshot.Stashes = []repository.Stash{{Index: 0, Name: "WIP on main", Hash: "abc"}}
	h.app.snapshot.Commits[0].Parents = []string{"parent"}
	for range 3 {
		h.refresh()
	}

	stash := requireRect(t, h.tester, "Stashed Changes")
	if stash.Y < 770 || stash.Y > 774 {
		t.Fatalf("stash bar y = %v, want 772 in a 1864x1050 window", stash.Y)
	}
	commit := requireRect(t, h.tester, "Commit area")
	if commit.H < 224.5 || commit.H > 225.5 {
		t.Fatalf("commit area height = %v, want 225", commit.H)
	}
	push, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Push to the remote")
	if !ok || push.Bounds.Y < commit.Y ||
		push.Bounds.Y+push.Bounds.H > commit.Y+professionalCommitOptionsHeight+0.5 {
		t.Fatalf("push checkbox %+v is outside the 35px options row in %+v", push.Bounds, commit)
	}
	amend, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Amend commit")
	if !ok || amend.Bounds.Y < commit.Y ||
		amend.Bounds.Y+amend.Bounds.H > commit.Y+professionalCommitOptionsHeight+0.5 {
		t.Fatalf("amend checkbox %+v is outside the 35px options row in %+v", amend.Bounds, commit)
	}
	message := requireRect(t, h.tester, "Commit message")
	if message.H < professionalCommitMessageHeight-1 || message.H > professionalCommitMessageHeight+1 {
		t.Fatalf("commit message height = %v, want %v", message.H, professionalCommitMessageHeight)
	}
	button := requireRect(t, h.tester, "Commit to main")
	if button.H < professionalCommitActionHeight-1 || button.H > professionalCommitActionHeight+1 {
		t.Fatalf("commit button height = %v, want %v", button.H, professionalCommitActionHeight)
	}
	if button.Y+button.H > commit.Y+commit.H-professionalCommitLastHeight+1 {
		t.Fatalf("commit button %+v overlaps the 44px last-commit row in %+v", button, commit)
	}
	if _, ok := h.tester.AccessByRole(ui.RoleButton, "Undo"); ok {
		t.Fatal("undo was offered without a resolved HEAD hash")
	}
	h.app.snapshot.HeadHash = h.app.snapshot.Commits[0].Hash
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", DisplayName: "main", Head: true}}
	h.refresh()
	undo, ok := h.tester.AccessByRole(ui.RoleButton, "Undo")
	if !ok {
		t.Fatalf("undo was not offered for an undoable HEAD: %q", h.texts())
	}
	if undo.Bounds.Y < commit.Y+commit.H-professionalCommitLastHeight-0.5 ||
		undo.Bounds.Y+undo.Bounds.H > commit.Y+commit.H+0.5 {
		t.Fatalf("undo button %+v is outside the 44px last-commit row in %+v", undo.Bounds, commit)
	}
}

func TestParityProfessionalChangesAutoSplitReservesDefaultGroup(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	opener, root := parityShellSource(t)
	s, tt, updated, _, project := newParityShellFixture(t, opener, root, 1864, 1050)
	t.Cleanup(s.shutdown)
	clickProfessionalButton(t, tt, tr("Changes navigation"))
	updated.pump(t, tt, "parity changes page", func() bool {
		return project.app.workspaceTab == sectionChanges && !project.app.diffLoading
	})
	redraw()
	tt.Frame()
	finishFrames(tt)

	body, ok := tt.Find(tr("Changes sections"))
	if !ok {
		t.Fatalf("changes sections missing: %q", tt.Texts())
	}
	if body.Y < 135 || body.Y > 137 {
		t.Fatalf("upper section starts at y=%v, want y=136", body.Y)
	}
	if !project.app.changesTopAuto {
		t.Fatal("the divider did not start in automatic mode")
	}
	wantTop := body.H/2 + professionalDefaultGroupHeight/2
	if math.Abs(float64(project.app.changesTopHeight-wantTop)) > 0.5 {
		t.Fatalf("automatic top height = %v, want %v for body height %v", project.app.changesTopHeight, wantTop, body.H)
	}
	headerTop := body.Y + project.app.changesTopHeight
	if math.Abs(float64(headerTop-470)) > 1 {
		t.Fatalf("pending header starts at y=%v, want about y=470", headerTop)
	}
	pendingTitle := project.app.professionalPendingSectionTitle()
	wantTitle := "Staged Changes"
	if project.app.professionalPendingIndependent() {
		wantTitle = "Pending Changes"
	}
	if pendingTitle != wantTitle {
		t.Fatalf("pending section title = %q, want %q", pendingTitle, wantTitle)
	}
	pending, ok := tt.Find(trf("Collapse %s", tr(pendingTitle)))
	if !ok {
		t.Fatalf("pending header control missing: %q", tt.Texts())
	}
	if pending.Y < headerTop-0.5 || pending.Y+pending.H > headerTop+changeHeaderHeight+0.5 {
		t.Fatalf("pending header control %+v is outside the header row at y=%v", pending, headerTop)
	}
}

func TestParityProfessionalChangesUGitDarkSelectedRows(t *testing.T) {
	background := professionalColorRGBA(professionalSelectedRowBackground)
	foreground := professionalColorRGBA(professionalSelectedRowTextColor)
	if contrast := professionalContrast(background, foreground); contrast < 4.5 {
		t.Fatalf("UGit Dark selection text contrast = %.2f, want at least 4.5", contrast)
	}

	h, _ := changesTestAppIn(t, []repository.File{
		{Path: "work-one.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "work-two.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged-one.txt", Status: "M ", Staged: true, Tracked: true},
		{Path: "staged-two.txt", Status: "M ", Staged: true, Tracked: true},
	}, 1864, 1050)
	for range 3 {
		h.refresh()
	}

	for _, tc := range []struct {
		path string
		pane string
	}{
		{path: "work-two.txt", pane: "Changes"},
		{path: "staged-two.txt", pane: "Staged Changes"},
	} {
		got := professionalSelectRow(t, h, tc.path, tc.pane)
		if !professionalSameRGB(got, background) {
			t.Fatalf("selected row %q background = %v, want #3c3c3c", tc.path, got)
		}
		if contrast := professionalRenderedTextContrast(t, h, tc.path, got); contrast < 4.5 {
			t.Fatalf("selected row %q text contrast = %.2f, want at least 4.5", tc.path, contrast)
		}
	}
}

func TestParityProfessionalChangesSelectionStyleStaysScoped(t *testing.T) {
	files := []repository.File{
		{Path: "work-one.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "work-two.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "staged-one.txt", Status: "M ", Staged: true, Tracked: true},
	}

	t.Run("another theme keeps its accent", func(t *testing.T) {
		h, _ := changesTestAppIn(t, files, 1280, 800)
		h.app.settings.Theme = "Nord"
		for range 3 {
			h.refresh()
		}
		got := professionalSelectRow(t, h, "work-two.txt", "Changes")
		want := professionalColorRGBA(themeChoices["Nord"].build().Accent)
		if !professionalSameRGB(got, want) {
			t.Fatalf("Nord selected row background = %v, want its accent %v", got, want)
		}
	})

	t.Run("classic layout keeps the theme accent", func(t *testing.T) {
		h, _ := changesTestAppIn(t, files, 1280, 800)
		h.app.settings.ClassicLayout = true
		h.app.syncClassicLayout()
		h.app.setWorkspaceTab(sectionBranches)
		h.refresh()
		h.app.setWorkspaceTab(sectionChanges)
		h.refresh()
		h.settle(t)
		got := professionalSelectRow(t, h, "work-two.txt", "Changes")
		want := professionalColorRGBA(themeChoices["UGit Dark"].build().Accent)
		if !professionalSameRGB(got, want) {
			t.Fatalf("classic selected row background = %v, want UGit Dark accent %v", got, want)
		}
	})

	t.Run("history keeps the theme accent", func(t *testing.T) {
		h, _ := historyHarness(t)
		got := professionalSelectRow(t, h, "Initial commit", "Commits")
		want := professionalColorRGBA(themeChoices["UGit Dark"].build().Accent)
		if !professionalSameRGB(got, want) {
			t.Fatalf("history selected row background = %v, want UGit Dark accent %v", got, want)
		}
	})
}

func professionalColorRGBA(c s.Color) color.RGBA {
	c = c.SRGB()
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func professionalSameRGB(a, b color.RGBA) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B
}

func professionalLuminance(c color.RGBA) float64 {
	channel := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}

func professionalContrast(a, b color.RGBA) float64 {
	left, right := professionalLuminance(a), professionalLuminance(b)
	if left < right {
		left, right = right, left
	}
	return (left + 0.05) / (right + 0.05)
}

func professionalSelectRow(t *testing.T, h *harness, path, pane string) color.RGBA {
	t.Helper()
	row, ok := h.tester.AccessByRole(ui.RoleListItem, path)
	if !ok || row.Offscreen || row.Bounds.W <= 0 || row.Bounds.H <= 0 {
		t.Fatalf("row %q is not visible: %+v", path, row)
	}
	h.tester.ClickAt(ui.Point{
		X: row.Bounds.X + row.Bounds.W/2,
		Y: row.Bounds.Y + row.Bounds.H/2,
	})
	h.refresh()
	row, ok = h.tester.AccessByRole(ui.RoleListItem, path)
	if !ok || row.Offscreen || !row.Selected {
		t.Fatalf("row %q was not selected by a real click: %+v", path, row)
	}
	if !h.tester.Focused(pane) {
		t.Fatalf("selecting %q did not focus %q", path, pane)
	}
	image := h.tester.Image()
	x := int(row.Bounds.X + 3)
	y := int(row.Bounds.Y + row.Bounds.H/2)
	if x < image.Bounds().Min.X || x >= image.Bounds().Max.X ||
		y < image.Bounds().Min.Y || y >= image.Bounds().Max.Y {
		t.Fatalf("selected row %q sample (%d,%d) is outside %v", path, x, y, image.Bounds())
	}
	return color.RGBAModel.Convert(image.At(x, y)).(color.RGBA)
}

func professionalRenderedTextContrast(t *testing.T, h *harness, path string, background color.RGBA) float64 {
	t.Helper()
	text, ok := h.tester.AccessByRole(ui.RoleText, path)
	if !ok || text.Bounds.W <= 0 || text.Bounds.H <= 0 {
		t.Fatalf("file name %q is not rendered as text: %+v", path, text)
	}
	image := h.tester.Image()
	bounds := image.Bounds()
	x0 := max(int(text.Bounds.X), bounds.Min.X)
	x1 := min(int(text.Bounds.X+text.Bounds.W)+1, bounds.Max.X)
	y0 := max(int(text.Bounds.Y), bounds.Min.Y)
	y1 := min(int(text.Bounds.Y+text.Bounds.H)+1, bounds.Max.Y)
	best := 1.0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			got := color.RGBAModel.Convert(image.At(x, y)).(color.RGBA)
			if contrast := professionalContrast(got, background); contrast > best {
				best = contrast
			}
		}
	}
	return best
}
