package app

import (
	"runtime"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// These are macOS aliases for existing actions. They follow the normal page
// focus and modal guards and yield to customized keys and earlier registrations.
func (a *app) registerProfessionalMacParityKeys(bind keyBinder) {
	if runtime.GOOS != "darwin" || ui.Cmd == ui.Ctrl || !a.professionalShellActive() || a.textFocused() {
		return
	}
	// Focus can change after a window binding is collected. Check again when
	// its callback runs so a text field always owns its modified keystrokes.
	pageBind := bind
	bind = func(mods ui.Modifiers, key ui.Key, def shortcutDefinition, run func()) {
		pageBind(mods, key, def, func() {
			if !a.textFocused() {
				run()
			}
		})
	}
	cmd := cmdShortcutChord()
	if a.professionalWorkspace.treeOpen || a.workspaceTab == sectionCode && a.professionalWorkspace.active {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyT, "workspace/refresh-directory-tree", cmd+"+Shift+T", tr("Refresh files"), func() {
			if a.professionalWorkspace.treeOpen {
				a.refreshProfessionalWorkspaceTree()
			} else if a.workspaceTab == sectionCode && a.professionalWorkspace.active && !a.professionalWorkspace.loading {
				a.refreshProfessionalWorkspace()
			}
		})
	}
	if a.workspaceTab != sectionCode && a.snapshot.Root != "" && !a.location.IsRemote() {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyF, "repository/reveal-in-file-manager", cmd+"+Shift+F", tr("Show in file manager"), func() {
			if a.snapshot.Root != "" && !a.location.IsRemote() {
				path := a.snapshot.Root
				if a.workspaceTab == sectionChanges {
					if change, ok := a.detailChange(); ok && !change.file.Deleted && validCodeManagedPath(change.file.Path) {
						path = a.repositoryPath(change.file.Path)
					}
				}
				revealCodeItemInFolder(path)
			}
		})
	}
	if diff, ok := a.activeDiff(); ok && diff.state != nil {
		if a.branchCommandUsesDefaultKey("diff/Go to the previous diff hunk") {
			a.bindParityShortcut(bind, ui.Cmd, ui.Key3, "diff/previous-hunk-command", cmd+"+3", tr("Go to the previous diff hunk"), func() {
				if shown, ok := a.activeDiff(); ok && shown.state != nil {
					navigateDiffHunk(shown.state, -1)
				}
			})
		}
		if a.branchCommandUsesDefaultKey("diff/Go to the next diff hunk") {
			a.bindParityShortcut(bind, ui.Cmd, ui.Key4, "diff/next-hunk-command", cmd+"+4", tr("Go to the next diff hunk"), func() {
				if shown, ok := a.activeDiff(); ok && shown.state != nil {
					navigateDiffHunk(shown.state, 1)
				}
			})
		}
	}
	if !a.professionalShortcutBranchReady() {
		return
	}
	_, canChangeBranches := a.session.(repository.BranchRemoteSession)
	if canChangeBranches && a.branchCommandUsesDefaultKey("git/Branches/Create a branch") {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyN, "branches/create-command", cmd+"+Shift+N", tr("Create branch"), func() {
			if a.professionalShortcutBranchReady() {
				a.openBranchForm("")
			}
		})
	}
	if a.workspaceTab != sectionCode || a.professionalWorkspaceManagerKey() {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyH, "branches/manage-command", cmd+"+Shift+H", tr("Manage branches"), a.openProfessionalBranchManager)
	}
	if !canChangeBranches || len(a.professionalShortcutBranchTargets()) == 0 {
		return
	}
	if a.branchCommandUsesDefaultKey("git/Branches/Merge into current") {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyM, "branches/merge-choose-command", cmd+"+Shift+M", tr("Merge into current"), func() { a.professionalShortcutChooseBranch(false) })
	}
	if a.branchCommandUsesDefaultKey("git/Branches/Rebase current onto this") {
		a.bindParityShortcut(bind, ui.Cmd|ui.Shift, ui.KeyE, "branches/rebase-choose-command", cmd+"+Shift+E", tr("Rebase onto this"), func() { a.professionalShortcutChooseBranch(true) })
	}
}

// The Code section hosts both a directory browser and the editor. Only the
// browser yields the editor's default Replace shortcut to branch management.
func (a *app) professionalWorkspaceManagerKey() bool {
	return runtime.GOOS == "darwin" && ui.Cmd != ui.Ctrl && a.professionalWorkspace.active &&
		a.professionalShortcutBranchReady() && !a.textFocused() && a.branchCommandUsesDefaultKey("code/replace")
}

func (a *app) professionalShortcutBranchReady() bool {
	if !a.professionalShellActive() || a.actionBusy || a.session == nil || !a.canMutateGitWorkspace() || a.snapshot.Root == "" || a.snapshot.Unborn || a.snapshot.HeadHash == "" || a.snapshot.Operation != "" {
		return false
	}
	if state := a.snapshot.OperationState; state != nil && state.Type != repository.OperationTypeNone {
		return false
	}
	for _, branch := range a.snapshot.Branches {
		if branch.Name == a.snapshot.Branch && branch.Head && !branch.DetachedHead && branch.Name != "" {
			return true
		}
	}
	return false
}

func (a *app) professionalShortcutBranchTargets() []repository.Branch {
	var branches []repository.Branch
	for _, branch := range a.snapshot.Branches {
		if branch.Name != "" && branch.Name != a.snapshot.Branch && !branch.Head && !branch.DetachedHead {
			branches = append(branches, branch)
		}
	}
	return branches
}

// The first dialog only chooses a branch. The existing merge/rebase dialog
// then provides its normal preview and explicit confirmation.
func (a *app) professionalShortcutChooseBranch(rebase bool) {
	if !a.professionalShortcutBranchReady() || a.confirm != nil {
		return
	}
	if _, ok := a.session.(repository.BranchRemoteSession); !ok {
		return
	}
	branches := a.professionalShortcutBranchTargets()
	if len(branches) == 0 {
		return
	}
	placeholder := tr("Choose a branch")
	names := []string{placeholder, a.snapshot.Branch}
	for _, branch := range branches {
		names = append(names, branch.Name)
	}
	chosen := placeholder
	title := "Merge Branch"
	if rebase {
		title = "Rebase Branch"
	}
	var request *confirmRequest
	validTarget := func(value string) bool {
		for _, branch := range a.professionalShortcutBranchTargets() {
			if branch.Name == value {
				return true
			}
		}
		return false
	}
	a.askConfirm(confirmRequest{
		title: title, message: "Choose a branch", confirmLabel: "Continue", disabled: true, settled: true,
		fields: func() {
			selection := bindFunc(func() string { return chosen }, func(value string) {
				chosen = value
				if a.confirm == request {
					request.disabled = !validTarget(value)
					redraw()
				}
			})
			recordedInput(selectField(selection, names)).Label(tr("Branch"))
		},
		run: func() {
			if !a.professionalShortcutBranchReady() || strings.TrimSpace(chosen) == "" || chosen == placeholder {
				return
			}
			if _, ok := a.session.(repository.BranchRemoteSession); !ok {
				return
			}
			for _, branch := range a.professionalShortcutBranchTargets() {
				if branch.Name == chosen {
					if rebase {
						a.confirmRebaseOntoBranch(branch)
					} else {
						a.confirmMergeBranch(branch)
					}
					return
				}
			}
		},
	})
	request = a.confirm
}
