package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// professionalFileDetailsViewWithConflicts keeps the professional detail pane
// on the conflict controls without disturbing ordinary diffs. Classic layout
// keeps the established pane unchanged.
func (a *app) professionalFileDetailsViewWithConflicts() {
	if a.settings.ClassicLayout {
		a.professionalFileDetailsView()
		return
	}
	a.ensureProfessionalChangesDiffLayout()
	type choice struct {
		change changeRow
		valid  bool
	}
	selected := live(func() choice {
		change, ok := a.detailChange()
		return choice{change, ok}
	})
	type wanted struct {
		choice
		unread bool
	}
	ui.Watch(live(func() wanted { return wanted{selected(), a.diffKey == "" && !a.fileEditing} }), func(current, _ wanted) {
		a.syncFileEdit(current.change.diffFile())
		if !a.fileEditing {
			a.requestFileDiff()
			a.followBlame()
			a.followBlameTab()
		}
	})
	ui.Column().Label(tr("File details")).Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.Background(s.Palette.Background), s.Padding(6, 10), s.Overflow(s.Clip)).Children(func() {
		ui.DynamicOn(selected, func(current choice) {
			if !current.valid {
				a.emptyRegion("empty-file-details", tr("Select a changed file"),
					ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
					ui.Text(tr("Select a changed file")).Style(s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			a.changedFileHeader(current.change)
			if current.change.file.HasMergeConflicts {
				ui.DynamicOn(live(func() bool { return a.fileEditing }), func(editing bool) {
					if editing {
						a.changedFileBody(current.change.file)
						return
					}
					a.professionalConflictPane()
				})
				return
			}
			a.changedFileBody(current.change.file)
		})
	})
}

// professionalConflictPane keeps every conflict capability in one place while
// letting the professional toolbar show the three Git stages directly.
func (a *app) professionalConflictPane() {
	window := ui.Current()
	type content struct {
		loading, resolver, whole, compare, guided bool
		stage                                     int
		err                                       string
		state                                     *conflictState
		view                                      *editor.State
		sides                                     *conflictSides
	}
	ui.DynamicOn(live(func() content {
		return content{loading: a.diffLoading, resolver: a.conflictResolverActive(), whole: a.conflictLeftTabs(),
			compare: a.conflictReview, guided: normalizeConflictActionStyle(a.settings.ConflictActionStyle) == conflictActionStyleGuided,
			stage: a.conflictStageTab, err: a.diffError, state: a.conflictState, view: a.conflictView, sides: a.conflictSides}
	}), func(current content) {
		switch {
		case current.loading:
			loadingPane("Loading conflict", "Loading conflict…")
			return
		case current.err != "":
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(conflictIcon).Style(s.FontSize(24), s.TextColor(s.Palette.Danger))
				ui.Text(tr("The conflicted file could not be read.")).Style(s.FontWeight(s.Bold))
				ui.Text(current.err).Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
				navButton(tr("Try again")).OnClick(handler(a.beginDiff))
			})
			return
		}
		if current.sides != nil || current.state != nil && current.view != nil {
			a.professionalConflictToolbar()
		} else {
			a.conflictStageSelector()
		}
		if current.guided {
			a.guidedConflictStageGuide()
		}
		a.replayedConflictBanner()
		switch {
		case current.resolver:
			a.conflictResolverPane()
		case current.sides != nil && current.whole:
			a.conflictSidesPane()
		case a.conflictStagePane():
		case current.sides != nil:
			a.conflictSidesPane()
		case current.state == nil || current.view == nil:
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("No textual conflict")).Style(s.TextColor(s.Palette.TextMuted))
			})
		case current.compare:
			a.conflictSaveStatus()
			a.conflictReviewPane()
		default:
			a.conflictSaveStatus()
			a.followPanelTheme(&current.view.Theme, current.view.Refresh)
			marked := editor.View(current.view).Style(s.Grow(1))
			a.keyboardPane("conflict-editor", marked).Label(tr("Conflict content"))
			a.takeConflictUndoKey(marked)
			type markers struct {
				theme                   *ui.Theme
				selected, count, scroll int
				version                 uint64
			}
			ui.Watch(live(func() markers {
				return markers{window.Theme(), current.state.selected, len(current.state.regions), a.conflictScrollTo, current.view.Buffer.Version()}
			}), func(state, _ markers) {
				current.view.LineBackgrounds = current.state.lineBackgrounds(state.theme)
				if state.scroll >= 0 {
					current.view.ScrollTo(state.scroll)
					a.conflictScrollTo = -1
				}
			})
		}
	})
}

