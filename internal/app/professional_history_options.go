package app

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Owned by the mounted History detail, not shared with other repositories or pages.
type professionalHistoryDetailOptions struct {
	a                       *app
	showBranches, showSizes bool
	fileType                string
	generation, token       uint64
	pathsKey                string
	hash                    string
	sizes                   map[string]int64
	loading, failed         bool
	cancel                  context.CancelFunc
	closed                  bool
}

func newProfessionalHistoryDetailOptions(a *app) *professionalHistoryDetailOptions {
	return &professionalHistoryDetailOptions{a: a, showBranches: true}
}

func (o *professionalHistoryDetailOptions) close() {
	o.closed = true
	o.token++
	if o.cancel != nil {
		o.cancel()
	}
}

func (o *professionalHistoryDetailOptions) update(commit repository.Commit, state commitDetailViewState) {
	if !o.showSizes || o.a.session == nil || *state.filesHash != commit.Hash || *state.filesLoading || *state.filesError != "" || *state.files == nil {
		return
	}
	paths := make([]string, 0, len(*state.files))
	for _, file := range *state.files {
		paths = append(paths, file.Path)
	}
	key := strings.Join(paths, "\x00")
	if o.hash == commit.Hash && o.generation == o.a.generation && o.pathsKey == key {
		return
	}
	o.token++
	if o.cancel != nil {
		o.cancel()
	}
	o.hash, o.generation, o.pathsKey, o.sizes, o.failed = commit.Hash, o.a.generation, key, nil, false
	reader, ok := o.a.session.(repository.CommitFileSizesSession)
	if !ok {
		o.failed = true
		redraw()
		return
	}
	ctx, cancel := context.WithCancel(o.a.repositoryWork.Context())
	o.cancel, o.loading = cancel, true
	token, generation, hash := o.token, o.generation, commit.Hash
	go func() {
		defer o.a.recoverBackground()
		sizes, err := reader.CommitFileSizes(ctx, hash, paths)
		o.a.update(func() {
			selected, ok := o.a.selectedVisibleCommit()
			if o.closed || token != o.token || generation != o.a.generation || !o.showSizes {
				return
			}
			if !ok || selected.Hash != hash {
				o.hash, o.loading = "", false
				return
			}
			o.loading, o.failed, o.sizes = false, err != nil, sizes
		})
	}()
}

