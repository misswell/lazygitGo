package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) professionalAuxBranchRenameForm() {
	busy := func() bool { return a.actionBusy }
	invalid := func() bool {
		return a.actionBusy || strings.TrimSpace(a.renameBranch) == "" || refNameProblem(a.renameBranch) != ""
	}
	islandCard(ui.Column().Style(s.Gap(8), s.Padding(12), s.MinWidth(0), s.NoShrink(true))).Children(func() {
		field := textInput(bind(&a.renameBranch))
		field.AutoFocus()
		field.OnSubmit(handler(func() {
			if !invalid() {
				a.beginRenameBranch()
			}
		}))
		recordedField(field.Element).Label(tr("New branch name")).Style(s.Width(s.Fill), s.MinWidth(0))
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(func() {
			navButton(tr("Cancel")).Disabled(liveBool(busy)).OnClick(handler(func() { a.showRenameForm = false }))
			navPrimaryButton(tr("Rename")).Disabled(liveBool(invalid)).OnClick(handler(a.beginRenameBranch))
		})
		fieldProblem(func() string { return refNameProblem(a.renameBranch) })
	})
}

func (a *app) professionalAuxBranchesPane() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Stretch), s.Gap(8)).Children(func() {
		ui.Show(live(func() bool { return a.showRenameForm }), a.professionalAuxBranchRenameForm)
		a.branchListView()
	})
}
