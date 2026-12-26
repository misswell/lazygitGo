package app

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// historyShortHash is the eight-character hash UGit shows in the History
// detail header. Short fixture hashes are kept whole rather than padded.
func historyShortHash(commit repository.Commit) string {
	if len(commit.Hash) >= 8 {
		return commit.Hash[:8]
	}
	if len(commit.ShortHash) >= 8 {
		return commit.ShortHash[:8]
	}
	if commit.ShortHash != "" {
		return commit.ShortHash
	}
	return commit.Hash
}

// historyPaneDetailViewState binds History's own detail state to the shared
// file column. Its file finder lives in historyFilter and its file click
// opens the left-hand preview instead of showing an inline diff on the right.
func (a *app) historyPaneDetailViewState() commitDetailViewState {
	state := a.historyCommitDetailViewState()
	state.filesTitle = "Commit files"
	state.fileSearchOpen = &a.historyFilter.fileSearchOpen
	state.fileSearchQuery = &a.historyFilter.fileSearchQuery
	state.fileSearchFocus = &a.historyFilter.fileSearchFocus
	state.openFile = a.openHistoryFilePreview
	return state
}

func (a *app) historyCommitDetailPane(options *professionalHistoryDetailOptions) {
	state := a.historyPaneDetailViewState()
	state.fileNote = options.fileNote
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if commit, ok := a.selectedVisibleCommit(); ok {
			options.update(commit, state)
			if a.requestHistoryDetailReads(commit, state, options.fileType) {
				redraw()
			}
		}
	})
	ui.DynamicOn(live(func() string {
		if commit, ok := a.selectedVisibleCommit(); ok {
			return commit.Hash
		}
		return ""
	}), func(hash string) {
		commit, ok := ui.Untrack(func() commitChoice {
			commit, ok := a.selectedVisibleCommit()
			return commitChoice{commit, ok}
		}).split()
		if !ok || hash == "" {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(tr("Select a commit")).Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		a.historyCommitDetailBody(commit, state, options)
	})
}

func (a *app) requestHistoryDetailReads(commit repository.Commit, state commitDetailViewState, fileType string) bool {
	before := commitDetailReadState(state)
	beforeRows := slices.Clone(*state.fileRows)
	a.requestHistoryCommitMessage(commit)
	if !state.otherRepository {
		a.requestCommitSignature(commit)
	}
	if !commit.IsInternalRecoveryMetadata() {
		state.requestDetails(commit)
		if files := *state.files; files != nil && *state.filesHash == commit.Hash {
			*state.fileRows = a.syncProfessionalHistoryFileRows(state, files, fileType)
			normalizeFileTreeRow(*state.fileRows, state.selectedFileRow, state.selectedFile)
			if at := *state.selectedFile; !a.historyFilter.filePreview.open &&
				at >= 0 && at < len(files) &&
				!*state.filesLoading && *state.filesError == "" {
				state.requestDiff(commit, files[at])
			}
		}
	}
	return before != commitDetailReadState(state) || !slices.Equal(beforeRows, *state.fileRows)
}

