package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalChangesToolbarHeight float32 = 35
	professionalDefaultGroupHeight   float32 = 32
	professionalCommitBoxHeight      float32 = 225
	professionalCommitBoxMinHeight   float32 = 225
	professionalStashEntryHeight     float32 = 30
	professionalDiffWidthDefault     float32 = 487
)

var (
	professionalSelectedRowBackground = s.Hex("#3c3c3c")
	professionalSelectedRowTextColor  = s.Hex("#cccccc")
)

var professionalChangeSelection = changeSectionSelection{
	active:     (*app).professionalChangesUGitDarkSelection,
	background: professionalSelectedRowBackground,
	text:       professionalSelectedRowTextColor,
}

func (a *app) professionalChangesView() {
	window := ui.Current()
	ui.Watch(uiRevision().Get, func(_, _ int) {
		a.syncChangesPane()
		a.requestReviewedFiles()
		a.seedMergeMessage()
	})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background)).Children(func() {
		a.professionalChangesToolbar()
		ui.Show(live(func() bool { return !a.canMutateGitWorkspace() && len(a.snapshot.Warnings) > 0 }), func() {
			warning := live(func() string { return strings.Join(a.snapshot.Warnings, "\n") })
			ui.Text(warning).Style(s.TextColor(s.Palette.Warning), s.MaxHeight(68)).Tooltip(warning)
		})
		a.professionalChangesFilterBadges()
		ui.Show(live(func() bool { return a.review.mode }), a.reviewFilterRow)
		ui.Show(live(func() bool {
			return a.snapshot.OperationState != nil && (!a.mergeInProgress() || !hasConflictedFiles(a.snapshot.Files) ||
				normalizeConflictActionStyle(a.settings.ConflictActionStyle) == conflictActionStyleGuided)
		}), a.operationContextView)
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			a.professionalChangesBody(window)
			a.professionalStashEntry()
		})
		ui.Show(live(a.canMutateGitWorkspace), func() {
			ui.Column().Label(tr("Commit area")).Style(s.Width(s.Fill), s.Height(professionalCommitBoxHeight),
				s.Shrink(1), s.MinHeight(professionalCommitBoxMinHeight), s.Justify(s.End)).Children(func() {
				a.identityWarningView()
				a.commitBox()
			})
		})
	})
}

func (a *app) professionalChangesToolbar() {
	busy := live(func() bool { return a.actionBusy || a.session == nil })
	toolbar := ui.Row().Label(tr("Changes toolbar")).Style(s.Width(s.Fill), s.Height(professionalChangesToolbarHeight),
		s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Gap(6), s.Padding(0, 8),
		s.Background(s.Palette.Background))
	size := toolbar.Size()
	wide := func() bool { return size.Get().Width >= 980 }
	toolbar.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true), s.When(wide, s.Width(s.Percent(47)))).Children(func() {
			ui.Icon(changesIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent), s.NoShrink(true))
			ui.Text(tr("Changes")).Style(s.FontSize(14), s.FontWeight(s.Bold), s.SingleLine(true), s.NoShrink(true))
			ui.Show(live(func() bool {
				return len(a.snapshot.Files) > 0 && (size.Get().Width >= 400 || strings.TrimSpace(a.fileSearch) == "")
			}), func() {
				count := func() int { return len(a.snapshot.Files) }
				pillBadge(live(func() string {
					if shown := a.shownChangeFiles(); a.changesNarrowed() && shown != count() {
						return fmt.Sprintf("%d / %d", shown, count())
					}
					return fmt.Sprint(count())
				})).Tooltip(live(func() string {
					if shown := a.shownChangeFiles(); a.changesNarrowed() && shown != count() {
						return trf("%d of %d changed files match the search or filters", shown, count())
					}
					return trf("%d changed files", count())
				}))
			})
			a.fileMutationIndicator()
			ui.Show(func() bool { return size.Get().Width >= 520 }, a.professionalChangeSortButton)
		})
		ui.Show(wide, func() {
			flatToggleIconButton("Show files as a flat list", "Show every full file path", diffUnifiedIcon, 14, 5,
				func() bool { return !a.fileTreeMode }, func() { a.fileTreeMode = false })
			flatToggleIconButton("Show files as tree", "Group files by directory", folderIcon, 14, 5,
				func() bool { return a.fileTreeMode }, func() { a.fileTreeMode = true })
		})
		field := searchField(bind(&a.fileSearch))
		field.Placeholder(tr("Search files"))
		a.sectionSearch[sectionChanges] = recordedField(field.Element).Label(tr("Search files")).
			Style(s.Width(190), s.MinWidth(80), s.Shrink(1))
		a.searchNavigationButtons(live(func() bool { return strings.TrimSpace(a.fileSearch) != "" }))
		a.changesFilterPopover()
		a.changesHeaderActions(busy, func() bool { return !wide() })
	})
}

