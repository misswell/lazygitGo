package app

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// professionalPendingState is the Changes page's pending commit selection.
// Paths live here rather than in the Git index, so a row can move between
// Changes and Pending without running git add or git reset. The baseline binds
// the selection to the HEAD and branch it was made on, so an external commit
// or checkout cannot silently reuse stale choices.
type professionalPendingState struct {
	// Both lists share their presentation order, including in index mode.
	listOrder        professionalChangeOrder
	paths            map[string]bool
	headHash         string
	branch           string
	root             string
	indexMode        bool
	rowsSynchronized bool
}

var errProfessionalPendingUnavailable = errors.New("independent pending changes are unavailable")

func (a *app) professionalPendingCapability() (repository.SelectedCommitSession, bool) {
	if a == nil || a.session == nil || a.jjMode() || !a.canMutateGitWorkspace() {
		return nil, false
	}
	capability, ok := a.session.(repository.SelectedCommitCapability)
	if !ok || !capability.SelectedCommitSupported() {
		return nil, false
	}
	session, ok := a.session.(repository.SelectedCommitSession)
	return session, ok
}

// professionalPendingAvailable reports whether this repository can keep an
// independent pending selection. It is true only for local ordinary Git
// checkouts; other sessions continue to use the Git index workflow.
func (a *app) professionalPendingAvailable() bool {
	if a == nil || a.settings.ClassicLayout {
		return false
	}
	if a.mergeInProgress() || a.snapshot.OperationState != nil ||
		a.commitBlockedByOperation() || hasConflictedFiles(a.snapshot.Files) {
		return false
	}
	_, ok := a.professionalPendingCapability()
	return ok
}

// professionalPendingIndependent reports whether the Changes page is using
// independent pending selections instead of the real Git index.
func (a *app) professionalPendingIndependent() bool {
	return a.professionalPendingAvailable() && !a.professionalPending.indexMode
}

// professionalPendingIndexMode reports whether the user explicitly chose the
// original Git index workflow for a repository that supports independent
// pending selections.
func (a *app) professionalPendingIndexMode() bool {
	return a.professionalPendingAvailable() && a.professionalPending.indexMode
}

// professionalPendingEnterIndexMode is the explicit escape hatch for partial
// staging, sparse paths and app hooks that cannot be represented safely by a
// whole-file pending selection. It never changes the index itself.
func (a *app) professionalPendingEnterIndexMode() {
	if !a.professionalPendingAvailable() || a.professionalPending.indexMode {
		return
	}
	a.professionalPending.indexMode = true
	a.professionalPending.rowsSynchronized = false
	a.changeRowsMemo = changeRowsMemo{}
	a.cancelChangeSelection(true)
	a.cancelChangeSelection(false)
	a.resetFileDiff()
	a.hunkMode = false
	redraw()
}

// professionalPendingLeaveIndexMode returns to the independent pending set.
func (a *app) professionalPendingLeaveIndexMode() {
	if !a.professionalPendingAvailable() || !a.professionalPending.indexMode {
		return
	}
	a.professionalPending.indexMode = false
	a.professionalPending.rowsSynchronized = false
	a.changeRowsMemo = changeRowsMemo{}
	a.cancelChangeSelection(true)
	a.cancelChangeSelection(false)
	a.resetFileDiff()
	a.hunkMode = false
	redraw()
}

func (a *app) professionalPendingBaselineCurrent() bool {
	return a.professionalPending.headHash == a.snapshot.HeadHash &&
		a.professionalPending.branch == a.snapshot.Branch &&
		a.professionalPending.root == a.snapshot.Root
}

func (a *app) professionalPendingSetBaseline() {
	a.professionalPending.headHash = a.snapshot.HeadHash
	a.professionalPending.branch = a.snapshot.Branch
	a.professionalPending.root = a.snapshot.Root
}

// professionalPendingReset clears the selection and returns the page to its
// default mode. Repository switches call this through resetProfessionalCommit.
func (a *app) professionalPendingReset() {
	a.professionalPending.paths = nil
	a.professionalPending.indexMode = false
	a.professionalPending.rowsSynchronized = false
	a.professionalPendingSetBaseline()
	a.changeRowsMemo = changeRowsMemo{}
}

// professionalPendingClear removes the current pending paths without changing
// the chosen mode. It is available to a clear-pending button or shortcut.
func (a *app) professionalPendingClear() {
	if len(a.professionalPending.paths) == 0 {
		return
	}
	a.professionalPending.paths = nil
	a.changeRowsMemo = changeRowsMemo{}
	redraw()
}