// professionalConflictToolbar keeps the stage tabs direct so Base, Current,
// Incoming and Result stay reachable at the 487-wide professional detail pane.
func (a *app) professionalConflictToolbar() {
	if a.conflictSides != nil {
		a.professionalConflictSidesToolbar()
		return
	}
	state := a.conflictState
	row, compact, _ := a.conflictToolbarRow()
	row.Style(s.Padding(8, 8))
	row.Children(func() {
		type presentation struct {
			compact, left, busy bool
			tab                 int
			style               string
			selected, regions   int
			undo                int
			canUndo             bool
		}
		ui.DynamicOn(live(func() presentation {
			return presentation{compact(), a.conflictLeftTabs(), a.actionBusy, a.conflictStageTab,
				string(a.settings.ConflictActionStyle), state.selected, len(state.regions), len(state.undo), a.conflictResolverCanUndo()}
		}), func(layout presentation) {
			a.smallToolbarActions = true
			defer func() { a.smallToolbarActions = false }()
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.End), s.GapX(10), s.GapY(8), s.Wrap(true)).Children(func() {
				count := len(state.regions)
				region, hasRegion := state.current()
				var navigation []actionControl
				if count > 0 {
					navigation = []actionControl{
						{label: "Previous conflict", shortcut: "Shift+F7", description: "Select the conflict above", icon: chevronUpIcon,
							disabled: state.selected == 0, disabledReason: "Already at the first conflict.", run: func() { a.moveConflictSelection(-1) }},
						{label: "Next conflict", shortcut: "F7", description: "Select the conflict below", icon: chevronDownIcon,
							disabled: state.selected == count-1, disabledReason: "Already at the last conflict.", run: func() { a.moveConflictSelection(1) }},
					}
				}
				apply := a.inlineConflictApplyActions(state, region, hasRegion)
				resolver := a.conflictResolverActive()
				resolveLabel := "Resolve"
				if resolver && count > 0 {
					resolveLabel = trf("Resolve hunk %d / %d", state.selected+1, count)
				}
				mark := a.markResolvedAction()
				badge := func() {
					if count == 0 {
						ui.Row().Style(s.Padding(0, 6), cornerRadius(999), s.Background(s.Palette.Success), s.NoShrink(true)).Children(func() {
							ui.Text(tr("No conflict markers")).Style(smallText(2), s.SingleLine(true), themed(func(t *ui.Theme) s.Attr {
								return s.TextColor(conflictSuccessBadgeText(t))
							}))
						})
					} else {
						label := trf("Conflict %d of %d", state.selected+1, count)
						pillBadge(trf("%d / %d", state.selected+1, count)).Label(label).Tooltip(label).
							Style(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff")))
					}
				}
				if layout.compact {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Label(tr("Hunk") + " group").Children(func() {
						if len(navigation) > 0 {
							renderActionControl(actionControl{label: "Hunk", visibleLabel: "Hunk", icon: historyIcon, small: true,
								description: "Show this action group with labels and unavailable reasons", menu: navigation}, true)
						} else {
							ui.Text(tr("Hunk")).Style(s.SingleLine(true))
						}
						badge()
					})
					conflictToolbarGroup(a.conflictViewGroupLabel(), a.conflictStageSelector)
					var direct, overflow []actionControl
					for _, action := range apply {
						switch action.label {
						case "Use current", "Use incoming", "Undo resolution":
							direct = append(direct, action)
						default:
							overflow = append(overflow, action)
						}
					}
					reset := a.conflictResetAction(state)
					conflictToolbarGroup(resolveLabel, func() {
						for _, action := range direct {
							a.conflictActionButtonWithLabels(action, action.label != "Undo resolution")
						}
						if len(overflow) > 0 {
							renderActionControl(actionControl{
								label: "More conflict actions", visibleLabel: "More", icon: moreIcon, small: true,
								description: "Show the other ways to resolve this conflict", menu: overflow,
							}, false)
						}
					})
					conflictToolbarGroup("Action", func() {
						a.conflictActionButton(mark)
						if resolver {
							a.conflictActionButtonWithLabels(reset, false)
						}
					})
					return
				}
				conflictToolbarGroup("Hunk", func() {
					badge()
					if count > 0 {
						a.conflictActionToolbar("Conflict navigation", navigation)
					}
				})
				conflictToolbarGroup(a.conflictViewGroupLabel(), a.conflictStageSelector)
				conflictToolbarGroup(resolveLabel, func() { a.conflictActionToolbar("Conflict apply actions", apply) })
				ui.Spacer()
				conflictToolbarGroup("Action", func() {
					a.conflictActionButton(mark)
					if resolver {
						a.conflictActionButtonWithLabels(a.conflictResetAction(state), false)
					}
				})
			})
		})
	})
}