func (a *app) professionalChangesFilterBadges() {
	filterBadgeRow(a.changesFilterParts, func() {
		clearFilterButton("Clear every filter and show all files", a.clearChangesFileFilters)
	})
}

// professionalChangesWorkspace keeps the Changes page flat like UGit while
// retaining the collapsible rail and the remembered list width. Until the user
// drags it, the right diff holds the UGit reference width and the list takes
// the rest of the window.
func (a *app) professionalChangesWorkspace() {
	if a.settings.ClassicLayout {
		a.collapsibleContentPaneSplit(&a.changesPaneWidth, &a.filePaneCollapsed,
			"Expand file list", a.filesView, a.fileDetailsView)
		return
	}
	host := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background))
	size := host.Size()
	if !a.professionalChangesWidthReady {
		a.professionalChangesWidthReady = true
		if a.changesPaneWidth > 0 && a.changesPaneWidth != defaultSidePaneWidth {
			a.professionalChangesWidthDragged = true
			a.professionalChangesPaneWidth = a.changesPaneWidth
		}
	}
	autoWidth := func(available float32) float32 {
		return max(float32(160), min(float32(320), available-260), available-professionalDiffWidthDefault)
	}
	host.Children(func() {
		var applied float32
		ui.Watch(live(func() float32 { return size.Get().Width }), func(available, _ float32) {
			if a.professionalChangesWidthDragged || available <= 0 {
				return
			}
			next := autoWidth(available)
			applied = next
			if a.professionalChangesPaneWidth != next {
				a.professionalChangesPaneWidth = next
				redraw()
			}
		})
		ui.Watch(live(func() float32 { return a.professionalChangesPaneWidth }), func(value, _ float32) {
			if value <= 0 || a.professionalChangesWidthDragged {
				return
			}
			if applied > 0 {
				if diff := value - applied; diff > 0.5 || diff < -0.5 {
					a.professionalChangesWidthDragged = true
					redraw()
				}
			}
		})
		if available := ui.Untrack(size.Get).Width; available > 0 && !a.professionalChangesWidthDragged {
			a.professionalChangesPaneWidth = autoWidth(available)
		}
		collapsiblePaneSplitLane(&a.professionalChangesPaneWidth, &a.filePaneCollapsed,
			"Expand file list", a.filesView, a.professionalRightPane)
	})
}

func (a *app) professionalRightPane() {
	ui.DynamicOn(live(func() bool { return a.professionalChangesStashOpen }), func(open bool) {
		if open {
			a.professionalStashOverlay()
			return
		}
		a.professionalDiffOrConflictDetails()
	})
}

// toggleProfessionalChangesStash replaces only the right-hand detail pane
// with saved work. The changes list and the commit area stay mounted.
func (a *app) toggleProfessionalChangesStash() {
	if a.workspaceTab != sectionChanges || a.jjMode() {
		return
	}
	a.professionalChangesStashOpen = !a.professionalChangesStashOpen
	if a.professionalChangesStashOpen {
		a.syncStashRow()
	}
	redraw()
}

