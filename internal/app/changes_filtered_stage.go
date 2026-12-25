package app

import (
	"context"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// shownSectionFiles are the files of the staged or the changes section that
// the list is showing, and whether a search or a filter leaves some out. The
// header actions and the "a" key act on these: Stage All with "file2" in the
// search box must not stage the files the box hides.
func (a *app) shownSectionFiles(staged bool) (files []repository.File, narrowed bool) {
	query := strings.TrimSpace(a.fileSearch)
	if query == "" && !a.changesFileFiltersActive() {
		return nil, false
	}
	return a.sectionFiles(staged), true
}

// sectionFiles are the files the staged or the changes section lists. A file
// staged in part is in both.
func (a *app) sectionFiles(staged bool) (files []repository.File) {
	query := strings.TrimSpace(a.fileSearch)
	if a.professionalPendingIndependent() {
		pending := a.professionalPendingPathsForFiles(a.snapshot.Files)
		for _, file := range a.snapshot.Files {
			if file.HasMergeConflicts || file.JJConflict {
				continue
			}
			if !pathMatches(query, file.Path) && !pathMatches(query, file.PreviousPath) {
				continue
			}
			mapped := professionalPendingMappedFile(file, pending[file.Path])
			if !changesFileMatchesStatus(mapped, a.fileStatusFilter) {
				continue
			}
			if a.review.filter && a.review.files[file.Path] {
				continue
			}
			if staged {
				if !mapped.Staged {
					continue
				}
			} else if !mapped.Unstaged || (a.ignoreUntracked && !mapped.Tracked) {
				continue
			}
			files = append(files, file)
		}
		return files
	}
	for _, file := range a.visibleReviewFiles(a.snapshot.Files) {
		if file.HasMergeConflicts || file.JJConflict {
			continue
		}
		if !pathMatches(query, file.Path) && !pathMatches(query, file.PreviousPath) {
			continue
		}
		if staged {
			if !file.Staged {
				continue
			}
		} else if !file.Unstaged || (a.ignoreUntracked && !file.Tracked) {
			continue
		}
		files = append(files, file)
	}
	return files
}

// stageAllShown stages every change, or only the files the list shows while a
// search or a filter narrows it.
func (a *app) stageAllShown() {
	files, narrowed := a.shownSectionFiles(false)
	taken := files
	if !narrowed {
		if a.stageAllSkipsConflicts() {
			taken = a.stageableNonConflictFiles()
		} else {
			taken = a.snapshot.Files
		}
	}
	a.beforeStaging(taken, func() { a.stageShown(files, narrowed) })
}

// stageAllSkipsConflicts reports whether Stage All has to steer around
// unresolved conflicts. The professional layout stages through the real Git
// index, where git add -A marks a conflicted file resolved with its markers
// still in it. The classic layout and JJ keep their own behavior.
func (a *app) stageAllSkipsConflicts() bool {
	return !a.settings.ClassicLayout && !a.jjMode() && hasConflictedFiles(a.snapshot.Files)
}

// stageableNonConflictFiles are the files Stage All takes while conflicts are
// unresolved: every file with unstaged changes except the conflicts, which
// wait for their own Resolve or Mark resolved action.
func (a *app) stageableNonConflictFiles() []repository.File {
	files := make([]repository.File, 0, len(a.snapshot.Files))
	for _, file := range a.snapshot.Files {
		if !file.Unstaged || file.HasMergeConflicts || file.JJConflict || file.Resolved {
			continue
		}
		files = append(files, file)
	}
	return files
}

func (a *app) stageShown(files []repository.File, narrowed bool) {
	if a.professionalPendingIndependent() {
		if !narrowed {
			files = a.snapshot.Files
		}
		a.moveProfessionalPendingShown(files, true, narrowed)
		return
	}
	if !narrowed {
		if a.stageAllSkipsConflicts() {
			targets := a.stageableNonConflictFiles()
			if len(targets) == 0 {
				return
			}
			a.beginRepositoryAction("", func(ctx context.Context, s repository.Session) error {
				return requireChangesSession(s).StageFiles(ctx, targets)
			}, func() {
				a.notifyStaged(targets, func() { a.notifyUndoable(tr("Staged all changes")) })
			})
			return
		}
		all := a.snapshot.Files
		a.beginRepositoryAction("", func(ctx context.Context, s repository.Session) error {
			return requireChangesSession(s).StageAll(ctx)
		}, func() {
			a.notifyStaged(all, func() { a.notifyUndoable(tr("Staged all changes")) })
		})
		return
	}
	if len(files) == 0 {
		return
	}
	count := len(files)
	a.beginRepositoryAction("", func(ctx context.Context, s repository.Session) error {
		return requireChangesSession(s).StageFiles(ctx, files)
	}, func() {
		a.notifyStaged(files, func() { a.notifyUndoable(trf("Staged %d matching file%s", count, pluralS(count))) })
	})
}

// notifyStaged reports a stage that Git accepted, after the status was read
// again. git add can succeed and still leave a file unstaged: two names that
// differ only in letter case share one file on a case-insensitive disk, and a
// submodule's own changes are not the parent's to stage. done, the success
// notice, is only for when nothing was left behind.
func (a *app) notifyStaged(files []repository.File, done func()) {
	asked := make(map[string]bool, len(files))
	for _, file := range files {
		if file.Unstaged && !file.HasMergeConflicts {
			asked[file.Path] = true
		}
	}
	left := 0
	for _, file := range a.snapshot.Files {
		if asked[file.Path] && file.Unstaged && !file.HasMergeConflicts {
			left++
		}
	}
	if left == 0 {
		done()
		return
	}
	toast := appToast{
		kind:        "error",
		title:       trf("Not staged: %d files", left),
		description: tr("Git left them unstaged. This happens when names differ only in letter case on this disk, or a submodule has changes of its own."),
		timeout:     12 * time.Second,
	}
	if left < len(asked) {
		toast = a.undoableToast(toast)
	}
	a.pendingToasts = append(a.pendingToasts, toast)
}

// skippedFilesNamed is how many of the files left out a notice names.
const skippedFilesNamed = 5

// notifySkippedFiles reports the files Git could not read while it staged the
// others, which Undo takes back.
func (a *app) notifySkippedFiles(files []string) {
	named := strings.Join(files[:min(len(files), skippedFilesNamed)], "\n")
	if len(files) > skippedFilesNamed {
		named += "\n…"
	}
	a.pendingToasts = append(a.pendingToasts, a.undoableToast(appToast{
		kind:        "error",
		title:       trf("Not staged: %d files", len(files)),
		description: tr("Git could not read these, and staged the others. Change their owner or permissions, then stage again.") + "\n" + named,
		moreActions: []appToastAction{{label: "View log", onAction: a.openGitCommandLog}},
		timeout:     20 * time.Second,
	}))
}

// unstageAllShown is stageAllShown for the staged section.
func (a *app) unstageAllShown() {
	if a.professionalPendingIndependent() {
		files, narrowed := a.shownSectionFiles(true)
		if !narrowed {
			files = a.professionalPendingSnapshotFiles()
		}
		a.moveProfessionalPendingShown(files, false, narrowed)
		return
	}
	files, narrowed := a.shownSectionFiles(true)
	if !narrowed {
		a.beginRepositoryAction("", func(ctx context.Context, s repository.Session) error {
			return requireChangesSession(s).UnstageAll(ctx)
		}, func() { a.notifyUndoable(tr("Unstaged all changes")) })
		return
	}
	if len(files) == 0 {
		return
	}
	count := len(files)
	a.beginRepositoryAction("", func(ctx context.Context, s repository.Session) error {
		return requireChangesSession(s).UnstageFiles(ctx, files)
	}, func() { a.notifyUndoable(trf("Unstaged %d matching file%s", count, pluralS(count))) })
}

// toggleStageAllShown is the "a" key: it unstages what is staged, and stages
// everything when nothing is. With a search or a filter it looks only at the
// files the list shows, so pressing it never reaches the ones that are hidden.
func (a *app) toggleStageAllShown() {
	if a.professionalPendingIndependent() {
		if shown, narrowed := a.shownSectionFiles(true); narrowed {
			if len(shown) > 0 {
				a.unstageAllShown()
				return
			}
			a.stageAllShown()
			return
		}
		if len(a.professionalPendingSnapshotFiles()) > 0 {
			a.unstageAllShown()
			return
		}
		a.stageAllShown()
		return
	}
	if shown, narrowed := a.shownSectionFiles(true); narrowed {
		if len(shown) > 0 {
			a.unstageAllShown()
			return
		}
		a.stageAllShown()
		return
	}
	if hasStagedFiles(a.snapshot.Files) {
		a.unstageAllShown()
		return
	}
	a.stageAllShown()
}

func (a *app) moveProfessionalPendingShown(files []repository.File, pending, narrowed bool) {
	if len(files) == 0 {
		return
	}
	if err := a.professionalPendingMoveFiles(files, pending); err != nil {
		a.notify("warning", tr("Cannot change pending selection"), err.Error())
		return
	}
	title := "Removed all changes from pending commit"
	if pending {
		title = "Added all changes to pending commit"
	}
	if narrowed {
		count := len(files)
		if pending {
			title = trf("Added %d matching file%s to pending commit", count, pluralS(count))
		} else {
			title = trf("Removed %d matching file%s from pending commit", count, pluralS(count))
		}
	}
	a.notify("success", title, "")
}