func (a *app) historyCommitDetailBody(commit repository.Commit, state commitDetailViewState, options *professionalHistoryDetailOptions) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Gap(8), s.Padding(8, 10), s.Background(s.Palette.Background)).Children(func() {
		// UGit centers the commit and its short hash at the top of the
		// detail pane rather than showing a card title.
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0), s.MaxWidth(s.Percent(100))).Children(func() {
				type titleState struct {
					subject, raw string
					plain        bool
				}
				ui.DynamicOn(live(func() titleState {
					current := commit
					if selected, ok := a.selectedVisibleCommit(); ok && selected.Hash == commit.Hash {
						current = selected
					}
					return titleState{commitSubject(current), current.Subject, a.settings.HideCommitTypeTags}
				}), func(shown titleState) {
					title := a.taggedSubject(shown.subject, nil, smallText(0), []s.Attr{s.FontSize(16), s.FontWeight(s.Bold)}).
						Style(s.TextAlign(s.Center), s.MinWidth(0), s.Shrink(1))
					services := currentServices()
					title.OnPointer(safeEvent(func(event ui.PointerEvent) {
						if event.Kind == ui.PointerPress && event.Button == 0 && event.Clicks == 2 {
							a.notifyCopied(services, "title", shown.raw)
							redraw()
						}
					}))
				})
				if a.canMutateGitWorkspace() && a.commitHistoryEditable(commit) && !a.jjMode() {
					flatIconButton("Edit commit message", "Edit this commit message", editIcon, 13, 3,
						func() bool {
							return a.session == nil || a.actionBusy || a.snapshot.Operation != "" || a.snapshot.Branch == "" || !a.commitHistoryEditable(commit)
						},
						func() { a.openCommitRewordForm(commit) })
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(historyShortHash(commit)).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true)).Selectable()
			})
		})

		// Keep the original direct actions and diff controls available in the
		// professional detail pane, including while the file preview is closed.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.GapX(16), s.GapY(6), s.Wrap(true)).Children(func() {
			a.keyboardBar("history-actions", ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true)), func() {
				a.commitActionBar(commit, a.commitHistoryEditable(commit))
			})
			a.diffViewOptionsWith(a.commitDetailsLayoutControl, true)
		})
		a.customPatchBar()
		a.commitHashRowWith(commit, "Copy commit hash", func() {
			a.commitDescriptionButton(commit, state.message)
			a.commitInfoToggle()
		})
		ui.Show(liveBool(func() bool { return !a.settings.CommitInfoCollapsed }), func() {
			ui.DynamicOn(live(func() string {
				if state.message.hash != commit.Hash {
					return ""
				}
				if strings.TrimSpace(state.message.message.Description) != "" {
					return state.message.message.Description
				}
				if state.message.error != "" {
					return state.message.error
				}
				return ""
			}), func(description string) {
				if strings.TrimSpace(description) == "" {
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(120), s.MinHeight(0), s.Padding(6, 8),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					cornerRadius(4)).Children(func() {
					ui.Text(description).Selectable().Style(s.Width(s.Fill), s.TextColor(s.Palette.Text))
				})
			})

			a.historyCommitMetadata(commit, state, options)

		})

		ui.DynamicOn(live(func() bool { return a.commitFilesCollapsed }), func(collapsed bool) {
			if collapsed {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Text(tr("Commit files")).Style(s.FontWeight(s.Bold))
					ui.Spacer()
					navButton(tr("Expand changed files")).OnClick(handler(func() {
						a.commitFilesCollapsed = false
						redraw()
					}))
				})
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				options.fileColumn(commit, state)
			})
		})
	})
}