func (a *app) professionalStashOverlay() {
	if a.professionalChangesStashListPct <= 0 {
		a.professionalChangesStashListPct = 50
	}
	ui.Column().Role(ui.RoleRegion).Label(tr("Stashed Changes")).
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Align(s.Center), s.Gap(6), s.Padding(0, 8)).Children(func() {
			ui.Icon(stashIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Text(tr("Stashed Changes")).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			ui.Show(live(func() bool { return len(a.snapshot.Stashes) > 0 }), func() {
				pillBadge(live(func() string { return fmt.Sprint(len(a.snapshot.Stashes)) }))
			})
			ui.Spacer()
			flatIconButton("Return to diff", "Show the selected file diff (Ctrl+H)", closeIcon, 14, 4, nil,
				a.toggleProfessionalChangesStash)
		})
		paneSplitPercent(&a.professionalChangesStashListPct,
			a.professionalStashListPane, a.professionalStashDetailPane).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) professionalStashListPane() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(4, 6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(28), s.NoShrink(true), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(tr("Stashes")).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1))
			listRefreshButton(a.repositoryRefresh("Refresh stashes", "Read the stashes again (F5)"))
		})
		ui.Show(live(func() bool { return len(a.snapshot.Stashes) == 0 }), func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("No stashes")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.Watch(uiRevision().Get, func(_, _ int) {
				row, source := a.selectedStashRow, a.selectedStash
				normalizeFilteredRow(a.visibleStashes(), &a.selectedStashRow, &a.selectedStash)
				if row != a.selectedStashRow || source != a.selectedStash {
					redraw()
				}
			})
			ui.Show(live(func() bool { return len(a.visibleStashes()) == 0 }), func() {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("No stashes")).Style(s.TextColor(s.Palette.TextMuted))
				})
			}, func() {
				a.stashList.Chosen = a.selectStashRow
				list := a.keyboardList(&a.stashList, func() []repository.Stash {
					rows := a.visibleStashes()
					stashes := make([]repository.Stash, 0, len(rows))
					for _, source := range rows {
						stashes = append(stashes, a.snapshot.Stashes[source])
					}
					return stashes
				}, func(stash repository.Stash) repository.Stash { return stash }, a.stashListRow)
				list.Style(s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

func (a *app) professionalStashDetailPane() {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Padding(4, 6)).Children(func() {
		a.stashDetailContent("No stash selected")
	})
}

func (a *app) professionalChangesBody(window *ui.Context) {
	type layout struct {
		empty, filtered, mergePresent, merging bool
		pendingIndependent                     bool
		mergeOpen, stagedOpen, workOpen        bool
		undo                                   string
		mergeCount, stagedCount, workCount     int
	}
	ui.DynamicOn(live(func() layout {
		sections := a.changeSectionsOf(a.changeRows)
		undo := ""
		if record, ok := a.latestUndoableRecord(); ok && len(a.snapshot.Files) == 0 {
			undo = fmt.Sprintf("%s\x00%d", record.Summary, record.FinishedAt)
		}
		return layout{
			empty:              len(a.snapshot.Files) == 0,
			filtered:           sections.mergeCount+sections.stagedCount+sections.changesCount == 0,
			mergePresent:       sections.mergeBase >= 0,
			merging:            a.mergeInProgress(),
			pendingIndependent: a.professionalPendingIndependent(),
			mergeOpen:          a.mergeExpanded,
			stagedOpen:         a.stagedExpanded,
			workOpen:           a.changesExpanded,
			undo:               undo,
			mergeCount:         sections.mergeCount,
			stagedCount:        sections.stagedCount,
			workCount:          sections.changesCount,
		}
	}), func(state layout) {
		switch {
		case state.empty:
			a.changesEmptyPane(ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
				ui.Text(tr("Working tree clean")).Style(s.TextColor(s.Palette.TextMuted))
				if record, ok := a.latestUndoableRecord(); ok && record.FinishedAt != 0 {
					remaining := undoHintWindow - time.Since(time.Unix(record.FinishedAt, 0))
					if remaining > 0 {
						shown := ui.NewSignal(true)
						ui.OnCleanup(safeEvent0(window.After(remaining+100*time.Millisecond, safeEvent0(func() { shown.Set(false) }))))
						ui.Show(shown, func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(8, 0, 0, 0)).Children(func() {
								pillBadge(tr("Ctrl+Z")).Style(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
								ui.Text(trf("Undo %s", record.Summary)).Style(s.SingleLine(true),
									s.TextColor(s.Palette.TextMuted), smallText(1)).Tooltip(record.Summary)
							})
						})
					}
				}
			})
		case state.filtered:
			a.emptyChangesFilterResult()
		default:
			a.professionalChangeSectionsBody(a.changeSectionsOf(a.changeRows), window)
		}
	})
}