func (a *app) professionalPendingClearAfterCommit() {
	a.professionalPending.paths = nil
	a.professionalPendingSetBaseline()
	a.changeRowsMemo = changeRowsMemo{}
}

// professionalPendingPruneForFiles drops selections whose file disappeared or
// became clean. If HEAD, the branch or the repository changed, every old path
// is stale and is cleared before the new baseline is recorded.
func (a *app) professionalPendingPruneForFiles(files []repository.File) bool {
	if !a.professionalPendingIndependent() {
		return false
	}
	changed := false
	if !a.professionalPending.rowsSynchronized {
		a.professionalPending.rowsSynchronized = true
		changed = true
	}
	if !a.professionalPendingBaselineCurrent() {
		if len(a.professionalPending.paths) > 0 {
			a.professionalPending.paths = nil
			changed = true
		}
		a.professionalPendingSetBaseline()
		return changed
	}
	if len(a.professionalPending.paths) == 0 {
		a.professionalPendingSetBaseline()
		return changed
	}
	present := make(map[string]bool, len(files))
	for _, file := range files {
		if file.Staged || file.Unstaged || file.HasMergeConflicts || file.JJConflict || file.Resolved {
			present[file.Path] = true
		}
	}
	for path := range a.professionalPending.paths {
		if !present[path] {
			delete(a.professionalPending.paths, path)
			changed = true
		}
	}
	if len(a.professionalPending.paths) == 0 {
		a.professionalPending.paths = nil
	}
	return changed
}

func (a *app) professionalPendingPathsForFiles(files []repository.File) map[string]bool {
	if !a.professionalPendingIndependent() || !a.professionalPendingBaselineCurrent() ||
		len(a.professionalPending.paths) == 0 {
		return nil
	}
	present := make(map[string]bool, len(files))
	for _, file := range files {
		if file.Staged || file.Unstaged || file.HasMergeConflicts || file.JJConflict || file.Resolved {
			present[file.Path] = true
		}
	}
	selected := make(map[string]bool, len(a.professionalPending.paths))
	for path := range a.professionalPending.paths {
		if present[path] {
			selected[path] = true
		}
	}
	return selected
}

// professionalPendingContains reports whether a path is in the independent
// pending set. It is the interface for row actions, drag/drop and batch moves.
func (a *app) professionalPendingContains(path string) bool {
	if !a.professionalPendingIndependent() || !a.professionalPendingBaselineCurrent() {
		return false
	}
	return a.professionalPending.paths[path]
}

