package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func (a *app) classicHistoryView() {
	ui.Watch(uiRevision().Get, func(_, _ int) {
		// History opens on the branch checked out, and follows a checkout
		// while it holds that default.
		a.keepCommitFilterDefault(sectionHistory)
	})
	a.collapsibleContentPaneSplit(&a.filePaneWidth, &a.workspacePaneCollapsed[sectionHistory],
		"Expand list pane", a.classicHistoryListPane, a.commitDetailPane)
}

func (a *app) classicHistoryListPane() {
	islandCard(ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.Padding(12))).Children(func() {
		a.classicHistoryListHeader()
		a.commitSelectionBar()
		ui.Show(live(func() bool { return len(a.visibleCommits()) > 0 }), func() {
			ui.DynamicOn(live(func() string { return a.historyFilter.err }), func(err string) {
				if err != "" {
					ui.Text(err).Style(s.TextColor(s.Palette.Danger), s.SingleLine(true)).Tooltip(err)
				}
			})
			a.commitWindowBar(sectionHistory)
			ui.DynamicOn(live(a.historyRowsFace), func(face commitRowsFace) {
				a.commitListElement(func(commit repository.Commit, row ui.ListRow) {
					a.classicHistoryRow(commit, row, face.compact)
				})
			})
			a.commitListFooter(sectionHistory)
		}, func() {
			a.commitEmptyView(sectionHistory)
		})
	})
}

func (a *app) classicHistoryRow(commit repository.Commit, row ui.ListRow, compact bool) {
	marked := live(func() bool { return a.markedBaseCommit.Hash != "" && a.markedBaseCommit.Hash == commit.Hash })
	element := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), restyled(func(t *ui.Theme) s.Attr {
		padding := s.Padding(8, 8+scrollbarGutter(t), 8, 8)
		if compact {
			padding = s.Padding(6, 8+scrollbarGutter(t), 6, 8)
		}
		if marked() {
			return s.Of(padding, s.Background(t.Warning.Alpha(0.12)), s.BorderWidth(1),
				s.BorderColor(t.Warning.Alpha(0.55)), s.Radius(t.Radius))
		}
		return padding
	}))
	element.Children(func() {
		a.commitSelectionCheckbox(commit)
		if compact {
			// One line: the subject, then who, at the right.
			a.commitSubjectText(commit, row, s.Grow(1))
			jjCommitMarks(commit, commitMetaStyle(row), row.Selected)
			ui.Show(marked, func() { rowBadge(tr("Rebase base"), row.Selected) })
			ui.Text(commit.AuthorName).Style(commitMetaStyle(row), s.SingleLine(true), s.Width(130), s.NoShrink(true))
			return
		}
		a.authorAvatarSized(commit, a.avatarSize)
		a.commitRowText(commit, row, func() {
			ui.Show(marked, func() { rowBadge(tr("Rebase base"), row.Selected) })
		})
		a.commitDiffStatBlocks(commit, row.Selected)
	})
	a.commitRowInput(element, commit, row, func(m *ui.Menu, services uiServices) {
		a.commitRowMenu(m, commit, services)
	})
}

func (a *app) classicHistoryListHeader() {
	filtered := func() bool { return a.historyFilter.narrows() }
	ui.Column().Style(s.Gap(6)).Children(func() {
		header := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4))
		size := header.Size()
		header.Children(func() {
			a.commitModeButton(func() bool {
				width := size.Get().Width
				return width > 0 && width < historyHeaderNameWidth
			})
			type status struct{ filtered, loading, failed, room bool }
			ui.DynamicOn(live(func() status {
				return status{filtered(), a.historyFilter.loading, a.historyFilter.err != "", headerHasRoomForCount(size)}
			}), func(state status) {
				switch {
				case !state.room:
				case !state.filtered:
				case state.loading:
					afterDelay(func() { ui.Spinner().Label(tr("Searching commits")) })
				case !state.failed:
					commitCountBadge(func() (int, bool) {
						return a.historyFilter.base + len(a.historyFilter.matches), a.historyFilter.more
					})
				}
			})
			rebase := headerAction{
				rank: 5,
				show: a.canMutateGitWorkspace,
				button: func() {
					commitHeaderButton("Open Rebase TODO", "Start or inspect a real Git rebase plan", rebaseIcon, a.openRebaseWorkspace)
				},
				menu: menuAction("Open Rebase TODO", nil, a.openRebaseWorkspace),
				icon: rebaseIcon,
			}
			changes := headerAction{
				rank: 3,
				show: a.historyChangesAvailable,
				button: func() {
					commitHeaderButton(historyChangesLabel, "Find text added or removed in commit history", fileCodeIcon, func() {
						a.openHistoryChanges(nil)
					})
				},
				menu: menuAction(historyChangesLabel, nil, func() { a.openHistoryChanges(nil) }),
				icon: fileCodeIcon,
			}
			headerActions([]headerAction{
				refreshAction(a.repositoryRefresh("Refresh commits", "Reload the commit list"), 1),
				rebase,
				a.commitSelectionAction(2),
				rowStyleAction(4, func() bool { return a.settings.HistoryRowsCompact }, a.toggleHistoryRows),
				changes,
				filterAction("Search and filter the commit list", filtered, func() { a.openCommitFilter(sectionHistory) }),
			}, nil, func() { paneCollapseButton(&a.workspacePaneCollapsed[sectionHistory], "Collapse list pane") })
		})
		filterBadgeRow(func() []string {
			if filtered() {
				return commitFilterParts(a.historyFilter.applied)
			}
			return nil
		}, func() {
			clearFilterButton("Clear every filter and show all commits", func() { a.clearCommitFilter(sectionHistory) })
		})
		// Clearing the filter drops the default of the checked-out branch:
		// the list is every branch's commits, and the page says so.
		ui.Show(live(func() bool {
			return !a.jjMode() && !filtered() && !a.historyFilter.defaulted && !a.historyFilter.pending && a.snapshot.Branch != ""
		}), func() {
			ui.Row().Children(func() {
				pillBadge(tr("All branches")).Style(onBackground(), s.TextColor(s.Palette.AccentText)).
					Tooltip(tr("Showing the commits of every branch. Filter by branch to narrow the list."))
			})
		})
	})
}