func (a *app) professionalChangeSectionsBody(sections changeSections, window *ui.Context) {
	if sections.mergeBase >= 0 || !a.canMutateGitWorkspace() {
		if sections.mergeBase >= 0 && a.mergeInProgress() && a.canMutateGitWorkspace() && !a.settings.ClassicLayout {
			a.professionalConflictSections(sections)
			return
		}
		a.changeSectionsBody(sections)
		return
	}
	host := ui.Column().Label(tr("Changes sections")).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(8))
	host.Children(func() {
		pendingTitle := a.professionalPendingSectionTitle()
		switch {
		case !a.changesExpanded && !a.stagedExpanded:
			a.changeSectionView("Changes", nil, &a.fileList, false, changeSectionChanges, false, &professionalChangeSelection)
			a.changeSectionView(pendingTitle, nil, &a.stagedList, false, changeSectionStaged, false, &professionalChangeSelection)
		case !a.changesExpanded:
			a.changeSectionView("Changes", nil, &a.fileList, false, changeSectionChanges, false, &professionalChangeSelection)
			a.changeSectionView(pendingTitle, nil, &a.stagedList, true, changeSectionStaged, true, &professionalChangeSelection)
		case !a.stagedExpanded:
			a.changeSectionView("Changes", nil, &a.fileList, true, changeSectionChanges, true, &professionalChangeSelection)
			a.changeSectionView(pendingTitle, nil, &a.stagedList, false, changeSectionStaged, false, &professionalChangeSelection)
		default:
			a.professionalChangesSplit(window)
		}
	})
}

func (a *app) professionalChangesUGitDarkSelection(window *ui.Context) bool {
	theme := window.Theme()
	return theme != nil && theme.Dark &&
		a.settings.Theme == "UGit Dark" &&
		!a.settings.ClassicLayout &&
		a.workspaceTab == sectionChanges &&
		!a.jjMode()
}

// professionalPendingSectionTitle names the lower section by the mode in
// force: an independent pending selection is not the Git index.
func (a *app) professionalPendingSectionTitle() string {
	if a.professionalPendingIndependent() {
		return "Pending Changes"
	}
	return "Staged Changes"
}

// The section count already includes search and review filters, even when
// folders are folded. Git's staged flags say nothing about this selection.
func (a *app) professionalPendingMoveButton(fromPending bool, count func() int) {
	ui.DynamicOn(live(a.changesNarrowed), func(filtered bool) {
		label, tip, icon, move := "Stage all changes", "Add all files to pending commit", arrowDownIcon, a.stageAllShown
		if filtered {
			label, tip = "Stage matching changes", "Add matching files to pending commit"
		}
		if fromPending {
			label, tip, icon, move = "Unstage all changes", "Remove all files from pending commit", arrowUpIcon, a.unstageAllShown
			if filtered {
				label, tip = "Unstage matching changes", "Remove matching files from pending commit"
			}
		}
		a.flatActionButton(label, tip, icon, 14, 4, live(func() bool {
			return a.actionBusy || !a.professionalPendingIndependent() || count() == 0
		}), move)
	})
}

