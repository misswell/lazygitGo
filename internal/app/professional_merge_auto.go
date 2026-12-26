package app

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// professionalMergeAutoState is an explicit, per-merge opt-in. It is not
// persisted or shared between repositories.
type professionalMergeAutoState struct {
	enabled   bool
	scope     professionalMergeAutoScope
	attempted string
	request   *professionalMergeBaselineRequest
	baseline  *repository.ResolvedMergeBaseline
}

type professionalMergeBaselineRequest struct{ marker byte }

type professionalMergeAutoScope struct {
	root, head, mergeHead string
	generation            uint64
}

type professionalMergeAutoArm struct {
	scope    professionalMergeAutoScope
	baseline repository.ResolvedMergeBaseline
}

func validMergeAutoObject(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func (a *app) professionalMergeAutoScopeNow() (professionalMergeAutoScope, bool) {
	if a == nil || a.state != stateReady || a.settings.ClassicLayout || a.jjMode() ||
		a.session == nil || !a.canMutateGitWorkspace() {
		return professionalMergeAutoScope{}, false
	}
	state := a.snapshot.OperationState
	if !a.mergeInProgress() || state == nil || state.Type != repository.OperationTypeMerge {
		return professionalMergeAutoScope{}, false
	}
	head := strings.TrimSpace(a.snapshot.HeadHash)
	mergeHead := strings.TrimSpace(state.IncomingSHA)
	if !validMergeAutoObject(head) || !validMergeAutoObject(mergeHead) || a.snapshot.Root == "" {
		return professionalMergeAutoScope{}, false
	}
	return professionalMergeAutoScope{
		root: a.snapshot.Root, head: head, mergeHead: mergeHead, generation: a.generation,
	}, true
}

// professionalMergeAutoCommitAvailable reports whether the option can be
// selected for the current ordinary Git merge. Conflicts must still remain:
// enabling it after every file is already resolved cannot trigger a commit.
func (a *app) professionalMergeAutoCommitAvailable() bool {
	if _, ok := a.professionalMergeAutoScopeNow(); !ok {
		return false
	}
	committer, ok := a.session.(repository.ResolvedMergeAutoCommitSession)
	if !ok || !committer.ResolvedMergeAutoCommitSupported() {
		return false
	}
	return conflictedFileCount(a.snapshot.Files) == 1
}

// professionalMergeAutoCommitEnabled reports the opt-in for exactly this
// repository, generation, HEAD and MERGE_HEAD. Any context change makes it
// false without carrying the choice into another merge or repository.
func (a *app) professionalMergeAutoCommitEnabled() bool {
	state := a.professionalMergeAuto
	if !state.enabled {
		return false
	}
	scope, ok := a.professionalMergeAutoScopeNow()
	return ok && state.scope == scope
}

// setProfessionalMergeAutoCommit stores a user's explicit choice for the
// current merge. Enabling it never starts a commit by itself.
func (a *app) setProfessionalMergeAutoCommit(enabled bool) {
	if !enabled {
		a.professionalMergeAuto = professionalMergeAutoState{}
		redraw()
		return
	}
	if a.actionBusy || !a.professionalMergeAutoCommitAvailable() {
		redraw()
		return
	}
	scope, _ := a.professionalMergeAutoScopeNow()
	request := &professionalMergeBaselineRequest{}
	a.professionalMergeAuto = professionalMergeAutoState{enabled: true, scope: scope, request: request}
	paths := make([]string, 0)
	for _, file := range a.snapshot.Files {
		if file.HasMergeConflicts {
			paths = append(paths, file.Path)
		}
	}
	committer := a.session.(repository.ResolvedMergeAutoCommitSession)
	ctx := a.repositoryWork.Context()
	go func() {
		defer a.recoverBackground()
		baseline, err := committer.CaptureResolvedMergeBaseline(ctx, scope.head, scope.mergeHead, paths)
		a.update(func() {
			if a.professionalMergeAuto.request != request || !a.professionalMergeAutoCommitEnabled() {
				return
			}
			if err != nil {
				a.professionalMergeAuto = professionalMergeAutoState{}
				a.notify("warning", tr("Automatic merge commit stopped"), tr("The index or merge changed. Review the staged files and commit manually."))
			} else {
				a.professionalMergeAuto.baseline = &baseline
			}
			redraw()
		})
	}()
	redraw()
}

func (a *app) professionalMergeAutoCommitTooltip() string {
	if committer, ok := a.session.(repository.ResolvedMergeAutoCommitSession); ok && !committer.ResolvedMergeAutoCommitSupported() {
		return tr("Automatic commit cannot safely verify Git hooks and HEAD. Review the staged files and commit manually.")
	}
	if !a.professionalMergeAutoCommitAvailable() {
		return tr("Finish the merge with the commit button")
	}
	return tr("Commit the merge locally after the last conflict is resolved. Hooks still run, and nothing is pushed automatically.")
}

// professionalMergeAutoCommitCheckbox is the replacement for the previously
// disabled checkbox in professionalMergeStatus. It keeps the established
// compact label and row style while binding the explicit choice to this merge.
func (a *app) professionalMergeAutoCommitCheckbox() ui.Element {
	ui.OnCleanup(func() {
		if a.settings.ClassicLayout || a.workspaceTab != sectionChanges || !a.mergeInProgress() {
			a.professionalMergeAuto = professionalMergeAutoState{}
		}
	})
	checked := bindFunc(
		func() bool { return a.professionalMergeAutoCommitEnabled() },
		func(on bool) { a.setProfessionalMergeAutoCommit(on) },
	)
	return ui.Checkbox(checked, tr("Auto-commit after resolving")).
		Disabled(live(func() bool {
			return a.actionBusy ||
				!a.professionalMergeAutoCommitAvailable() && !a.professionalMergeAutoCommitEnabled()
		})).
		Tooltip(live(a.professionalMergeAutoCommitTooltip)).
		Style(s.NoShrink(true))
}

func (a *app) professionalMergeAutoArmForPath(path string) (professionalMergeAutoArm, bool) {
	if !a.professionalMergeAutoCommitEnabled() {
		return professionalMergeAutoArm{}, false
	}
	conflicts := map[string]bool{}
	for _, file := range a.snapshot.Files {
		if file.HasMergeConflicts {
			conflicts[file.Path] = true
		}
	}
	if len(conflicts) != 1 || !conflicts[path] {
		return professionalMergeAutoArm{}, false
	}
	scope, ok := a.professionalMergeAutoScopeNow()
	if !ok {
		return professionalMergeAutoArm{}, false
	}
	if a.professionalMergeAuto.baseline == nil {
		a.notify("warning", tr("Automatic merge commit stopped"), tr("The index baseline is not ready. Review the staged files and commit manually."))
		return professionalMergeAutoArm{}, false
	}
	return professionalMergeAutoArm{scope: scope, baseline: *a.professionalMergeAuto.baseline}, true
}

func (a *app) professionalMergeAutoStageConflict(
	ctx context.Context,
	session repository.Session,
	file repository.File,
	arm professionalMergeAutoArm,
	armed bool,
) (repository.ResolvedMergeAutoCommit, error) {
	if armed {
		if committer, ok := session.(repository.ResolvedMergeAutoCommitSession); ok {
			return committer.StageResolvedMergeChecked(ctx, file, arm.baseline)
		}
	}
	return repository.ResolvedMergeAutoCommit{}, requireChangesSession(session).Stage(ctx, file)
}

func (a *app) professionalMergeAutoResolveConflict(
	ctx context.Context,
	session repository.Session,
	file repository.File,
	current bool,
	arm professionalMergeAutoArm,
	armed bool,
) (repository.ResolvedMergeAutoCommit, error) {
	if armed {
		if committer, ok := session.(repository.ResolvedMergeAutoCommitSession); ok {
			return committer.ResolveConflictAndStageChecked(ctx, file, current, arm.baseline)
		}
	}
	return repository.ResolvedMergeAutoCommit{}, requireChangesSession(session).ResolveConflict(ctx, file, current)
}

func (a *app) professionalMergeAutoMessage() (summary, body string, ok bool) {
	summary = strings.TrimSpace(a.commitSummary)
	body = strings.TrimSpace(a.commitBody)
	if summary == "" && a.snapshot.OperationState != nil {
		text := mergeCommitMessage(a.snapshot.OperationState.MergeMessage)
		summary, body, _ = strings.Cut(text, "\n")
		summary = strings.TrimSpace(summary)
		body = strings.TrimSpace(body)
	}
	if summary == "" || strings.ContainsAny(summary, "\r\n\x00") ||
		strings.HasPrefix(summary, "#") || strings.ContainsRune(body, '\x00') {
		return "", "", false
	}
	return summary, body, true
}

func (a *app) professionalMergeAutoEligible(scope professionalMergeAutoScope, token repository.ResolvedMergeAutoCommit) bool {
	if !token.Valid() || !a.professionalMergeAutoCommitEnabled() {
		return false
	}
	current, ok := a.professionalMergeAutoScopeNow()
	if !ok || current != scope || token.HeadSHA != scope.head || token.MergeHeadSHA != scope.mergeHead {
		return false
	}
	state := a.snapshot.OperationState
	if strings.TrimSpace(a.snapshot.HeadHash) != scope.head || state == nil ||
		state.Type != repository.OperationTypeMerge || state.OntoSHA != scope.head ||
		strings.TrimSpace(state.IncomingSHA) != scope.mergeHead ||
		state.Fingerprint != token.OperationFingerprint ||
		conflictedFileCount(a.snapshot.Files) != 0 {
		return false
	}
	return true
}

func (a *app) professionalMergeAutoAfterResolution(arm professionalMergeAutoArm, armed bool, token repository.ResolvedMergeAutoCommit) {
	if armed && !token.Valid() {
		a.notify("warning", tr("Automatic merge commit stopped"), tr("The index or merge changed. Review the staged files and commit manually."))
		return
	}
	if !armed || !token.Valid() || !a.professionalMergeAutoEligible(arm.scope, token) {
		return
	}
	summary, body, ok := a.professionalMergeAutoMessage()
	if !ok || a.professionalCommitLocked() {
		return
	}
	state := &a.professionalMergeAuto
	key := token.Key()
	if state.scope != arm.scope || state.attempted == key {
		return
	}
	// Record the attempt before asynchronous guard checks so a refresh or a
	// duplicate completion cannot run the merge commit twice.
	state.attempted = key
	commit := func() {
		if !a.professionalMergeAutoEligible(arm.scope, token) || a.actionBusy {
			return
		}
		a.beginRepositoryActionMessage(trf("Committed %s", summary), "", func(ctx context.Context, session repository.Session) error {
			committer, ok := session.(repository.ResolvedMergeAutoCommitSession)
			if !ok {
				return fmt.Errorf("resolved merge auto-commit is unavailable for this repository")
			}
			return committer.CommitResolvedMerge(ctx, token, summary, body)
		}, func() {
			a.professionalMergeAuto = professionalMergeAutoState{}
			a.commitSummary = ""
			a.commitBody = ""
			a.commitAmend = false
			a.professionalAmend = false
			a.professionalPush = false
			a.showCommitForm = false
			redraw()
		})
	}
	guarded := func() { a.guardCommit(summary, body, commit) }
	// Keep the ordinary commit risk check and app-hook gate. The repository
	// commit backend still runs Git's own pre-commit and commit-msg hooks.
	a.afterStagedCheck(guarded)
}
