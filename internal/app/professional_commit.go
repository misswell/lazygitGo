package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

const (
	professionalCommitBoxMaxHeight  float32 = 225
	professionalCommitOptionsHeight float32 = 35
	professionalCommitMessageHeight float32 = 100
	professionalCommitActionHeight  float32 = 46
	professionalCommitLastHeight    float32 = 44
)

type professionalCommitAuthor struct {
	name, email string
}

func professionalCommitDraftText(summary, body string) string {
	if body == "" {
		return summary
	}
	return summary + "\n" + body
}

func professionalCommitDraftFields(text string) (summary, body string) {
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return text[:index], text[index+1:]
	}
	return text, ""
}

// professionalCommitBox is the Changes section's compact Git commit area: the
// explicit opt-in push and amend choices above one multiline message, the
// commit button with its author avatar, and the last commit with its
// conditional undo entry. It shares the existing commit checks, hooks, risk
// scan and amend confirmation, and only its own submit may hand a successful
// commit to the existing safe push flow.
func (a *app) professionalCommitBox() {
	a.syncCommitTemplateDraft()
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if a.syncCommitTemplateDraft() {
			a.changed()
		}
	})
	ui.OnCleanup(func() {
		if a.discardUntouchedCommitTemplate() {
			a.templateDraft.initialized = false
		}
	})
	busy := liveBool(a.professionalCommitLocked)
	lastSummary, lastBody := a.commitSummary, a.commitBody
	draft := professionalCommitDraftText(lastSummary, lastBody)
	message := bindFunc(
		func() string {
			if a.commitSummary != lastSummary || a.commitBody != lastBody {
				lastSummary, lastBody = a.commitSummary, a.commitBody
				draft = professionalCommitDraftText(lastSummary, lastBody)
			}
			return draft
		},
		func(text string) {
			if text != draft {
				a.templateDraft.pristine = false
			}
			draft = text
			lastSummary, lastBody = professionalCommitDraftFields(text)
			a.commitSummary, a.commitBody = lastSummary, lastBody
		},
	)
	ui.Column().Style(s.Width(s.Fill), s.Height(professionalCommitBoxMaxHeight),
		s.MinWidth(0), s.MinHeight(professionalCommitBoxMaxHeight),
		s.MaxHeight(professionalCommitBoxMaxHeight), s.NoShrink(true),
		s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(professionalCommitOptionsHeight),
			s.MinHeight(professionalCommitOptionsHeight), s.MaxHeight(professionalCommitOptionsHeight),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.Padding(0, 12)).Children(func() {
			push := ui.Checkbox(bindFunc(
				func() bool { return a.professionalPush && a.professionalPushAvailable() },
				func(on bool) { a.professionalPush = on && a.professionalPushAvailable() },
			), tr("Push to the remote"))
			recordedInput(push).Disabled(liveBool(func() bool {
				return !a.professionalPushAvailable() || a.professionalCommitLocked() || a.commitBlockedByOperation()
			})).Tooltip(live(func() string { return a.professionalPushTooltip() }))

			amend := ui.Checkbox(bindFunc(
				func() bool { return a.professionalAmend && a.professionalAmendAvailable() },
				func(on bool) {
					if on && a.professionalAmendAvailable() && a.discardUntouchedCommitTemplate() {
						a.templateDraft.initialized = false
					}
					a.professionalAmend = on && a.professionalAmendAvailable()
					if !a.professionalAmend {
						a.syncCommitTemplateDraft()
					}
				},
			), tr("Amend commit"))
			recordedInput(amend).Disabled(liveBool(func() bool {
				return !a.professionalAmendAvailable() || a.professionalCommitLocked() || a.commitBlockedByOperation()
			})).Tooltip(tr("Amend the latest commit"))
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(professionalCommitMessageHeight),
			s.MinHeight(professionalCommitMessageHeight), s.MaxHeight(professionalCommitMessageHeight),
			s.NoShrink(true), s.MinWidth(0), s.Padding(0, 12)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(professionalCommitMessageHeight),
				s.MinHeight(professionalCommitMessageHeight), s.MaxHeight(professionalCommitMessageHeight)).Children(func() {
				field := textArea(message).Placeholder(tr("Commit message"))
				field.Disabled(busy)
				recordedField(field.Element).Label(tr("Commit message")).Tooltip(live(func() string {
					return trf("Commits on '%s'", a.professionalBranchLabel())
				})).Style(s.Width(s.Fill), s.Height(professionalCommitMessageHeight),
					s.MinHeight(professionalCommitMessageHeight), s.MaxHeight(professionalCommitMessageHeight),
					s.Padding(6, 36, 6, 10))
				expand := flatIconButton("Write a longer commit message", "Open the commit form with a description", expandIcon, 14, 4,
					a.professionalCommitLocked, a.openProfessionalCommitForm)
				expand.Style(s.Position(s.Absolute), s.Top(6), s.Right(6), s.Width(26), s.Height(26),
					s.Align(s.Center), s.Justify(s.Center))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(professionalCommitActionHeight),
			s.MinHeight(professionalCommitActionHeight), s.MaxHeight(professionalCommitActionHeight),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Padding(0, 12)).Children(func() {
			ui.Box().Style(s.Width(28), s.Height(28), s.NoShrink(true)).Children(func() {
				ui.DynamicOn(live(func() professionalCommitAuthor {
					name, email := a.professionalCommitAuthor()
					return professionalCommitAuthor{name: name, email: email}
				}), func(author professionalCommitAuthor) {
					a.authorAvatar(repository.Commit{AuthorName: author.name, AuthorEmail: author.email}, 28)
				})
			})
			commitText := func() string {
				return trf("Commit to %s", a.professionalBranchLabel())
			}
			commit := navPrimaryButton("")
			// Label names the button for assistive technology; Button("") holds
			// no text, so the child below is what paints the visible branch label.
			commit.Label(live(commitText)).Tooltip(live(func() string {
				if a.commitBlockedByOperation() {
					return trf("A %s is in progress. Use Continue above: it makes the commit for you.", a.snapshot.Operation)
				}
				if a.professionalPendingIndependent() {
					return tr("Commit pending files only")
				}
				return tr("Commit the staged changes")
			})).Disabled(liveBool(func() bool { return !a.professionalCanCommit() })).
				OnClick(handler(a.submitProfessionalCommit))
			commit.Style(s.Grow(1), s.MinWidth(0), s.Height(professionalCommitActionHeight),
				s.MinHeight(professionalCommitActionHeight), s.MaxHeight(professionalCommitActionHeight),
				s.Padding(4, 14), s.Align(s.Center), s.Justify(s.Center))
			commit.Children(func() {
				ui.Text(live(commitText)).Style(s.SingleLine(true))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(professionalCommitLastHeight),
			s.MinHeight(professionalCommitLastHeight), s.MaxHeight(professionalCommitLastHeight),
			s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(8), s.Padding(0, 12)).Children(func() {
			ui.Text(live(func() string {
				commit, ok := a.professionalHeadCommit()
				if !ok {
					return ""
				}
				return relTime(commit.UnixTimestamp)
			})).Style(s.NoShrink(true), s.SingleLine(true), s.TextColor(s.Palette.TextMuted), smallText(1))
			ui.Text(live(func() string {
				commit, ok := a.professionalHeadCommit()
				if !ok {
					return tr("No commits yet")
				}
				return commit.Subject
			})).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(live(func() string {
				if commit, ok := a.professionalHeadCommit(); ok {
					return commit.Subject
				}
				return tr("No commits yet")
			}))
			ui.Show(live(func() bool {
				_, ok := a.professionalUndoableCommit()
				return ok
			}), func() {
				compactTextButton(navButton(tr("Undo"))).
					Tooltip(tr("Undo latest commit and keep changes staged")).
					Disabled(busy).
					OnClick(handler(func() {
						if commit, ok := a.professionalUndoableCommit(); ok {
							a.confirmUndoLatestCommit(commit, repository.ResetSoft)
						}
					}))
			})
		})
	})
}

// resetProfessionalCommit clears the box's own choices and invalidates a push
// continuation belonging to the repository that was open before.
func (a *app) resetProfessionalCommit() {
	a.professionalPush = false
	a.professionalAmend = false
	a.professionalCommitSeq++
	a.professionalPendingReset()
}

// professionalCurrentBranch names the attached branch the box commits on, or
// "" when HEAD is detached or the repository is not ready.
func (a *app) professionalCurrentBranch() string {
	if a.snapshot.Branch == "" {
		return ""
	}
	for _, branch := range a.snapshot.Branches {
		if branch.Head {
			if branch.DetachedHead {
				return ""
			}
			if branch.Name != "" {
				return branch.Name
			}
			return a.snapshot.Branch
		}
	}
	if a.snapshot.HeadBranch != nil {
		if a.snapshot.HeadBranch.DetachedHead {
			return ""
		}
		if a.snapshot.HeadBranch.Name != "" {
			return a.snapshot.HeadBranch.Name
		}
	}
	if a.snapshot.Head != "" {
		return ""
	}
	return a.snapshot.Branch
}

func (a *app) professionalBranchLabel() string {
	if a.snapshot.Branch != "" {
		return a.snapshot.Branch
	}
	return "HEAD"
}

// professionalPushAvailable requires an attached branch and a remote to push
// to, so an explicit check can never turn into a push with nowhere to go.
func (a *app) professionalPushAvailable() bool {
	if a.session == nil || a.jjMode() || !a.canMutateGitWorkspace() {
		return false
	}
	return a.professionalCurrentBranch() != "" && len(a.snapshot.Remotes) > 0
}

func (a *app) professionalPushTooltip() string {
	if len(a.snapshot.Remotes) == 0 {
		return tr("This repository has no remote yet. Add one in Remotes first.")
	}
	if a.professionalCurrentBranch() == "" {
		return tr("Check out a branch to push.")
	}
	return tr("Push the commit to the remote after committing")
}

func (a *app) professionalAmendAvailable() bool {
	if a.session == nil || a.jjMode() || !a.canMutateGitWorkspace() {
		return false
	}
	return a.snapshot.HeadHash != "" && !a.snapshot.Unborn && !a.commitBlockedByOperation()
}

// professionalCommitLocked covers every in-flight or modal state that must not
// start a second commit from the box.
func (a *app) professionalCommitLocked() bool {
	return a.actionBusy || a.commitChecking || a.hooksRun.checking || a.confirm != nil ||
		a.session == nil || a.jjMode()
}

func (a *app) professionalCanCommit() bool {
	if a.professionalCommitLocked() {
		return false
	}
	if a.professionalAmend && !a.professionalAmendAvailable() {
		return false
	}
	if a.professionalPendingIndependent() {
		return a.professionalPendingCanCommit()
	}
	return a.canCommit()
}

// professionalUndoableCommit is the HEAD commit the existing safe undo flow
// accepts, if one is available. It never offers an undo during an operation or
// on a detached HEAD.
func (a *app) professionalUndoableCommit() (repository.Commit, bool) {
	if a.snapshot.HeadHash == "" || a.snapshot.Unborn || a.snapshot.Operation != "" {
		return repository.Commit{}, false
	}
	commit, ok := a.professionalHeadCommit()
	if ok && a.canUndoLatestCommit(commit) {
		return commit, true
	}
	return repository.Commit{}, false
}

func (a *app) professionalHeadCommit() (repository.Commit, bool) {
	if a.snapshot.HeadHash == "" {
		return repository.Commit{}, false
	}
	for _, commits := range [][]repository.Commit{a.snapshot.Commits, a.snapshot.Reflog} {
		for _, commit := range commits {
			if commit.Hash == a.snapshot.HeadHash {
				return commit, true
			}
		}
	}
	return repository.Commit{}, false
}

func (a *app) professionalCommitAuthor() (string, string) {
	if a.userBanner.name != "" || a.userBanner.email != "" {
		return a.userBanner.name, a.userBanner.email
	}
	if commit, ok := a.professionalHeadCommit(); ok {
		return commit.AuthorName, commit.AuthorEmail
	}
	return "", ""
}

func (a *app) openProfessionalCommitForm() {
	if a.professionalCommitLocked() {
		return
	}
	a.openCommitForm(a.professionalAmend && a.professionalAmendAvailable())
}

// professionalCommitPushAllowed binds a push continuation to the repository
// generation, branch and root the user committed on.
func (a *app) professionalCommitPushAllowed(generation uint64, branch, root string) bool {
	if generation != a.generation || a.session == nil || a.jjMode() {
		return false
	}
	if a.snapshot.Root != root || a.professionalCurrentBranch() != branch {
		return false
	}
	return a.professionalPushAvailable()
}

func (a *app) submitProfessionalCommit() {
	if !a.professionalCanCommit() {
		return
	}
	generation := a.generation
	branch := a.professionalCurrentBranch()
	root := a.snapshot.Root
	seq := a.professionalCommitSeq + 1
	a.professionalCommitSeq = seq
	amend := a.professionalAmend && a.professionalAmendAvailable()
	pushAfter := a.professionalPush && a.professionalPushAvailable()
	a.commitStagedWith(false, amend, func() {
		if seq != a.professionalCommitSeq || !pushAfter || !a.professionalCommitPushAllowed(generation, branch, root) {
			return
		}
		a.confirmPush()
	})
}