func (a *app) professionalConflictSidesToolbar() {
	sides := a.conflictSides
	row, compact, _ := a.conflictToolbarRow()
	row.Style(s.Padding(8, 8))
	row.Children(func() {
		type presentation struct {
			compact, left, busy bool
			tab                 int
			style               string
		}
		ui.DynamicOn(live(func() presentation {
			return presentation{compact(), a.conflictLeftTabs(), a.actionBusy, a.conflictStageTab,
				string(a.settings.ConflictActionStyle)}
		}), func(layout presentation) {
			a.smallToolbarActions = true
			defer func() { a.smallToolbarActions = false }()
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.End), s.GapX(10), s.GapY(8), s.Wrap(true)).Children(func() {
				reason := a.conflictMutationReason()
				applyActions := []actionControl{
					{label: "Use current", description: "Resolve with the current side", icon: useCurrentIcon,
						disabled: reason != "", disabledReason: reason, run: func() { a.resolveConflictFile(sides.file, true) }},
					{label: "Use incoming", description: "Resolve with the incoming side", icon: useIncomingIcon,
						disabled: reason != "", disabledReason: reason, run: func() { a.resolveConflictFile(sides.file, false) }},
				}
				if a.conflictLeftTabs() {
					applyActions[0].visibleLabel, applyActions[0].textOnly = "Keep HEAD", true
					applyActions[1].visibleLabel, applyActions[1].textOnly = "Take Incoming", true
				}
				markResolved := a.markResolvedAction()
				badge := func() {
					pillBadge(tr(conflictStatusLabel(sides.file.Status))).Style(s.Background(s.Palette.Danger), s.TextColor(s.Hex("#ffffff")))
				}
				if layout.compact {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Label(tr("Hunk") + " group").Children(func() {
						ui.Text(tr("Hunk")).Style(s.SingleLine(true))
						badge()
					})
					conflictToolbarGroup(a.conflictViewGroupLabel(), a.conflictStageSelector)
					conflictToolbarGroup("Resolve", func() { a.conflictActionToolbar("Whole-file conflict actions", applyActions) })
					conflictToolbarGroup("Action", func() { a.conflictActionButton(markResolved) })
					return
				}
				conflictToolbarGroup("Hunk", badge)
				conflictToolbarGroup(a.conflictViewGroupLabel(), a.conflictStageSelector)
				conflictToolbarGroup("Resolve", func() { a.conflictActionToolbar("Whole-file conflict actions", applyActions) })
				ui.Spacer()
				conflictToolbarGroup("Action", func() { a.conflictActionButton(markResolved) })
			})
		})
	})
}

// professionalMergeStatus spans the shell above the rail and content.
func (a *app) professionalMergeStatus() {
	orange := s.Hex("#f59e0b")
	bar := ui.Row().Label(tr("Merge status")).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(30), s.NoShrink(true),
		s.Align(s.Center), s.Gap(8), s.Padding(0, 10),
		s.Background(s.Palette.Warning.Alpha(0.16)), s.BorderWidth(1), s.BorderColor(orange))
	size := bar.Size()
	bar.Children(func() {
		ui.Icon(conflictIcon).Style(s.FontSize(14), s.TextColor(orange), s.NoShrink(true))
		ui.Show(live(func() bool { return a.snapshot.Operation != "" }), func() {
			ui.Text(live(func() string { return strings.ToUpper(a.snapshot.Operation) })).
				Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.SingleLine(true), s.NoShrink(true))
		})
		ui.Text(live(func() string { return trf("%d unresolved", conflictedFileCount(a.snapshot.Files)) })).
			Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
		ui.Text(live(func() string {
			count := 0
			for _, file := range a.snapshot.Files {
				if file.Staged && !file.HasMergeConflicts && !file.JJConflict {
					count++
				}
			}
			return trf("%d merged", count)
		})).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.MinWidth(0), s.Shrink(1))
		ui.Spacer()
		ui.Show(live(a.hasRestorableFileRecovery), func() {
			rowIconButton(tr("Conflict recovery"), tr("Restore an original unresolved file and its index stages"), softResetIcon, a.openConflictRecovery)
		})
		ui.Show(live(func() bool { return a.operationCan(repository.OperationActionContinue) }), func() {
			disabled := live(func() bool { return a.actionBusy || hasConflictedFiles(a.snapshot.Files) })
			ui.Show(func() bool { return size.Get().Width >= 520 }, func() {
				iconTextButtonState("Continue", "Continue the interrupted operation", continueIcon, false, disabled, a.confirmContinueOperation)
			})
			ui.Show(func() bool { return size.Get().Width < 520 }, func() {
				iconButton("Continue", "Continue the interrupted operation", continueIcon, disabled, a.confirmContinueOperation)
			})
		})
		ui.Show(live(func() bool { return a.operationCan(repository.OperationActionAbort) }), func() {
			iconTextButtonState("Abort", "Abort the interrupted operation", abortIcon, false,
				live(func() bool { return a.actionBusy }), a.confirmAbortOperation)
		})
		navButton(tr("View conflicts")).Tooltip(tr("Show the unresolved conflicts in the file list")).
			OnClick(handler(a.professionalViewConflicts))
	})
}