func (a *app) professionalChangesSplit(window *ui.Context) {
	host := ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
	size := host.Size()
	host.Children(func() {
		var applied float32
		ui.Watch(live(func() float32 { return a.changesTopHeight }), func(value, _ float32) {
			if applied != 0 && value != applied {
				a.changesTopAuto = false
			}
		})
		type fit struct {
			height  float32
			changes int
			staged  int
		}
		ui.Watch(live(func() fit {
			return fit{size.Get().Height, len(a.changesRows), len(a.stagedRows)}
		}), func(now, _ fit) {
			theme := ui.Untrack(window.Theme)
			row := a.listRowHeight()
			topMin := changeHeaderHeight
			if now.changes > 0 {
				topMin = changeSectionHeight(theme, 1, 1, true, row)
			}
			next := a.changesTopHeight
			if a.changesTopAuto {
				next = now.height / 2
				if now.changes > 0 {
					// UGit's Default group occupies a row above the top list.
					// Splitting the content equally gives that placeholder half
					// its height back to the upper pane.
					next += professionalDefaultGroupHeight / 2
				}
			}
			if limit, known := changeTopLimit(theme, now.height, now.changes, row); known {
				limit = max(limit, topMin)
				next = min(max(next, topMin), limit)
			}
			applied = next
			if a.changesTopHeight != next {
				a.changesTopHeight = next
				redraw()
			}
		})
		paneSplitVerticalInCardLined(&a.changesTopHeight,
			func() {
				a.changeSectionView("Changes", nil, &a.fileList, true, changeSectionChanges, true, &professionalChangeSelection)
			},
			func() {
				a.changeSectionView(a.professionalPendingSectionTitle(), nil, &a.stagedList, true, changeSectionStaged, true, &professionalChangeSelection)
			}).Style(s.Grow(1), s.MinHeight(0))
	})
}

func (a *app) professionalStashEntry() {
	navButtonBase().Label(tr("Stashed Changes")).Tooltip(tr("Open stashed changes")).
		Style(s.Width(s.Fill), s.Height(professionalStashEntryHeight), s.NoShrink(true), s.Align(s.Center), s.Gap(8),
			s.Padding(0, 8), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover))).
		OnClick(handler(a.toggleProfessionalChangesStash)).Children(func() {
		ui.Icon(stashIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Text(tr("Stashed Changes")).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		ui.Show(live(func() bool { return len(a.snapshot.Stashes) > 0 }), func() {
			pillBadge(live(func() string { return fmt.Sprint(len(a.snapshot.Stashes)) }))
		})
		ui.Text("Ctrl+H").Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
	})
}

func (a *app) professionalChangeDoubleClick(change changeRow) func(ui.InputEvent) {
	return func(event ui.InputEvent) {
		if event.Kind != ui.InputPointerDown || event.Button != 0 || event.Clicks != 2 {
			return
		}
		a.professionalToggleChange(change)
	}
}

func (a *app) professionalToggleChange(change changeRow) {
	if a.jjMode() || a.actionBusy || a.session == nil || !a.canMutateGitWorkspace() {
		return
	}
	file, ok := a.professionalSnapshotFile(change.file.Path)
	if !ok {
		file = change.file
	}
	if a.changeBatchOf(change.staged).mode {
		return
	}
	if _, selected := a.selectedLineCount(); selected {
		a.notify("", tr("Keep the line selection"),
			tr("Use the diff actions to stage or unstage the selected lines."))
		return
	}
	if a.professionalPendingIndependent() && a.professionalPendingContains(file.Path) {
		if err := a.professionalPendingTogglePath(file, false); err != nil {
			a.notify("warning", tr("Cannot change pending selection"), err.Error())
		}
		return
	}
	if file.HasMergeConflicts || file.JJConflict || file.Resolved {
		a.notify("", tr("Resolve this conflict first"),
			tr("Use the conflict actions to choose a side or mark it resolved."))
		return
	}
	if a.professionalPendingIndependent() {
		if file.Staged && file.Unstaged {
			a.askConfirm(confirmRequest{
				title:        "Partly staged file",
				message:      file.Path,
				detail:       tr("This file has staged and unstaged changes. Independent pending commits whole files, so use Git index mode for this file or stage/unstage selected lines in the diff."),
				confirmLabel: "Use Git index mode",
				run:          a.professionalPendingEnterIndexMode,
			})
			return
		}
		if err := a.professionalPendingTogglePath(file, true); err != nil {
			a.notify("warning", tr("Cannot change pending selection"), err.Error())
		}
		return
	}
	stage := !change.staged
	if file.Staged && file.Unstaged {
		detail := tr("This file has both staged and unstaged changes. Continuing will stage the remaining unstaged changes as well, so the whole file becomes staged.")
		if !stage {
			detail = tr("This file has both staged and unstaged changes. Continuing will unstage the staged part and keep all changes in the working tree.")
		}
		a.confirmAttention(tr("Change a partly staged file"), file.Path, detail, func() {
			a.beginStageFile(change.file, stage)
		})
		return
	}
	a.beginStageFile(change.file, stage)
}
