package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// Keep conflict rendering in its own pane while routing ordinary files to the
// professional diff header. The selected file may change without leaving Changes.
func (a *app) professionalDiffOrConflictDetails() {
	ui.DynamicOn(live(func() bool {
		change, ok := a.detailChange()
		return ok && change.file.HasMergeConflicts
	}), func(conflict bool) {
		if conflict {
			a.professionalFileDetailsViewWithConflicts()
			return
		}
		a.professionalFileDetailsView()
	})
}

// professionalChangedFileHeader keeps the normal Changes toolbar compact while
// retaining the existing editor and conflict-specific controls in those modes.
func (a *app) professionalChangedFileHeader(change changeRow) {
	file := change.file
	ui.DynamicOn(live(func() bool {
		_, editingDiff := a.diffEditing()
		return file.HasMergeConflicts || a.fileEditing || editingDiff
	}), func(special bool) {
		if special {
			a.changedFileHeader(change)
			return
		}
		metadata := a.professionalDiffMetadataState(change)
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(30), s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(changeStatusLetter(change)).Style(s.FontWeight(s.Bold),
				themed(func(t *ui.Theme) s.Attr { return s.TextColor(statusColor(t, file)) }))
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.diffTabStripWith(nil)
				ui.Show(live(func() bool { return !a.diffTabsVisible() }), func() {
					ui.Text(file.Path).Style(s.SingleLine(true)).Tooltip(file.Path)
				})
			})
			professionalDiffMetadataEncoding(metadata)
			// Pending selection is independent from the real Git index.
			ui.DynamicOn(live(func() [2]bool {
				if !a.professionalPendingIndependent() {
					return [2]bool{change.staged, !change.staged}
				}
				indexFile, ok := a.professionalSnapshotFile(file.Path)
				if !ok {
					indexFile = file
				}
				return [2]bool{indexFile.Staged, indexFile.Unstaged}
			}), func(state [2]bool) {
				if state[0] {
					pillBadge(tr("Staged"))
				}
				if state[1] {
					pillBadge(tr("Unstaged"))
				}
			})
			ui.DynamicOn(live(func() [2]int {
				added, deleted := a.lineCounts(file)
				return [2]int{added, deleted}
			}), func(counts [2]int) {
				if counts[0] > 0 || counts[1] > 0 {
					fileDiffStatCounts(file.Path, counts[0], counts[1], false)
				}
			})
			a.expandDiffButton()
		})
		a.blameTabs(func() string { return file.Path })
		a.keyboardBar("options", ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.GapX(3), s.GapY(6), s.Wrap(true)), func() {
			ui.Show(liveBool(func() bool {
				current, ok := a.detailChange()
				return a.diffEditAvailable(file.Path) || a.staleDiff() != nil && ok && diffEditable(current)
			}), func() {
				iconButton("Edit in diff", "Edit the file here, with its changes marked", editIcon, nil, a.startDiffEdit)
			})
			if !file.Deleted {
				a.fileEditorButton(file)
			}
			a.diffWhitespaceButton()
			a.wholeFileButton()
			a.diffLayoutButton()
			a.changedFileHunkNavigationControls()
			a.diffWrapButton()
			flatIconButton("Blame", "Show line blame for this file", blameIcon, 14, 4,
				liveBool(func() bool { return file.Deleted || a.actionBusy || a.session == nil }), a.beginBlame)
			flatIconButton("File history", "Show the history of this file", historyIcon, 14, 4,
				liveBool(func() bool { return a.actionBusy || a.session == nil }), func() { a.findFileHistories(file.Path) })
			a.professionalDiffMore(file)
			ui.Row().Style(s.Align(s.Center), s.Gap(3), s.NoShrink(true)).Children(func() {
				a.exportDiffButton()
				a.fileActionsMenu(file)
			})
		})
		// The side labels belong to the split diff, not to an encoding-only row.
		ui.Show(live(func() bool {
			value := metadata.Get()
			return a.diffSplit && (value.old.encoding != "" || value.new.encoding != "")
		}), func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.GapX(10), s.GapY(4), s.Wrap(true)).Children(func() {
				a.professionalDiffMetadataSides(metadata, change.staged)
			})
		})
		if file.PreviousPath != "" {
			ui.Text(trf("Renamed from %s", file.PreviousPath)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
}

// The popover contains the existing controls, so their state and actions stay
// shared with all other diff views without introducing new application state.
func (a *app) professionalDiffMore(file repository.File) {
	open := ui.NewSignal(false)
	button := navButtonBase().Label(tr("More diff options")).Tooltip(tr("More diff options"))
	button.Style(s.Padding(5), cockpitRadius(0), iconFrame(), classicBevel(true), iconButtonSize(), s.Hover(s.Background(s.Palette.SurfaceHover)))
	button.Children(func() { ui.Text("⋯").Style(s.FontSize(16)) })
	button.OnClick(handler(func() { open.Set(!open.Peek()) }))
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr("More diff options")).Style(s.Padding(8), s.Gap(6))
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
			a.diffWhitespaceButton()
			a.diffWrapButton()
			a.exportDiffButton()
			ui.Show(liveBool(func() bool {
				change, ok := a.detailChange()
				return a.diffEditAvailable(file.Path) || a.staleDiff() != nil && ok && diffEditable(change)
			}), func() {
				iconButton("Edit in diff", "Edit the file here, with its changes marked", editIcon, nil, a.startDiffEdit)
			})
			if !file.Deleted {
				a.fileEditorButton(file)
			}
		})
	})
}