func (a *app) historyCommitMetadata(commit repository.Commit, state commitDetailViewState, options *professionalHistoryDetailOptions) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
		if commit.AuthorName != "" || commit.AuthorEmail != "" {
			who := authorIdentity(commit)
			ui.Row().Style(s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Align(s.Center), s.Gap(4)).Children(func() {
				// Keep the picture outside the author button's labelled group,
				// so assistive technology still identifies the avatar itself.
				ui.Box().Style(s.NoShrink(true)).Children(func() {
					a.authorAvatarSized(commit, a.avatarSize)
				})
				// A button's descendants are presentational to assistive
				// technology. Keep this clickable group as a group so the
				// visible author identity remains a separately named text row.
				a.authorCardTrigger(commit, false).Role(ui.RoleGroup).Children(func() {
					ui.Text(who).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1)).Tooltip(who)
				})
			})
		}
		if commit.UnixTimestamp != 0 {
			ui.Text(time.Unix(commit.UnixTimestamp, 0).Format("2006-01-02 15:04")).
				Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		if !state.otherRepository {
			ui.DynamicOn(live(func() repository.CommitSignature {
				return a.commitSignatures.known[commit.Hash]
			}), func(signature repository.CommitSignature) {
				commitSignaturePill(signature)
			})
		}
		if commit.LinesAdded != 0 || commit.LinesDeleted != 0 || commit.StatsPending {
			ui.Spacer()
			a.commitDiffStatBlocks(commit, func() bool { return false })
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
		if branches := historyBranchRefNames(commit); branches != "" {
			ui.Show(liveBool(func() bool { return options.showBranches }), func() {
				ui.Text(tr("Branches")+": "+branches).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
					s.MinWidth(0), s.Shrink(1)).Tooltip(branches)
			})
		}
		if tags := commit.Tags(); len(tags) > 0 {
			ui.Text(trf("Tags: %s", strings.Join(tags, ", "))).
				Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		ui.DynamicOn(live(func() string {
			if state.filesHash == nil || state.filesLoading == nil || state.filesError == nil || state.files == nil {
				return ""
			}
			if *state.filesHash != commit.Hash || *state.filesLoading || *state.filesError != "" || *state.files == nil {
				return ""
			}
			return trf("%d files", len(*state.files))
		}), func(label string) {
			if label != "" {
				ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	})
}

func (a *app) historyFilePreviewPane() {
	preview := a.historyFilter.filePreview
	commit, file := preview.commit, preview.file
	state := a.historyCommitDetailViewState()
	services := currentServices()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(fileCodeIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
			ui.Text(file.Path).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Grow(1), s.MinWidth(0)).Tooltip(file.Path)
			navButton(tr("Close")).Label(tr("Close file preview")).Tooltip(tr("Close the file diff and return to the commit list")).
				OnClick(handler(a.closeHistoryFilePreview))
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Text(commit.Hash).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
				s.MinWidth(0), s.Shrink(1)).Selectable().Tooltip(commit.Hash)
			flatIconButton("Copy preview commit hash", "Copy the full commit hash", copyIcon, 13, 3, nil, func() {
				a.notifyCopied(services, "commit hash", commit.Hash)
			})
		})
		a.keyboardBar("file-preview-actions", ui.Row().Style(s.Width(s.Fill), s.Align(s.Center),
			s.Gap(4), s.Wrap(true)), func() {
			disabled := liveBool(func() bool { return a.actionBusy || a.commitDiffState == nil || len(a.commitDiffState.Hunks()) == 0 })
			flatIconButton("Previous diff hunk", "Go to the previous diff hunk ([)", chevronUpIcon, 14, 4, disabled,
				func() { navigateDiffHunk(a.commitDiffState, -1) })
			flatIconButton("Next diff hunk", "Go to the next diff hunk (])", chevronDownIcon, 14, 4, disabled,
				func() { navigateDiffHunk(a.commitDiffState, 1) })
			a.toolbarActionButton("Blame in a tab", "Blame", "Blame in a tab", nil,
				func() { a.beginCommitBlame(commit, file.Path) })
			a.toolbarActionButton("Find file histories", "History", "Find file histories", nil,
				func() { a.openFileHistoryFrom(file.Path, commit) })
			a.toolbarActionButton("Compare commit with HEAD", "Compare", "Compare this commit with HEAD",
				compareIcon, func() { a.compareCommit(commit, false) })
			toolbarTextButton("Compare first parent with commit", "Parent",
				"Compare this commit's first parent with the commit", compareParentIcon, nil).
				Disabled(liveBool(func() bool {
					return a.session == nil || a.actionBusy || len(commit.Parents) == 0
				})).OnClick(handler(func() { a.compareCommit(commit, true) }))
		})
		a.diffViewOptionsWith(nil, false)
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			a.commitDiffColumn(func() repository.Commit { return commit }, state)
		})
	})
}

func (a *app) openHistoryFilePreview(commit repository.Commit, file repository.CommitFile) {
	preview := &a.historyFilter.filePreview
	if preview.open && preview.commit.Hash == commit.Hash && preview.file.Path == file.Path {
		return
	}
	if !preview.open {
		first, _ := a.commitList.Visible()
		preview.savedCommit = a.selectedCommit
		preview.savedFirst = first
		a.commitList.keepPlace()
	}
	preview.open = true
	preview.commit = commit
	preview.file = file
	if a.commitFilesHash == commit.Hash {
		for index, candidate := range a.commitFiles {
			if candidate.Path == file.Path {
				a.selectedCommitFile = index
				break
			}
		}
	}
	// Drop the previous diff before reading the new file. This prevents a
	// fast second click from showing the first file's diff under the new
	// title while the replacement read is in flight.
	a.clearCommitDiff()
	a.requestCommitFileDiff(commit, file)
	redraw()
}

func (a *app) closeHistoryFilePreview() {
	preview := &a.historyFilter.filePreview
	if !preview.open {
		return
	}
	savedCommit, savedFirst := preview.savedCommit, preview.savedFirst
	*preview = historyFilePreview{}
	if savedCommit >= 0 && savedCommit < len(a.visibleCommits()) {
		a.selectedCommit = savedCommit
		a.commitList.Choose(savedCommit)
	}
	a.commitList.ScrollTo(max(savedFirst, 0), s.Start)
	redraw()
}