func (o *professionalHistoryDetailOptions) fileNote(commit repository.Commit, name string) {
	ui.DynamicOn(live(func() string {
		if !o.showSizes || o.generation != o.a.generation || o.hash != commit.Hash {
			return ""
		}
		if size, ok := o.sizes[name]; ok {
			return fmt.Sprintf("%d B", size)
		}
		if !o.loading && !o.failed {
			return tr("Size unavailable")
		}
		return ""
	}), func(label string) {
		if label != "" {
			ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
}

func (o *professionalHistoryDetailOptions) typeMenu(m *ui.Menu, state commitDetailViewState) {
	m.Item(tr("All file types")).Radio(o.fileType == "").OnClick(handler(func() { o.fileType = ""; redraw() }))
	m.Item(tr("Files without extension")).Radio(o.fileType == "<none>").OnClick(handler(func() { o.fileType = "<none>"; redraw() }))
	types := make(map[string]bool)
	for _, file := range *state.files {
		if ext := strings.ToLower(path.Ext(file.Path)); ext != "" {
			types[ext] = true
		}
	}
	var names []string
	for ext := range types {
		names = append(names, ext)
	}
	slices.Sort(names)
	for _, ext := range names {
		m.Item(ext).Radio(o.fileType == ext).OnClick(handler(func() { o.fileType = ext; redraw() }))
	}
}

func (o *professionalHistoryDetailOptions) toggleSizes() {
	o.showSizes = !o.showSizes
	if !o.showSizes {
		o.token++
		if o.cancel != nil {
			o.cancel()
		}
		o.hash = ""
		o.loading = false
	}
	redraw()
}

func (o *professionalHistoryDetailOptions) fileColumn(commit repository.Commit, state commitDetailViewState) {
	a := o.a
	files := func() []repository.CommitFile { return *state.files }
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(6)).Children(func() {
		toolbar := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.GapX(4), s.GapY(6), s.Wrap(true))
		size := toolbar.Size()
		a.keyboardBar("files", toolbar, func() {
			ui.Icon(folderIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Accent), s.NoShrink(true))
			ui.Text(tr("Commit files")).Style(s.SingleLine(true), s.MinWidth(0), s.Shrink(1), s.FontWeight(s.Bold))
			pillBadge(live(func() string { return fmt.Sprintf("%d", len(files())) }))
			type counted struct {
				hash    string
				state   *largeCommitState
				skipped bool
			}
			ui.DynamicOn(live(func() counted {
				shown := files()
				if len(shown) == 0 {
					return counted{hash: commit.Hash}
				}
				large := a.largeCommitFor(commit.Hash)
				if large.seen {
					return counted{commit.Hash, large, large.skipped}
				}
				return counted{commit.Hash, large, shown[0].LinesSkipped}
			}), func(counted) { a.largeCommitBadge(commit, ui.Untrack(files), state) })
			ui.Spacer()
			typeButton := compactIconButton(navButton("")).Label(tr("History file type")).Tooltip(tr("Filter changed files by type"))
			typeButton.Children(func() { ui.Icon(filterIcon).Style(s.FontSize(14)) })
			typeButton.PopoverMenuButton(safeEvent(func(m *ui.Menu) { o.typeMenu(m, state) }))
			keepStopArrows(typeButton)
			ui.Show(liveBool(func() bool {
				width := size.Get().Width
				return width == 0 || width >= 370
			}), func() {
				flatToggleIconButton("Show branches", "Show branches", branchIcon, 14, 5, func() bool { return o.showBranches }, func() { o.showBranches = !o.showBranches; redraw() })
				size := flatToggleIconButton("Show file sizes", "Show committed file sizes", fileIcon, 14, 5, func() bool { return o.showSizes }, o.toggleSizes)
				size.Tooltip(live(func() string {
					if o.showSizes && o.failed {
						return tr("File sizes unavailable")
					}
					return tr("Show committed file sizes")
				}))
			})
			flatToggleIconButton("Show files as a flat list", "Show every full file path", diffUnifiedIcon, 14, 5,
				func() bool { return !a.fileTreeMode }, func() { a.fileTreeMode = false; redraw() })
			flatToggleIconButton("Show files as tree", "Group files by directory", folderIcon, 14, 5,
				func() bool { return a.fileTreeMode }, func() { a.fileTreeMode = true; redraw() })
			a.historyFileFinderButton(state)
			ui.Show(liveBool(func() bool { return *state.fileSearchOpen }), func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					finderRow(state.fileSearchOpen, state.fileSearchQuery, state.fileSearchFocus,
						"Find a file", "Clear file search", "Show every file", func() (int, int) {
							all := files()
							query := strings.ToLower(a.commitFileQueryForState(state))
							return historyMatchingFileCount(all, query, o.fileType), len(all)
						})
				})
			})
			more := compactIconButton(navButton("")).Label(tr("More history detail actions")).Tooltip(tr("More history detail actions"))
			more.Children(func() { ui.Icon(moreIcon).Style(s.FontSize(14)) })
			more.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
				m.Submenu(tr("History file type"), func(sub *ui.Menu) { o.typeMenu(sub, state) })
				m.Item(tr("Show branches")).Checked(o.showBranches).OnClick(handler(func() { o.showBranches = !o.showBranches; redraw() }))
				m.Item(tr("Show file sizes")).Checked(o.showSizes).OnClick(handler(o.toggleSizes))
				if o.showSizes && o.failed {
					m.Item(tr("File sizes unavailable")).Disabled(true)
				}
				m.Item(tr("Show files as a flat list")).Radio(!a.fileTreeMode).OnClick(handler(func() { a.fileTreeMode = false; redraw() }))
				m.Item(tr("Show files as tree")).Radio(a.fileTreeMode).OnClick(handler(func() { a.fileTreeMode = true; redraw() }))
				m.Item(tr("Find a file")).OnClick(handler(func() { *state.fileSearchOpen = true; redraw() }))
				m.Separator()
				m.Submenu(tr("Commit actions"), func(sub *ui.Menu) {
					a.commitRowMenuWithHistory(sub, commit, currentServices(), a.commitHistoryEditable(commit))
				})
				m.Submenu(tr("More commit actions"), func(sub *ui.Menu) { a.commitMoreMenu(sub, commit, a.commitHistoryEditable(commit)) })
				m.Item(tr("Collapse changed files")).OnClick(handler(func() { *state.filesCollapsed = true; redraw() }))
			}))
			keepStopArrows(more)
			paneCollapseButton(state.filesCollapsed, "Collapse changed files")
		})
		ui.Show(live(func() bool {
			return len(*state.fileRows) == 0 && (a.commitFileQueryForState(state) != "" || o.fileType != "")
		}), func() {
			listSearchEmpty("No files match this filter")
		}, func() {
			guides := treeGuidesOf(func() []fileTreeRow { return *state.fileRows })
			state.fileList.Chosen = state.selectFileRow
			var cache commitFileRowsCache
			list := a.keyboardList(state.fileList, func() []commitFileRow { return cache.get(commit.Hash, files(), *state.fileRows) }, commitFileRow.key,
				func(item commitFileRow, row ui.ListRow) {
					a.commitFileListRow(item, row, func() repository.Commit { return commit }, state, guides)
				})
			list.Style(s.Grow(1), s.MinHeight(0))
			ui.Watch(live(func() int { return *state.selectedFileRow }), func(row, _ int) {
				if row >= 0 {
					state.fileList.ScrollIntoView(row)
				}
			})
		})
	})
}