// professionalPendingPaths returns the selected file paths in stable order.
// Callers that need the repository's rename expansion should use
// professionalPendingCommitRequest.
func (a *app) professionalPendingPaths() []string {
	if !a.professionalPendingIndependent() || !a.professionalPendingBaselineCurrent() {
		return nil
	}
	paths := make([]string, 0, len(a.professionalPending.paths))
	for path := range a.professionalPending.paths {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (a *app) professionalSnapshotFile(path string) (repository.File, bool) {
	for _, file := range a.snapshot.Files {
		if file.Path == path {
			return file, true
		}
	}
	return repository.File{}, false
}

// professionalPendingMappedFile gives a file the side chosen by the
// independent pending set. Conflicts stay on their merge side.
func professionalPendingMappedFile(file repository.File, pending bool) repository.File {
	if file.HasMergeConflicts || file.JJConflict {
		return file
	}
	if pending {
		file.Staged = true
		file.Unstaged = false
	} else {
		file.Staged = false
		file.Unstaged = true
	}
	return file
}

func (a *app) professionalPendingMappedFiles(files []repository.File) []repository.File {
	pending := a.professionalPendingPathsForFiles(files)
	mapped := make([]repository.File, len(files))
	for index, file := range files {
		mapped[index] = professionalPendingMappedFile(file, pending[file.Path])
	}
	return mapped
}

func (a *app) professionalPendingMoveFiles(files []repository.File, pending bool) error {
	paths := make([]string, 0, len(files))
	for _, file := range files {
		paths = append(paths, file.Path)
	}
	return a.professionalPendingMovePaths(paths, pending)
}

func (a *app) professionalPendingSnapshotFiles() []repository.File {
	var files []repository.File
	for _, file := range a.snapshot.Files {
		if a.professionalPendingContains(file.Path) {
			files = append(files, file)
		}
	}
	return files
}

// professionalPendingToggleFile moves one whole file between Changes and
// Pending for row buttons, keyboard shortcuts and command paths. It refuses
// partial files, conflicts and stale line selections without touching Git.
func (a *app) professionalPendingToggleFile(file repository.File, pending bool) {
	if !a.professionalPendingIndependent() || a.actionBusy || a.session == nil {
		return
	}
	if _, selected := a.selectedLineCount(); selected {
		a.notify("", tr("Keep the line selection"), tr("Use the diff actions to stage or unstage the selected lines."))
		return
	}
	if file.HasMergeConflicts || file.JJConflict || file.Resolved {
		a.notify("", tr("Resolve this conflict first"),
			tr("Use the conflict actions to choose a side or mark it resolved."))
		return
	}
	if pending && file.Staged && file.Unstaged {
		a.askConfirm(confirmRequest{
			title:        "Partly staged file",
			message:      file.Path,
			detail:       tr("This file has staged and unstaged changes. Independent pending commits whole files, so use Git index mode for this file or stage/unstage selected lines in the diff."),
			confirmLabel: "Use Git index mode",
			run:          a.professionalPendingEnterIndexMode,
		})
		return
	}
	if err := a.professionalPendingTogglePath(file, pending); err != nil {
		a.notify("warning", tr("Cannot change pending selection"), err.Error())
	}
}

// professionalPendingMovePaths adds or removes paths from the independent
// pending set in one UI-thread update. It never calls Git. The whole batch is
// rejected if any added path is a conflict or partly staged file.
func (a *app) professionalPendingMovePaths(paths []string, pending bool) error {
	if !a.professionalPendingIndependent() {
		return errProfessionalPendingUnavailable
	}
	if a.actionBusy {
		return fmt.Errorf("%s", tr("Wait for the current repository action to finish."))
	}
	if a.professionalPendingPruneForFiles(a.snapshot.Files) {
		a.changeRowsMemo = changeRowsMemo{}
		redraw()
	}
	seen := make(map[string]bool, len(paths))
	validated := make([]repository.File, 0, len(paths))
	for _, path := range paths {
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		file, ok := a.professionalSnapshotFile(path)
		if !ok {
			return fmt.Errorf("%s", tr("This file is no longer changed. Refresh and choose again."))
		}
		if file.HasMergeConflicts || file.JJConflict || file.Resolved {
			return fmt.Errorf("%s", tr("Resolve this conflict first"))
		}
		if pending && file.Staged && file.Unstaged {
			return fmt.Errorf("%s", tr("Partly staged files need Git index mode or selected-line staging."))
		}
		if !file.Staged && !file.Unstaged && !file.HasMergeConflicts && !file.JJConflict && !file.Resolved {
			return fmt.Errorf("%s", tr("This file is no longer changed. Refresh and choose again."))
		}
		validated = append(validated, file)
	}
	if len(validated) == 0 {
		return nil
	}
	if !a.professionalPendingBaselineCurrent() {
		a.professionalPending.paths = nil
		a.professionalPendingSetBaseline()
	}
	if a.professionalPending.paths == nil {
		a.professionalPending.paths = make(map[string]bool)
	}
	for _, file := range validated {
		if pending {
			a.professionalPending.paths[file.Path] = true
		} else {
			delete(a.professionalPending.paths, file.Path)
		}
	}
	if len(a.professionalPending.paths) == 0 {
		a.professionalPending.paths = nil
	}
	a.changeRowsMemo = changeRowsMemo{}
	redraw()
	return nil
}

func (a *app) professionalPendingTogglePath(file repository.File, pending bool) error {
	return a.professionalPendingMovePaths([]string{file.Path}, pending)
}

// buildProfessionalPendingRows maps the snapshot's Git-index flags to the
// independent pending set. It reuses the existing row and tree builders by
// giving each file the side that the user's pending selection chose: a
// Git-staged README is still in Changes, while an unstaged example.go in the
// pending set is in Pending.
func (a *app) buildProfessionalPendingRows(files []repository.File) []changeRow {
	rowsFiles := a.visibleReviewFiles(a.professionalPendingMappedFiles(files))
	if a.fileTreeMode {
		return buildChangeTreeRows(rowsFiles, a.fileSearch, a.ignoreUntracked, a.mergeExpanded, a.stagedExpanded,
			a.changesExpanded, a.fileTreeCollapsed)
	}
	return buildChangeRows(rowsFiles, a.fileSearch, a.ignoreUntracked, a.mergeExpanded, a.stagedExpanded,
		a.changesExpanded)
}

func (a *app) professionalPendingCanCommit() bool {
	if !a.professionalPendingIndependent() {
		return false
	}
	if a.professionalCommitLocked() || !a.canMutateGitWorkspace() || strings.TrimSpace(a.commitSummary) == "" {
		return false
	}
	if a.professionalAmend && !a.professionalAmendAvailable() {
		return false
	}
	_, blocker := a.professionalPendingCommitRequest(false, a.professionalAmend && a.professionalAmendAvailable())
	return blocker == ""
}

// professionalPendingCommitRequest validates the current pending selection
// and returns the exact request the repository will execute. The second
// result is a user-facing reason when the selection cannot be committed.
func (a *app) professionalPendingCommitRequest(skipHooks, amend bool) (repository.SelectedCommitRequest, string) {
	if _, ok := a.professionalPendingCapability(); !ok {
		return repository.SelectedCommitRequest{}, tr("Independent pending changes are unavailable for this repository.")
	}
	if !a.professionalPendingIndependent() {
		return repository.SelectedCommitRequest{}, tr("Independent pending changes are unavailable for this repository.")
	}
	if !a.professionalPendingBaselineCurrent() {
		return repository.SelectedCommitRequest{}, tr("The pending selection is out of date. Review the changed files and choose again.")
	}
	if len(a.professionalPending.paths) == 0 {
		return repository.SelectedCommitRequest{}, tr("Choose at least one pending file to commit.")
	}
	if a.actionBusy || a.commitBlockedByOperation() || a.mergeInProgress() || a.snapshot.OperationState != nil {
		return repository.SelectedCommitRequest{}, tr("Finish or abort the current operation before committing selected files.")
	}
	if hasConflictedFiles(a.snapshot.Files) {
		return repository.SelectedCommitRequest{}, tr("Resolve merge conflicts before committing selected files.")
	}
	if amend && !a.professionalAmendAvailable() {
		return repository.SelectedCommitRequest{}, tr("Cannot amend the latest commit in this state.")
	}
	if !skipHooks && len(a.activeCommitHooks(a.snapshot.Branch)) > 0 {
		return repository.SelectedCommitRequest{}, tr("This repository has app hooks. Switch to Git index mode to commit, or explicitly commit without hooks.")
	}

	paths := make([]string, 0, len(a.professionalPending.paths)*2)
	seen := make(map[string]bool, len(a.professionalPending.paths)*2)
	selected := make([]string, 0, len(a.professionalPending.paths))
	for path := range a.professionalPending.paths {
		selected = append(selected, path)
	}
	sort.Strings(selected)
	for _, path := range selected {
		file, ok := a.professionalSnapshotFile(path)
		if !ok || (!file.Staged && !file.Unstaged && !file.HasMergeConflicts && !file.JJConflict && !file.Resolved) {
			return repository.SelectedCommitRequest{}, tr("The pending selection is out of date. Review the changed files and choose again.")
		}
		if file.HasMergeConflicts || file.JJConflict || file.Resolved {
			return repository.SelectedCommitRequest{}, tr("Resolve merge conflicts before committing selected files.")
		}
		if file.Staged && file.Unstaged {
			return repository.SelectedCommitRequest{}, tr("Partly staged files need Git index mode or selected-line staging.")
		}
		for _, name := range []string{file.Path, file.PreviousPath} {
			if name != "" && !seen[name] {
				seen[name] = true
				paths = append(paths, name)
			}
		}
	}
	sort.Strings(paths)
	return repository.SelectedCommitRequest{
		Summary:        strings.TrimSpace(a.commitSummary),
		Description:    strings.TrimSpace(a.commitBody),
		Paths:          paths,
		Amend:          amend,
		SkipHooks:      skipHooks,
		ExpectedHead:   a.snapshot.HeadHash,
		ExpectedBranch: a.professionalCurrentBranch(),
	}, ""
}

// afterProfessionalPendingCheck mirrors afterStagedCheck for the selected
// paths. It never inspects or changes the real index.
func (a *app) afterProfessionalPendingCheck(paths []string, commit func()) {
	checker, ok := a.session.(repository.SelectedCommitRiskSession)
	if !ok {
		commit()
		return
	}
	if a.actionBusy || a.commitChecking {
		return
	}
	a.commitChecking = true
	generation := a.generation
	ctx := a.repositoryWork.Context()
	go func() {
		defer a.recoverBackground()
		risks, err := checker.SelectedCommitRisks(ctx, paths)
		a.update(func() {
			if generation != a.generation {
				return
			}
			a.commitChecking = false
			if err != nil || len(risks) == 0 {
				commit()
				return
			}
			a.askConfirm(confirmRequest{
				title:        "Check before committing",
				message:      "The selected changes may hold something that should not be committed. Once pushed, it is hard to remove from history.",
				confirmLabel: "Commit anyway",
				destructive:  true,
				notice:       func() confirmNotice { return confirmNotice{items: commitRiskList(risks), warn: true} },
				run:          commit,
			})
		})
	}()
}
