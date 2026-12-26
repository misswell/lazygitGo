package app

import (
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// A single-click checkout in the professional drawer can still be refreshing
// when the user asks about the selected branch. Show the requested confirmation
// immediately, but keep it disabled until the checkout has finished and the
// target and repository have been checked again.
func (a *app) waitForProfessionalBranchConfirmation(branch repository.Branch, force bool) bool {
	if !a.actionBusy {
		return false
	}
	if !a.professionalBranchDrawer() || a.session == nil || a.confirm != nil {
		return true
	}
	root, generation, previousBranch := a.snapshot.Root, a.generation, a.snapshot.Branch
	title, message, detail, label := "Fast-forward", branch.Name,
		"This integrates upstream changes and may change branch history or working-tree files. Conflicts may require resolution.", "Continue"
	if force {
		title, message, detail, label = "Force Checkout", trf("Check out %s and discard what is in the way?", branchDisplay(branch)),
			"Uncommitted changes to files the two branches differ in are lost.", "Force checkout"
	}
	var pending *confirmRequest
	a.askConfirm(confirmRequest{
		title: title, message: message, detail: detail, confirmLabel: label, destructive: force,
		disabled: true, checkingLabel: "Wait for the current repository action to finish.",
		fields: func() {
			ui.Watch(live(func() bool { return a.actionBusy }), func(busy, _ bool) {
				if busy || a.confirm != pending {
					return
				}
				a.cancelConfirm()
				if a.generation != generation || a.snapshot.Root != root || a.actionError != "" || !a.professionalBranchDrawer() ||
					(a.snapshot.Branch != previousBranch && a.snapshot.Branch != branch.Name) {
					redraw()
					return
				}
				selected, ok := a.branchAt(a.selectedBranchRow)
				if !ok || selected.Name != branch.Name {
					redraw()
					return
				}
				if force {
					a.confirmForceCheckoutBranch(selected)
				} else {
					a.beginFastForwardBranch(selected)
				}
				redraw()
			})
		},
	})
	pending = a.confirm
	return true
}