func (a *app) resetHistoryFilePreview() {
	if a.historyFilter.filePreview.open {
		a.historyFilter.filePreview = historyFilePreview{}
		a.clearCommitDiff()
	}
	a.historyFilter.fileSearchOpen = false
	a.historyFilter.fileSearchQuery = ""
}

// commitFileQueryForState returns the finder query for a commit-file column.
// Shared pages use the shared finder; History uses its own source-owned
// finder so changing one page never clears another page's search.
func (a *app) commitFileQueryForState(state commitDetailViewState) string {
	if state.fileSearchOpen != nil && state.fileSearchQuery != nil {
		if !*state.fileSearchOpen {
			return ""
		}
		return strings.TrimSpace(*state.fileSearchQuery)
	}
	return a.commitFileFinderQuery()
}

func (a *app) historyFileFinderButton(state commitDetailViewState) {
	finderButton(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus,
		"Find a file", "Search changed files by path or wildcard",
		"Close file finder", "Close the file search and show every file")
}

func (a *app) historyFileFinderRow(state commitDetailViewState, files func() []repository.CommitFile) {
	finderRow(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus,
		"Find a file", "Clear file search", "Show every file", func() (int, int) {
			all := files()
			return a.historyFileMatchCount(state, all), len(all)
		})
}

func (a *app) historyFileMatchCount(state commitDetailViewState, files []repository.CommitFile) int {
	query := a.commitFileQueryForState(state)
	if query == "" {
		return len(files)
	}
	return len(a.historyFilteredSourceRows(len(files), query, func(index int) string {
		return files[index].Path + "\n" + files[index].PreviousPath
	}))
}

func (a *app) syncHistoryCommitFileRows(state commitDetailViewState, files []repository.CommitFile) []fileTreeRow {
	query := a.commitFileQueryForState(state)
	if query == "" {
		return a.syncFileTreeRows(state.scope, files, *state.fileRows, state.selectedFileRow, state.selectedFile)
	}
	visible := a.historyFilteredSourceRows(len(files), query, func(index int) string {
		return files[index].Path + "\n" + files[index].PreviousPath
	})
	paths := make([]string, len(visible))
	for index, source := range visible {
		paths[index] = files[source].Path
	}
	rows := a.fileTreeRows(state.scope, paths)
	for index := range rows {
		if !rows[index].isDirectory() {
			rows[index].source = visible[rows[index].source]
		}
	}
	previous := *state.selectedFile
	keepFileTreeRow(rows, a.pathsForFiles(files), func(source int) bool {
		return slices.Contains(visible, source)
	}, selectedFileTreeDirectory(*state.fileRows, *state.selectedFileRow), state.selectedFileRow, state.selectedFile)
	if *state.selectedFile != previous {
		state.selectFileRow(*state.selectedFileRow)
	}
	return rows
}

func (a *app) historyFilteredSourceRows(length int, query string, text func(int) string) []int {
	pattern := strings.ToLower(strings.TrimSpace(query))
	rows := make([]int, 0, length)
	for source := range length {
		if pattern == "" || historyWildcardMatch(pattern, strings.ToLower(text(source))) {
			rows = append(rows, source)
		}
	}
	return rows
}

// historyWildcardMatch matches a case-insensitive substring when no wildcard
// is present, or a glob with "*" and "?" when one is. It is used by the
// History file finder so typing "*.go" finds nested Go files without a
// separate repository read.
func historyWildcardMatch(pattern, value string) bool {
	if pattern == "" {
		return true
	}
	if !strings.ContainsAny(pattern, "*?") {
		return strings.Contains(value, pattern)
	}
	patternRunes, valueRunes := []rune(pattern), []rune(value)
	previous := make([]bool, len(valueRunes)+1)
	previous[0] = true
	for _, token := range patternRunes {
		current := make([]bool, len(valueRunes)+1)
		if token == '*' {
			current[0] = previous[0]
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index] || current[index-1]
			}
		} else {
			for index := 1; index <= len(valueRunes); index++ {
				current[index] = previous[index-1] && (token == '?' || token == valueRunes[index-1])
			}
		}
		previous = current
	}
	return previous[len(valueRunes)]
}