// professionalConflictSections keeps ordinary changes above the merge work,
// while the existing lists retain their selection and conflict safeguards.
func (a *app) professionalConflictSections(sections changeSections) {
	host := ui.Column().Label(tr("Changes sections")).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	size := host.Size()
	host.Children(func() {
		var applied float32
		ui.Watch(live(func() float32 { return a.changesTopHeight }), func(value, _ float32) {
			if applied != 0 && value != applied {
				a.changesTopAuto = false
			}
		})
		ui.Watch(live(func() float32 { return size.Get().Height }), func(height, _ float32) {
			if a.changesTopAuto && height > 0 {
				next := height / 2
				applied = next
				if a.changesTopHeight != next {
					a.changesTopHeight = next
					redraw()
				}
			}
		})
		paneSplitVerticalInCardLined(&a.changesTopHeight, func() {
			a.changeSectionView("Changes", nil, &a.fileList, a.changesExpanded, changeSectionChanges, true, &professionalChangeSelection)
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(30), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.Padding(2, 8)).Children(func() {
					ui.Text(tr("Merging")).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
					ui.Text(live(func() string { return trf("%d unresolved", conflictedFileCount(a.snapshot.Files)) })).Style(s.TextColor(s.Palette.Danger))
					a.professionalMergeAutoCommitCheckbox()
				})
				a.mergeSectionSplit(sections, func() float32 { return size.Get().Height - a.changesTopHeight - 30 }, 12)
			})
		}).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) professionalViewConflicts() {
	// The previous page's rows can be stale or hide the entire merge section.
	// Prefer a matching conflict and relax only filters that hide the target.
	query := strings.TrimSpace(a.fileSearch)
	var target repository.File
	for _, file := range a.snapshot.Files {
		if !file.HasMergeConflicts {
			continue
		}
		if target.Path == "" {
			target = file
		}
		if (pathMatches(query, file.Path) || pathMatches(query, file.PreviousPath)) &&
			changesFileMatchesStatus(file, a.fileStatusFilter) && !(a.review.filter && a.review.files[file.Path]) {
			target = file
			break
		}
	}
	if target.Path == "" {
		return
	}
	a.workspaceTab = sectionChanges
	a.filePaneCollapsed = false
	a.professionalChangesStashOpen = false
	a.mergeExpanded = true
	if !pathMatches(query, target.Path) && !pathMatches(query, target.PreviousPath) {
		a.fileSearch = ""
	}
	if !changesFileMatchesStatus(target, a.fileStatusFilter) {
		a.fileStatusFilter = changesStatusAll
	}
	if a.review.files[target.Path] {
		a.review.filter = false
	}
	if a.fileTreeMode {
		a.setAllFileTreeDirectories(fileTreeMergeScope, []string{target.Path}, false)
	}
	a.changeRows = a.changeRowsFrom(a.snapshot.Files)
	for index, row := range a.changeRows {
		if row.isFile() && row.merge && row.file.Path == target.Path {
			a.selectedFile = index
			a.changeReveal = &a.mergeList
			a.syncChangesPane()
			a.requestFileDiff()
			break
		}
	}
	redraw()
}