// Match each side of a rename separately. A glob is anchored to a single
// path, so even an empty previous name must not add a trailing separator.
func historyFileMatches(file repository.CommitFile, query, fileType string) bool {
	if fileType != "" {
		ext := strings.ToLower(path.Ext(file.Path))
		if ext != fileType && !(fileType == "<none>" && ext == "") {
			return false
		}
	}
	return query == "" || historyWildcardMatch(query, strings.ToLower(file.Path)) ||
		file.PreviousPath != "" && historyWildcardMatch(query, strings.ToLower(file.PreviousPath))
}

func historyMatchingFileCount(files []repository.CommitFile, query, fileType string) int {
	if query == "" && fileType == "" {
		return len(files)
	}
	count := 0
	for _, file := range files {
		if historyFileMatches(file, query, fileType) {
			count++
		}
	}
	return count
}

func (a *app) syncProfessionalHistoryFileRows(state commitDetailViewState, files []repository.CommitFile, fileType string) []fileTreeRow {
	query := strings.ToLower(a.commitFileQueryForState(state))
	if fileType == "" && query == "" {
		return a.syncFileTreeRows(state.scope, files, *state.fileRows, state.selectedFileRow, state.selectedFile)
	}
	visible := make([]int, 0, len(files))
	for i, file := range files {
		if historyFileMatches(file, query, fileType) {
			visible = append(visible, i)
		}
	}
	paths := make([]string, len(visible))
	for i, index := range visible {
		paths[i] = files[index].Path
	}
	rows := a.fileTreeRows(state.scope, paths)
	for i := range rows {
		if !rows[i].isDirectory() {
			rows[i].source = visible[rows[i].source]
		}
	}
	previous := *state.selectedFile
	keepFileTreeRow(rows, a.pathsForFiles(files), func(source int) bool { return slices.Contains(visible, source) }, selectedFileTreeDirectory(*state.fileRows, *state.selectedFileRow), state.selectedFileRow, state.selectedFile)
	if *state.selectedFile != previous {
		// The row callback resolves its index against the published rows.
		// Publish first so row zero cannot select the previous list's file.
		*state.fileRows = rows
		state.selectFileRow(*state.selectedFileRow)
	}
	return rows
}
