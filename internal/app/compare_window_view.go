package app

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	appi18n "github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

// compareWindowText translates with the child's own settings instead of
// changing the main window's global frame language.
func (h *compareWindowHost) text(key string) string {
	return appi18n.Tr(key, normalizeLanguage(h.settings.Language))
}

func (h *compareWindowHost) textf(format string, args ...any) string {
	return fmt.Sprintf(h.text(format), args...)
}

func (h *compareWindowHost) liveText(key string) func() string {
	return compareLive(h, func() string { return h.text(key) })
}

func (h *compareWindowHost) liveTextf(format string, args func() []any) func() string {
	return compareLive(h, func() string { return h.textf(format, args()...) })
}

func compareWindowRowKey(item fileTreeRow) string {
	if item.isDirectory() {
		return "directory\x00" + item.path
	}
	return "file\x00" + strconv.Itoa(item.source) + "\x00" + item.path
}

func compareWindowRowIndex(rows []fileTreeRow, key string) int {
	for index, row := range rows {
		if compareWindowRowKey(row) == key {
			return index
		}
	}
	return -1
}

func compareWindowSelectedRowKey(rows []fileTreeRow, row int) string {
	if row < 0 || row >= len(rows) {
		return ""
	}
	return compareWindowRowKey(rows[row])
}

func compareWindowCommitKey(list []repository.Commit, selected int) string {
	if selected < 0 || selected >= len(list) {
		return ""
	}
	return list[selected].Hash
}

// syncSelectionSignals keeps the virtualized lists on the host's selected
// row. The signals are written only from handlers and posted updates.
func (h *compareWindowHost) syncSelectionSignals() {
	if h.fileSelection != nil {
		want := compareWindowSelectedRowKey(h.state.fileRows, h.state.selectedRow)
		if h.fileSelection.Peek() != want {
			h.fileSelection.Set(want)
		}
	}
	if h.commitListSelection != nil {
		want := ""
		if h.effectiveTab() != compareTabFiles {
			want = compareWindowCommitKey(h.shownCommits(), h.state.commits.selected)
		}
		if h.commitListSelection.Peek() != want {
			h.commitListSelection.Set(want)
		}
	}
	if h.commitFileSelection != nil {
		want := compareWindowSelectedRowKey(h.state.commits.fileRows, h.state.commits.selectedFileRow)
		if h.commitFileSelection.Peek() != want {
			h.commitFileSelection.Set(want)
		}
	}
}

func (h *compareWindowHost) installInputBindings() {
	ui.Watch(h.fromSig.Get, func(value, _ string) {
		if !h.closed {
			h.setDraftFrom(value)
		}
	})
	ui.Watch(h.toSig.Get, func(value, _ string) {
		if !h.closed {
			h.setDraftTo(value)
		}
	})
	ui.Watch(h.searchSig.Get, func(value, _ string) {
		if !h.closed {
			h.setFileSearch(value)
		}
	})
	ui.Watch(h.modeSig.Get, func(value, _ int) {
		if !h.closed {
			h.setMode(value)
		}
	})
	ui.Watch(h.tabSig.Get, func(value, _ int) {
		if !h.closed {
			h.selectTab(value)
		}
	})
	ui.Watch(h.conflictViewSig.Get, func(value, _ int) {
		if !h.closed {
			h.setConflictView(conflictView(value))
		}
	})
	ui.Watch(h.fileSelection.Get, func(key, _ string) {
		if h.closed || key == "" {
			return
		}
		row := compareWindowRowIndex(h.state.fileRows, key)
		if row >= 0 && row != h.state.selectedRow {
			h.activateFileRow(row)
		}
	})
	ui.Watch(h.commitListSelection.Get, func(key, _ string) {
		if h.closed || key == "" || h.effectiveTab() == compareTabFiles {
			return
		}
		for index, commit := range h.shownCommits() {
			if commit.Hash == key {
				if index != h.state.commits.selected {
					h.selectCommit(index)
				}
				return
			}
		}
	})
	ui.Watch(h.commitFileSelection.Get, func(key, _ string) {
		if h.closed || key == "" {
			return
		}
		row := compareWindowRowIndex(h.state.commits.fileRows, key)
		if row >= 0 && row != h.state.commits.selectedFileRow {
			h.selectCommitFileRow(row)
		}
	})
}

// render is the child window's complete view. It takes its own theme,
// language, signals and input bindings; nothing here writes the main shell or
// the repository workspace.
func (h *compareWindowHost) render() {
	window := ui.Current()
	h.setThemeSettings()
	window.SetThemes(h.lightTheme, h.darkTheme)
	window.Root().Lang(compareLive(h, func() string {
		return cjkTextLanguage(normalizeLanguage(h.settings.Language))
	}))
	appliedTheme := themeSignature(h.settings)
	ui.Watch(h.uiRev.Get, func(_, _ int) {
		if h.closed {
			return
		}
		key := themeSignature(h.settings)
		if key == appliedTheme {
			return
		}
		appliedTheme = key
		window.SetThemes(h.lightTheme, h.darkTheme)
	})
	h.installInputBindings()

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), s.Padding(10, 12), s.Gap(8)).Children(func() {
		h.headerView(window)
		ui.Divider().Style(s.Width(s.Fill))
		ui.Column().Role(ui.RoleRegion).Label(h.liveText("Comparison results")).
			Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).
			Children(h.resultsView)
	})
}

func (h *compareWindowHost) headerView(window *ui.Context) {
	compact := func() bool {
		return window.Size().Get().Width < compareWindowCompactWidth
	}
	ui.DynamicOn(compact, func(compact bool) {
		ui.Column().Style(s.Gap(8), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Icon(compareIcon).Style(s.FontSize(16), s.TextColor(s.Palette.Accent))
					ui.Text(h.liveText("Compare refs")).Style(s.FontSize(16), s.FontWeight(s.Bold))
				})
				h.modeTabsView()
			})
			if compact {
				ui.Column().Style(s.Gap(8), s.MinWidth(0)).Children(func() {
					h.refFieldView(true, "From ref", h.fromSig, true)
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						h.swapButton()
					})
					h.refFieldView(true, "To ref", h.toSig, false)
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
						h.compareButton()
						h.refreshButton()
						h.cancelButton()
					})
				})
			} else {
				ui.Row().Style(s.Align(s.End), s.Gap(8), s.Wrap(true), s.MinWidth(0)).Children(func() {
					h.refFieldView(false, "From ref", h.fromSig, true)
					h.swapButton()
					h.refFieldView(false, "To ref", h.toSig, false)
					h.compareButton()
					h.refreshButton()
					h.cancelButton()
				})
			}
			ui.DynamicOn(compareLive(h, h.directionText), func(direction string) {
				if direction == "" {
					return
				}
				ui.Text(direction).Style(s.TextColor(s.Palette.TextMuted), smallText(1),
					s.SingleLine(true), s.MinWidth(0)).Tooltip(direction)
			})
		})
	})
}

func (h *compareWindowHost) modeTabsView() {
	modes := [...]struct{ label, tooltip string }{
		compareModeBranch:    {"Branch changes", "Compare the common ancestor with the To ref to see what changed on that side since the refs diverged."},
		compareModeExact:     {"Exact difference", "Compare the current contents of the From and To refs, including changes made on either side."},
		compareModeConflicts: {"Conflicts", "Check whether merging the To ref into the From ref would conflict. Read-only: nothing in your repository changes."},
	}
	tabs := ui.TabsBase(h.modeSig)
	tabs.List.Label(h.liveText("Compare as")).Style(s.Direction(s.Horizontal), s.MinWidth(0),
		themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(1)) }))
	tabs.List.Children(func() {
		for _, mode := range modes {
			tab := tabs.Tab().Label(h.liveText(mode.label)).Tooltip(h.liveText(mode.tooltip))
			tab.Style(themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(2), t.Space(3)) }),
				themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }),
				s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)),
				s.Checked(s.TextColor(s.Palette.Text), s.FontWeight(s.Bold)))
			tab.Children(func() {
				ui.Text(h.liveText(mode.label)).Style(s.SingleLine(true))
			})
		}
	})
}

func (h *compareWindowHost) refFieldView(compact bool, label string, signal *ui.Signal[string], from bool) {
	style := s.Width(300)
	if compact {
		style = s.Width(s.Fill)
	}
	ui.Column().Style(style, s.MinWidth(0), s.Gap(4)).Children(func() {
		ui.Text(compareLive(h, func() string {
			left, right := h.refCaptions()
			caption := right
			if from {
				caption = left
			}
			return h.text(caption)
		})).Style(s.TextColor(s.Palette.TextMuted), smallText(1), s.SingleLine(true))
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			h.refInputView(label, signal, from)
		})
	})
}

func (h *compareWindowHost) refInputView(label string, signal *ui.Signal[string], from bool) {
	combo := ui.ComboboxBase(signal)
	combo.Input.Placeholder(compareLive(h, func() string {
		if from {
			return h.text(h.fromExample)
		}
		return h.text(h.toExample)
	}))
	commit := func(value string) {
		if from {
			h.setDraftFrom(value)
		} else {
			h.setDraftTo(value)
		}
	}
	combo.Input.OnSubmit(handler(func() {
		if combo.Open() && combo.Filtering() {
			if choices := h.refChoicesFor(combo.Filter(), true); len(choices) > 0 {
				signal.Set(choices[0])
				commit(choices[0])
				combo.Close()
				return
			}
		}
		h.setDraftFrom(h.fromSig.Peek())
		h.setDraftTo(h.toSig.Peek())
		h.begin()
	}))
	rounded := themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })
	input := sunken(combo.Input.Element)
	input.Label(h.liveText(label)).Style(s.Grow(1), s.MinWidth(0), s.Height(compareControlHeight),
		s.Padding(7, 10), s.Background(s.Palette.Surface), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), rounded)
	combo.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(4), s.Background(s.Palette.Surface), s.BorderWidth(1),
			s.BorderColor(s.Palette.Border), rounded)
		filterPopupList(ui.Untrack(ui.Current().Theme), func() {
			ui.DynamicOn(compareLive(h, func() string {
				return strings.Join(h.refChoicesFor(combo.Filter(), combo.Filtering()), "\x00")
			}), func(refs string) {
				if refs == "" {
					return
				}
				for _, ref := range strings.Split(refs, "\x00") {
					combo.Item(ref).Style(s.Padding(7, 10),
						s.Checked(s.Background(s.Palette.SurfaceHover))).Children(func() {
						ui.Text(ref).Style(s.SingleLine(true)).Tooltip(ref)
					})
				}
			})
		})
	})
	combo.Empty(func() {
		ui.Row().Style(s.Padding(7, 10)).Children(func() {
			ui.Text(h.liveText("No matches")).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (h *compareWindowHost) iconActionButton(label, tooltip string, icon *ui.SVG, active, disabled func() bool, run func()) ui.Element {
	button := ui.Button("")
	button.Label(h.liveText(label)).Tooltip(h.liveText(tooltip))
	if active != nil {
		button.Checked(compareLive(h, active))
	}
	if disabled != nil {
		button.Disabled(compareLive(h, disabled))
	}
	button.Style(s.Width(compareDiffActionSize), s.Height(compareDiffActionSize), s.Padding(0),
		s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			if active != nil && compareLive(h, active)() {
				return s.Of(s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent))
			}
			return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
		}))
	button.Children(func() { ui.Icon(icon).Style(s.FontSize(12)) })
	button.OnClick(handler(func() {
		if !h.closed && run != nil {
			run()
		}
	}))
	return button
}

func (h *compareWindowHost) headerIconButton(label, tooltip string, icon *ui.SVG, disabled func() bool, run func()) ui.Element {
	button := ui.Button("")
	button.Label(h.liveText(label)).Tooltip(h.liveText(tooltip))
	if disabled != nil {
		button.Disabled(compareLive(h, disabled))
	}
	button.Style(s.Width(compareControlHeight), s.Height(compareControlHeight), s.Padding(0),
		s.Align(s.Center), s.Justify(s.Center), themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	button.Children(func() { ui.Icon(icon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted)) })
	button.OnClick(handler(func() {
		if !h.closed && run != nil {
			run()
		}
	}))
	return button
}

func (h *compareWindowHost) actionTextButton(label string, primary bool, disabled func() bool, run func()) ui.Element {
	var button ui.Element
	if primary {
		button = ui.PrimaryButton(h.liveText(label))
	} else {
		button = ui.Button(h.liveText(label))
	}
	button.Style(s.Height(compareControlHeight), s.Padding(0, 12),
		s.Align(s.Center), s.Justify(s.Center), themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }))
	if disabled != nil {
		button.Disabled(compareLive(h, disabled))
	}
	button.OnClick(handler(func() {
		if !h.closed && run != nil {
			run()
		}
	}))
	return button
}

func (h *compareWindowHost) refsUnnamed() bool {
	return strings.TrimSpace(h.state.from) == "" || strings.TrimSpace(h.state.to) == ""
}

func (h *compareWindowHost) swapButton() ui.Element {
	return h.headerIconButton("Swap refs", swapRefsTooltip, swapIcon, h.refsUnnamed, h.swap)
}

func (h *compareWindowHost) compareButton() ui.Element {
	return h.actionTextButton("Compare", true, func() bool {
		return h.refsUnnamed() || h.state.filesLoading
	}, h.begin)
}

func (h *compareWindowHost) refreshButton() ui.Element {
	return h.headerIconButton("Refresh comparison", "Refresh comparison", refreshIcon, func() bool {
		return h.state.appliedFrom == "" || h.state.filesLoading
	}, h.refreshApplied)
}

func (h *compareWindowHost) cancelButton() ui.Element {
	return h.headerIconButton("Cancel comparison", "Cancel comparison", closeIcon, nil, h.resetControls)
}

func (h *compareWindowHost) resultsView() {
	ui.DynamicOn(compareLive(h, func() bool { return h.state.mode == compareModeConflicts }), func(conflicts bool) {
		if conflicts {
			h.conflictsView()
			return
		}
		h.fileResultsView()
	})
}

func (h *compareWindowHost) fileResultsView() {
	type shown struct {
		loading, unread, commits, filesLoading bool
		err                                    string
	}
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, func() shown {
		return shown{
			loading:      h.state.filesLoading,
			unread:       h.state.appliedFrom == "" && !h.state.filesLoading && h.state.filesError == "",
			commits:      h.commitsAvailable(),
			filesLoading: len(h.state.files) == 0,
			err:          h.state.filesError,
		}
	}), func(now shown) {
		switch {
		case now.loading:
			ui.Row().Style(center, s.Gap(8)).Children(func() {
				ui.Spinner().Label(h.liveText("Loading comparison"))
				ui.Text(h.liveText("Loading comparison…")).Style(muted)
			})
		case now.err != "":
			ui.Column().Style(center, s.Gap(10)).Children(func() {
				ui.Text(h.liveText("The comparison could not be read.")).Style(s.FontWeight(s.Bold))
				ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger), s.TextAlign(s.Center))
				h.ambiguousCandidatesView()
				h.actionTextButton("Try again", false, nil, h.begin)
			})
		case now.unread:
			ui.Column().Style(center, s.Gap(6)).Children(func() {
				ui.Text(h.liveText("Choose two refs, then Compare.")).Style(s.FontWeight(s.Bold))
				help := "Use branch names, tags, commit hashes, or revisions such as HEAD~3."
				if h.jj {
					help = "Use bookmark names, change IDs, commit hashes, or revsets such as @--."
				}
				ui.Text(h.liveText(help)).Style(muted, s.TextAlign(s.Center))
			})
		case !now.commits && now.filesLoading:
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("No changes between these refs.")).Style(muted)
			})
		default:
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
				s.Overflow(s.Clip)).Children(func() {
				if now.commits {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
						h.resultTabsView()
						ui.Spacer()
						h.summaryView()
					})
				} else {
					h.summaryView()
				}
				type body struct {
					tab     compareTab
					noFiles bool
				}
				ui.DynamicOn(compareLive(h, func() body {
					return body{tab: h.effectiveTab(), noFiles: len(h.state.files) == 0}
				}), func(now body) {
					switch {
					case now.tab != compareTabFiles:
						h.commitsView(ui.Current())
					case now.noFiles:
						ui.Column().Style(center).Children(func() {
							ui.Text(h.liveText("No changes between these refs.")).Style(muted)
						})
					default:
						h.filesLayout(ui.Current())
					}
				})
			})
		}
	})
}

func (h *compareWindowHost) ambiguousCandidatesView() {
	failure := h.state.ambiguous
	if failure == nil || len(failure.Candidates) == 0 {
		return
	}
	ui.ScrollView().Label(h.liveText("Choose a commit")).Style(s.Width(s.Percent(80)), s.MaxHeight(220), s.MinHeight(0)).Children(func() {
		for _, commit := range failure.Candidates {
			candidate := commit
			label := commit.ShortHash + " · " + commitSubject(commit)
			button := ui.Button(label).Style(s.SingleLine(true), s.NoShrink(true)).Tooltip(candidate.Hash)
			button.OnClick(handler(func() {
				if !h.closed {
					h.chooseAmbiguous(candidate)
				}
			}))
		}
	})
}

func (h *compareWindowHost) summaryView() {
	muted := s.TextColor(s.Palette.TextMuted)
	added := func() int {
		total := 0
		for _, file := range h.state.files {
			total += file.LinesAdded
		}
		return total
	}
	deleted := func() int {
		total := 0
		for _, file := range h.state.files {
			total += file.LinesDeleted
		}
		return total
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Show(compareLive(h, func() bool { return h.state.commits.loaded }), func() {
			base := h.state.commits.comparison.MergeBase
			from, to := shortCompareRef(h.state.appliedFrom), shortCompareRef(h.state.appliedTo)
			text := h.text("no common history")
			tooltip := h.text("These refs share no commits; Branch changes compares them directly.")
			if base != "" {
				short := base[:min(len(base), 8)]
				text = h.textf("merge base %s", short)
				tooltip = h.textf("The latest commit %s and %s have in common", from, to) + "\n" + base
			}
			ui.Text(text).Style(muted, smallText(1)).Tooltip(tooltip)
		})
		ui.Text(compareLive(h, func() string {
			return h.textf("%d files changed", len(h.state.files))
		})).Style(muted, smallText(1))
		ui.Show(compareLive(h, func() bool { return added()+deleted() > 0 }), func() {
			ui.Text(compareLive(h, func() string { return "+" + groupedNumber(added()) })).
				Style(s.TextColor(s.Palette.Success), smallText(1))
			ui.Text(compareLive(h, func() string { return "−" + groupedNumber(deleted()) })).
				Style(s.TextColor(s.Palette.Danger), smallText(1))
		})
	})
}

func (h *compareWindowHost) resultTabLabel(index int) string {
	found := h.state.commits.comparison
	count := func(n int, more bool) string {
		if !more {
			return strconv.Itoa(n)
		}
		return strconv.Itoa(n) + "+"
	}
	switch index {
	case compareTabAhead:
		return h.textf("Only in %s", shortCompareRef(h.state.appliedTo)) + " · " + count(len(found.Ahead), found.AheadMore)
	case compareTabBehind:
		return h.textf("Only in %s", shortCompareRef(h.state.appliedFrom)) + " · " + count(len(found.Behind), found.BehindMore)
	default:
		return h.text("Files") + " · " + strconv.Itoa(len(h.state.files))
	}
}

func (h *compareWindowHost) resultTabsView() {
	tabs := ui.TabsBase(h.tabSig)
	tabs.List.Label(h.liveText("Comparison results")).Style(s.Direction(s.Horizontal), s.MinWidth(0),
		themed(func(t *ui.Theme) s.Attr { return s.Gap(t.Space(1)) }))
	tabs.List.Children(func() {
		for index := 0; index < 3; index++ {
			tabIndex := index
			tab := tabs.Tab().Label(compareLive(h, func() string { return h.resultTabLabel(tabIndex) }))
			tab.Style(themed(func(t *ui.Theme) s.Attr { return s.Padding(t.Space(2), t.Space(3)) }),
				themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) }),
				s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Text)),
				s.Checked(s.TextColor(s.Palette.Text), s.FontWeight(s.Bold)))
			tab.Children(func() {
				ui.Text(compareLive(h, func() string { return h.resultTabLabel(tabIndex) })).Style(s.SingleLine(true))
			})
		}
	})
}

type compareWindowPaneFlags struct {
	maximized, listCollapsed bool
}

func (h *compareWindowHost) filesLayout(window *ui.Context) {
	compact := func() bool {
		return window.Size().Get().Width < compareWindowCompactWidth
	}
	ui.DynamicOn(compact, func(compact bool) {
		ui.DynamicOn(compareLive(h, func() compareWindowPaneFlags {
			return compareWindowPaneFlags{maximized: h.state.maxDiff, listCollapsed: h.state.listCollapsed}
		}), func(pane compareWindowPaneFlags) {
			switch {
			case pane.maximized || pane.listCollapsed:
				h.fileDiffPane(compact)
			case compact:
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
					s.Overflow(s.Clip)).Children(func() {
					h.fileListPane(true)
					ui.Divider().Style(s.Width(s.Fill))
					h.fileDiffPane(true)
				})
			default:
				ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
					s.Overflow(s.Clip)).Children(func() {
					h.fileListPane(false)
					ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border), s.NoShrink(true))
					h.fileDiffPane(false)
				})
			}
		})
	})
}

func (h *compareWindowHost) fileListPane(compact bool) {
	style := s.Of(s.Width(compareWindowFileListWidth), s.MinWidth(compareWindowFileListWidth),
		s.MaxWidth(compareWindowFileListWidth), s.Height(s.Fill), s.MinHeight(0), s.Gap(7))
	if compact {
		style = s.Of(s.Width(s.Fill), s.Height(s.Percent(34)), s.MinHeight(110), s.MaxHeight(220),
			s.MinWidth(0), s.Gap(7))
	}
	ui.Column().Style(style).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(compareLive(h, func() string { return h.text("Changed files") }), func(title string) {
				paneTitle(folderIcon, title)
			})
			ui.Spacer()
			ui.Text(compareLive(h, func() string { return strconv.Itoa(len(h.state.files)) })).
				Style(s.TextColor(s.Palette.TextMuted), smallText(1))
			h.fileTreeToggleButton()
			h.iconActionButton("Collapse list pane", "Collapse list pane", narrowIcon, nil, nil, h.toggleListCollapsed)
		})
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			search := searchField(h.searchSig)
			search.Placeholder(h.liveText("Search files")).Label(h.liveText("Search files"))
			search.Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.Padding(6, 26, 6, 28), classicBevel(false))
			h.iconActionButton("Save comparison diff", "Save comparison diff", exportIcon, nil, func() bool {
				return h.state.appliedFrom == "" || len(h.state.files) == 0 || h.state.filesLoading ||
					h.state.wholeDiffLoading || h.state.mode == compareModeConflicts
			}, h.saveWholeComparisonDiff)
		})
		ui.Show(compareLive(h, func() bool { return len(h.state.fileRows) == 0 }), func() {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(h.liveText("No files match this filter")).Style(s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			h.fileListView()
		})
	})
}

func (h *compareWindowHost) fileTreeToggleButton() ui.Element {
	button := ui.Button("")
	button.Label(compareLive(h, func() string {
		if h.state.fileTree {
			return h.text("Show files as a flat list")
		}
		return h.text("Show files as tree")
	}))
	button.Checked(compareLive(h, func() bool { return h.state.fileTree }))
	button.Tooltip(compareLive(h, func() string {
		if h.state.fileTree {
			return h.text("Show every full file path")
		}
		return h.text("Group files by directory")
	}))
	button.Style(s.Width(compareDiffActionSize), s.Height(compareDiffActionSize), s.Padding(0),
		s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
			if compareLive(h, func() bool { return h.state.fileTree })() {
				return s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
			}
			return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
		}))
	button.Children(func() { ui.Icon(folderIcon).Style(s.FontSize(13)) })
	button.OnClick(handler(func() {
		if !h.closed {
			h.toggleFileTree()
		}
	}))
	return button
}

type compareWindowFileItem struct {
	tree     fileTreeRow
	file     repository.CommitFile
	conflict bool
}

func (h *compareWindowHost) fileItems() []compareWindowFileItem {
	rows := h.state.fileRows
	items := make([]compareWindowFileItem, len(rows))
	for index, row := range rows {
		item := compareWindowFileItem{tree: row, conflict: h.state.mode == compareModeConflicts}
		if !row.isDirectory() && row.source >= 0 && row.source < len(h.state.files) {
			item.file = h.state.files[row.source]
		}
		items[index] = item
	}
	return items
}

func (h *compareWindowHost) compareFileDiffStat(file repository.CommitFile, selected func() bool) {
	if file.LinesSkipped {
		ui.Text("—").Style(s.TextColor(s.Palette.TextMuted), smallText(1)).Tooltip(h.textf("The lines of %s are not counted", file.Path))
		return
	}
	if file.LinesAdded == 0 && file.LinesDeleted == 0 {
		return
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
		if file.LinesAdded > 0 {
			color := s.TextColor(s.Palette.Success)
			if selected != nil && selected() {
				color = s.TextColor(s.Palette.AccentText)
			}
			ui.Text("+"+strconv.Itoa(file.LinesAdded)).Style(color, smallText(1))
		}
		if file.LinesDeleted > 0 {
			color := s.TextColor(s.Palette.Danger)
			if selected != nil && selected() {
				color = s.TextColor(s.Palette.AccentText)
			}
			ui.Text("−"+strconv.Itoa(file.LinesDeleted)).Style(color, smallText(1))
		}
	})
}

func (h *compareWindowHost) fileListView() {
	items := compareLive(h, h.fileItems)
	list := ui.List(items, func(item compareWindowFileItem) string {
		return compareWindowRowKey(item.tree)
	}, func(item compareWindowFileItem, row ui.ListRow) {
		if item.tree.isDirectory() {
			directory := ui.ButtonBase()
			key := compareWindowRowKey(item.tree)
			collapseKey := fileTreeCollapseKey(compareWindowFileTreeScope, item.tree.path)
			directory.Style(s.Grow(1), s.MinWidth(0), s.Gap(7), s.Align(s.Center),
				s.Padding(6, 8, 6, float32(8+treeIndentStep*item.tree.depth)))
			directory.Label(compareLive(h, func() string {
				if h.state.collapsedDirs[collapseKey] {
					return h.text("Expand directory") + " " + item.tree.path
				}
				return h.text("Collapse directory") + " " + item.tree.path
			})).Tooltip(item.tree.path)
			directory.OnClick(handler(func() {
				if h.closed {
					return
				}
				if index := compareWindowRowIndex(h.state.fileRows, key); index >= 0 {
					h.activateFileRow(index)
				}
			}))
			directory.Children(func() {
				ui.DynamicOn(compareLive(h, func() bool { return h.state.collapsedDirs[collapseKey] }), func(collapsed bool) {
					treeDisclosure(collapsed, s.Palette.TextMuted)
					ui.Icon(folderIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
					ui.Text(item.tree.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				})
			})
			return
		}
		file := item.file
		selected := row.Selected
		element := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.MinWidth(0),
			s.Padding(6, 8, 6, float32(8+16*item.tree.depth)))
		element.Children(func() {
			fileTypeMark(file.Path, 13, row.Selected)
			ui.Text(item.tree.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(file.Path)
			if !item.conflict {
				h.compareFileDiffStat(file, row.Selected)
			}
			statusSlot(statusLetter(file.Status), s.Dynamic(func() s.Attr {
				if selected() {
					return statusLetterOnHighlight(statusLetter(file.Status))
				}
				return s.TextColor(s.Palette.Warning)
			}))
		})
	})
	list.Label(h.liveText("Changed files"))
	list.RowLabel(func(item compareWindowFileItem) string { return item.tree.name })
	list.RowStyle(s.Hover(s.Background(s.Palette.SurfaceHover)))
	list.Select(h.fileSelection)
	list.Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.MinWidth(0))
}

func (h *compareWindowHost) selectedFileName() string {
	if h.state.selected < 0 || h.state.selected >= len(h.state.files) {
		return ""
	}
	return h.state.files[h.state.selected].Path
}

func (h *compareWindowHost) fileDiffPane(compact bool) {
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, h.selectedFileName), func(path string) {
		if path == "" {
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("Select a file to see its diff.")).Style(muted)
			})
			return
		}
		paneStyle := s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(7))
		if compact {
			paneStyle = s.Of(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(7))
		}
		ui.Column().Style(paneStyle).Children(func() {
			h.conflictControlsView()
			if compact {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.MinWidth(0)).Children(func() {
					h.diffPathView(path, compact)
					h.diffOptionsView()
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
					if h.state.listCollapsed && !h.state.maxDiff {
						h.iconActionButton("Expand list pane", "Expand list pane", widenIcon, nil, nil, h.toggleListCollapsed)
					}
					h.diffPathView(path, false)
					h.diffOptionsView()
				})
			}
			h.fileDiffBodyView(path, compact)
		})
	})
}

func (h *compareWindowHost) conflictControlsView() {
	ui.Show(compareLive(h, func() bool { return h.state.mode == compareModeConflicts }), func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true), s.MinWidth(0)).Children(func() {
			seg := ui.SegmentedBase(h.conflictViewSig)
			seg.Group.Label(h.liveText("Conflict view")).Style(s.NoShrink(true))
			labels := [...]string{"Ours vs theirs", "Base → ours", "Base → theirs"}
			seg.Group.Children(func() {
				for _, label := range labels {
					segment := seg.Segment().Label(h.liveText(label))
					segment.Children(func() { ui.Text(h.liveText(label)).Style(s.SingleLine(true)) })
				}
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
				ui.Icon(conflictIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Warning))
				ui.Text(compareLive(h, func() string {
					if hunks := h.state.conflicts.hunks; hunks > 0 {
						return h.textf("%[1]d conflicting hunks", hunks)
					}
					return h.text("Conflict")
				})).Style(s.TextColor(s.Palette.Warning), smallText(1))
			})
		})
	})
}

func (h *compareWindowHost) diffPathView(path string, compact bool) {
	style := s.Of(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8))
	if compact {
		style = s.Of(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(8))
	}
	ui.Row().Role(ui.RoleRegion).Label(h.liveText("File diff")).Style(style).Children(func() {
		ui.Text(path).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.Ellipsis("…"),
			s.Grow(1), s.MinWidth(0)).Tooltip(path)
	})
}

func (h *compareWindowHost) diffOptionsView() {
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
		h.iconActionButton("Toggle whitespace-only diff changes",
			"Alt+W · Hide or show whitespace-only changes", diffWhitespaceIcon,
			func() bool { return h.state.options.IgnoreWhitespace }, nil, h.toggleWhitespace)
		h.iconActionButton("Show whole file", wholeFileTooltip, wholeFileIcon,
			func() bool { return h.state.wholeDiff }, nil, h.toggleWholeFile)
		ui.DynamicOn(compareLive(h, func() bool { return h.state.diffSplit }), func(split bool) {
			icon := diffUnifiedIcon
			if split {
				icon = diffSplitIcon
			}
			h.iconActionButton("Toggle diff layout", "Toggle diff layout", icon,
				func() bool { return h.state.diffSplit }, nil, h.toggleDiffLayout)
		})
		ui.Show(compareLive(h, func() bool { return h.state.diffSplit }), func() {
			h.iconActionButton("Toggle diff connectors", "Toggle diff connectors", diffConnectorsIcon,
				func() bool { return h.state.diffConnectors }, nil, h.toggleDiffConnectors)
		})
		h.iconActionButton("Toggle diff line wrapping", "Toggle diff line wrapping", diffWrapIcon,
			func() bool { return h.state.diffWrap }, nil, h.toggleDiffWrap)
		h.iconActionButton("Toggle moved-line notes", "Toggle moved-line notes", diffMovedLinesIcon,
			func() bool { return h.state.diffMoved }, nil, h.toggleDiffMovedLines)
		h.iconActionButton("Save diff", "Save this diff to a file", exportIcon, nil, func() bool {
			_, patch := h.currentPatch()
			return patch == ""
		}, h.saveSelectedDiff)
		ui.DynamicOn(compareLive(h, func() bool { return h.state.maxDiff }), func(maximized bool) {
			label, tip, icon := "Maximize panel", "Give this panel the whole window", widenIcon
			if maximized {
				label, tip, icon = "Restore panel", "Show the side panes again", narrowIcon
			}
			h.iconActionButton(label, tip, icon, nil, nil, h.toggleMaximizeDiff)
		})
	})
}

type compareWindowFileDiffShown struct {
	loading           bool
	err, notice       string
	state             *editor.DiffState
	conflictReasonKey string
}

func (h *compareWindowHost) conflictReasons(path string) []string {
	if h.state.mode != compareModeConflicts {
		return nil
	}
	for _, conflict := range h.state.conflicts.check.Conflicts {
		if conflict.Path == path {
			return conflict.Messages
		}
	}
	return nil
}

func (h *compareWindowHost) fileDiffBodyView(path string, compact bool) {
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, func() compareWindowFileDiffShown {
		return compareWindowFileDiffShown{
			loading:           h.state.diffLoading,
			err:               h.state.diffError,
			notice:            h.state.diffNotice,
			state:             h.state.diffState,
			conflictReasonKey: strings.Join(h.conflictReasons(path), "\x00"),
		}
	}), func(now compareWindowFileDiffShown) {
		switch {
		case now.loading:
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner().Label(h.liveText("Loading diff"))
				ui.Text(h.liveText("Loading diff…")).Style(muted)
			})
		case now.err != "":
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger))
				h.actionTextButton("Try again", false, nil, h.retryFileDiff)
			})
		case now.state != nil:
			if now.notice != "" {
				ui.Text(now.notice).Style(muted, smallText(1))
			}
			editor.DiffView(now.state).Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
		case now.conflictReasonKey != "":
			ui.Column().Style(center).Children(func() {
				ui.Column().Style(s.MaxWidth(s.Percent(90)), s.Padding(14, 16), s.Gap(10), s.BorderWidth(1),
					s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
					themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius + 2) })).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Icon(conflictIcon).Style(s.FontSize(16), s.NoShrink(true), s.TextColor(s.Palette.Warning))
						ui.Text(h.liveText("No textual diff")).Style(s.FontWeight(s.Bold))
					})
					ui.Text(h.liveText("This conflict has no text to compare, as a binary file, a link or a mode change. Git said:")).
						Style(muted, smallText(1))
					ui.Column().Style(s.Gap(4), s.Padding(8, 10), s.Background(s.Palette.Background),
						themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).Children(func() {
						for _, reason := range strings.Split(now.conflictReasonKey, "\x00") {
							ui.Text(reason).Selectable().Style(s.Font(h.settings.BufferFont), smallText(1))
						}
					})
				})
			})
		default:
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("No textual diff")).Style(muted)
			})
		}
	})
}

func (h *compareWindowHost) conflictsView() {
	type shown struct {
		loading, unread bool
		err, from, to   string
		conflicts       int
	}
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, func() shown {
		return shown{
			loading:   h.state.filesLoading,
			unread:    h.state.appliedFrom == "" && !h.state.filesLoading && h.state.conflicts.err == "",
			err:       h.state.conflicts.err,
			from:      shortCompareRef(h.state.appliedFrom),
			to:        shortCompareRef(h.state.appliedTo),
			conflicts: len(h.state.conflicts.check.Conflicts),
		}
	}), func(now shown) {
		switch {
		case now.loading:
			ui.Row().Style(center, s.Gap(8)).Children(func() {
				ui.Spinner().Label(h.liveText("Checking for conflicts"))
				ui.Text(h.liveText("Checking for conflicts…")).Style(muted)
			})
		case now.unread:
			ui.Column().Style(center, s.Gap(6)).Children(func() {
				ui.Text(h.liveText("Choose two refs, then Compare.")).Style(s.FontWeight(s.Bold))
				ui.Text(h.liveText("Conflicts checks whether merging the second ref into the first would conflict.")).
					Style(muted, s.TextAlign(s.Center))
			})
		case now.err != "":
			ui.Column().Style(center, s.Gap(10)).Children(func() {
				ui.Text(h.liveText("The merge could not be checked.")).Style(s.FontWeight(s.Bold))
				ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger), s.TextAlign(s.Center))
				h.actionTextButton("Try again", false, nil, h.begin)
			})
		default:
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
				s.Overflow(s.Clip)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
						ui.Icon(lockIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
						ui.Text(h.liveText("Read-only")).Style(s.TextColor(s.Palette.Accent), smallText(1))
					}).Tooltip(h.liveText("This check merges in memory. Nothing in your working tree, index or branches changes."))
					if now.conflicts == 0 {
						ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
							ui.Icon(commandSuccessIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Success))
							ui.Text(h.textf("No conflicts: %[2]s merges into %[1]s cleanly", now.from, now.to)).
								Style(s.TextColor(s.Palette.Success), smallText(1))
						})
					} else {
						ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
							ui.Icon(conflictIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Warning))
							ui.Text(h.textf("%[3]d files would conflict merging %[2]s into %[1]s",
								now.from, now.to, now.conflicts)).
								Style(s.TextColor(s.Palette.Warning), smallText(1))
						})
					}
				})
				if now.conflicts == 0 {
					ui.Column().Style(center).Children(func() {
						ui.Text(h.liveText("Nothing needs resolving before this merge.")).Style(muted)
					})
					return
				}
				h.filesLayout(ui.Current())
			})
		}
	})
}

func (h *compareWindowHost) commitHash(commit repository.Commit) string {
	if commit.ShortHash != "" {
		return commit.ShortHash
	}
	return commit.Hash[:min(len(commit.Hash), 7)]
}

func (h *compareWindowHost) commitListPane(compact bool) {
	style := s.Of(s.Width(compareWindowFileListWidth), s.MinWidth(compareWindowFileListWidth),
		s.MaxWidth(compareWindowFileListWidth), s.Height(s.Fill), s.MinHeight(0), s.Gap(7))
	if compact {
		style = s.Of(s.Width(s.Fill), s.Height(s.Percent(30)), s.MinHeight(100), s.MaxHeight(200),
			s.MinWidth(0), s.Gap(7))
	}
	ui.Column().Style(style).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(compareLive(h, func() string { return h.text("Commits") }), func(title string) {
				paneTitle(folderIcon, title)
			})
			ui.Spacer()
			ui.Text(compareLive(h, func() string { return strconv.Itoa(len(h.shownCommits())) })).
				Style(s.TextColor(s.Palette.TextMuted), smallText(1))
			h.iconActionButton("Collapse list pane", "Collapse list pane", narrowIcon, nil, nil, h.toggleListCollapsed)
		})
		items := compareLive(h, func() []repository.Commit {
			if h.effectiveTab() == compareTabFiles {
				return nil
			}
			return h.shownCommits()
		})
		ui.DynamicOn(compareLive(h, func() bool {
			return len(h.shownCommits()) == 0 && h.effectiveTab() != compareTabFiles
		}), func(empty bool) {
			if empty {
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ref := shortCompareRef(h.state.appliedTo)
					if h.state.tab == compareTabBehind {
						ref = shortCompareRef(h.state.appliedFrom)
					}
					ui.Text(h.textf("No commits only in %s.", ref)).Style(s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			list := ui.List(items, func(commit repository.Commit) string { return commit.Hash },
				func(commit repository.Commit, row ui.ListRow) {
					selected := row.Selected
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.MinWidth(0),
						s.Padding(7, 8)).Children(func() {
						ui.Box().Style(s.Width(2), s.Height(26), cornerRadius(1), s.NoShrink(true),
							s.Background(s.Palette.Accent)).Style(s.Dynamic(func() s.Attr {
							if selected() {
								return s.Background(s.Palette.AccentText)
							}
							return s.Background(s.Palette.Accent)
						}))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Text(commitSubject(commit)).Style(s.SingleLine(true), s.Ellipsis("…"))
							ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
								ui.Text(h.commitHash(commit)).Style(s.TextColor(s.Palette.TextMuted), smallText(1))
								if commit.AuthorName != "" {
									ui.Text(commit.AuthorName).Style(s.TextColor(s.Palette.TextMuted),
										smallText(1), s.SingleLine(true), s.MinWidth(0), s.Ellipsis("…"))
								}
							})
						})
					})
				})
			list.Label(h.liveText("Commits"))
			list.RowLabel(func(commit repository.Commit) string {
				return h.commitHash(commit) + " " + commitSubject(commit)
			})
			list.RowStyle(s.Hover(s.Background(s.Palette.SurfaceHover)))
			list.Select(h.commitListSelection)
			list.Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
		})
	})
}

func (h *compareWindowHost) commitsView(window *ui.Context) {
	compact := func() bool {
		return window.Size().Get().Width < compareWindowCompactWidth
	}
	ui.DynamicOn(compact, func(compact bool) {
		ui.DynamicOn(compareLive(h, func() compareWindowPaneFlags {
			return compareWindowPaneFlags{maximized: h.state.maxDiff, listCollapsed: h.state.listCollapsed}
		}), func(pane compareWindowPaneFlags) {
			if pane.maximized {
				h.commitDetailPane(compact, true)
				return
			}
			if pane.listCollapsed {
				h.commitDetailPane(compact, false)
				return
			}
			if compact {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
					s.Overflow(s.Clip)).Children(func() {
					h.commitListPane(true)
					ui.Divider().Style(s.Width(s.Fill))
					h.commitDetailPane(true, false)
				})
				return
			}
			ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
				s.Overflow(s.Clip)).Children(func() {
				h.commitListPane(false)
				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border), s.NoShrink(true))
				h.commitDetailPane(false, false)
			})
		})
	})
}

func (h *compareWindowHost) commitDetailPane(compact, hideFiles bool) {
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	ui.DynamicOn(compareLive(h, func() string {
		commit, _ := h.selectedCommit()
		return commit.Hash
	}), func(hash string) {
		commit, ok := h.selectedCommit()
		if !ok {
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("Select a commit to see its files and diff.")).
					Style(s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		detailStyle := s.Of(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Gap(8), s.Overflow(s.Clip))
		if compact || hideFiles {
			detailStyle = s.Of(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
				s.Overflow(s.Clip))
		}
		ui.Column().Style(detailStyle).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				if h.state.listCollapsed && !h.state.maxDiff {
					h.iconActionButton("Expand list pane", "Expand list pane", widenIcon, nil, nil, h.toggleListCollapsed)
				}
				ui.Text(h.commitHash(commit)).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent),
					s.SingleLine(true)).Tooltip(commit.Hash)
				ui.Text(commitSubject(commit)).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true),
					s.Ellipsis("…")).Tooltip(commitSubject(commit))
				if commit.AuthorName != "" {
					ui.Text(commit.AuthorName).Style(s.TextColor(s.Palette.TextMuted), smallText(1),
						s.SingleLine(true), s.NoShrink(true))
				}
			})
			h.commitMessageView(commit)
			ui.Divider().Style(s.Width(s.Fill))
			if hideFiles || h.state.maxDiff {
				h.commitDiffPane(compact, true)
				return
			}
			if compact {
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
					s.Overflow(s.Clip)).Children(func() {
					h.commitFilesPane(true)
					ui.Divider().Style(s.Width(s.Fill))
					h.commitDiffPane(true, false)
				})
			} else {
				ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(8),
					s.Overflow(s.Clip)).Children(func() {
					h.commitFilesPane(false)
					ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border), s.NoShrink(true))
					h.commitDiffPane(false, false)
				})
			}
		})
	})
}

func (h *compareWindowHost) commitMessageView(commit repository.Commit) {
	type messageState struct {
		loading, erroring bool
		err               string
		summary, desc     string
	}
	ui.DynamicOn(compareLive(h, func() messageState {
		message := h.state.commits.message
		return messageState{
			loading:  message.loading,
			erroring: message.error != "",
			err:      message.error,
			summary:  message.message.Summary,
			desc:     message.message.Description,
		}
	}), func(now messageState) {
		switch {
		case now.loading:
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner().Label(h.liveText("Commit message"))
				ui.Text(h.liveText("Commit message")).Style(s.TextColor(s.Palette.TextMuted), smallText(1))
			})
		case now.erroring:
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger), smallText(1))
				h.actionTextButton("Try again", false, nil, func() {
					if current, ok := h.selectedCommit(); ok {
						h.requestCommitMessage(current)
					}
				})
			})
		case now.summary != "" || now.desc != "":
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(110), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(4)).Children(func() {
					if now.summary != "" {
						ui.Text(now.summary).Selectable().Style(s.FontWeight(s.Bold), s.Font(h.settings.BufferFont),
							s.NoWrap(true))
					}
					if now.desc != "" {
						ui.Text(now.desc).Selectable().Style(s.Font(h.settings.BufferFont), smallText(1))
					}
				})
			})
		default:
			if commit.Subject != "" {
				ui.Text(commit.Subject).Selectable().Style(s.Font(h.settings.BufferFont))
			}
		}
	})
}

func (h *compareWindowHost) commitFilesPane(compact bool) {
	style := s.Of(s.Width(220), s.MinWidth(220), s.MaxWidth(220), s.Height(s.Fill), s.MinHeight(0), s.Gap(6))
	if compact {
		style = s.Of(s.Width(s.Fill), s.Height(s.Percent(34)), s.MinHeight(100), s.MaxHeight(200),
			s.MinWidth(0), s.Gap(6))
	}
	ui.Column().Style(style).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5), s.MinWidth(0)).Children(func() {
			ui.DynamicOn(compareLive(h, func() string { return h.text("Changed files") }), func(title string) {
				paneTitle(folderIcon, title)
			})
			ui.Spacer()
			ui.Text(compareLive(h, func() string { return strconv.Itoa(len(h.state.commits.files)) })).
				Style(s.TextColor(s.Palette.TextMuted), smallText(1))
			h.fileTreeToggleButton()
		})
		type filesShown struct {
			loading, erroring, empty bool
			err                      string
		}
		ui.DynamicOn(compareLive(h, func() filesShown {
			state := &h.state.commits
			return filesShown{
				loading:  state.filesLoading && len(state.files) == 0,
				erroring: state.filesError != "",
				err:      state.filesError,
				empty:    !state.filesLoading && state.filesError == "" && len(state.files) == 0,
			}
		}), func(now filesShown) {
			switch {
			case now.loading:
				ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner().Label(h.liveText("Loading diff"))
					ui.Text(h.liveText("Loading diff…")).Style(s.TextColor(s.Palette.TextMuted))
				})
			case now.erroring:
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger), s.TextAlign(s.Center))
					h.actionTextButton("Try again", false, nil, h.retryCommitFiles)
				})
			case now.empty:
				ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(h.liveText("This commit changes no files")).Style(s.TextColor(s.Palette.TextMuted))
				})
			default:
				h.commitFileListView()
			}
		})
	})
}

func (h *compareWindowHost) commitFileItems() []commitFileRow {
	commit, ok := h.selectedCommit()
	if !ok {
		return nil
	}
	return commitFileRows(commit.Hash, h.state.commits.files, h.state.commits.fileRows)
}

func (h *compareWindowHost) commitFileListView() {
	items := compareLive(h, h.commitFileItems)
	list := ui.List(items, func(item commitFileRow) string {
		return compareWindowRowKey(item.tree)
	}, func(item commitFileRow, row ui.ListRow) {
		if item.tree.isDirectory() {
			directory := ui.ButtonBase()
			key := compareWindowRowKey(item.tree)
			collapseKey := fileTreeCollapseKey(compareWindowCommitTreeScope, item.tree.path)
			directory.Style(s.Grow(1), s.MinWidth(0), s.Gap(7), s.Align(s.Center),
				s.Padding(6, 8, 6, float32(8+treeIndentStep*item.tree.depth)))
			directory.Label(compareLive(h, func() string {
				if h.state.collapsedDirs[collapseKey] {
					return h.text("Expand directory") + " " + item.tree.path
				}
				return h.text("Collapse directory") + " " + item.tree.path
			})).Tooltip(item.tree.path)
			directory.OnClick(handler(func() {
				if h.closed {
					return
				}
				if index := compareWindowRowIndex(h.state.commits.fileRows, key); index >= 0 {
					h.selectCommitFileRow(index)
				}
			}))
			directory.Children(func() {
				ui.DynamicOn(compareLive(h, func() bool { return h.state.collapsedDirs[collapseKey] }), func(collapsed bool) {
					treeDisclosure(collapsed, s.Palette.TextMuted)
					ui.Icon(folderIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Accent))
					ui.Text(item.tree.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
				})
			})
			return
		}
		file := item.file
		selected := row.Selected
		element := ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.MinWidth(0),
			s.Padding(6, 8, 6, float32(8+16*item.tree.depth)))
		element.Children(func() {
			fileTypeMark(file.Path, 13, row.Selected)
			ui.Text(item.tree.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).Tooltip(file.Path)
			h.compareFileDiffStat(file, row.Selected)
			statusSlot(statusLetter(file.Status), s.Dynamic(func() s.Attr {
				if selected() {
					return statusLetterOnHighlight(statusLetter(file.Status))
				}
				return s.TextColor(s.Palette.Warning)
			}))
		})
	})
	list.Label(h.liveText("Changed files"))
	list.RowLabel(func(item commitFileRow) string { return item.tree.name })
	list.RowStyle(s.Hover(s.Background(s.Palette.SurfaceHover)))
	list.Select(h.commitFileSelection)
	list.Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
}

func (h *compareWindowHost) commitDiffPane(compact, maximized bool) {
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, func() string { return h.state.commits.diffPath }), func(path string) {
		if path == "" {
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("Select a file to see its diff.")).Style(muted)
			})
			return
		}
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(7)).Children(func() {
			if compact {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.MinWidth(0)).Children(func() {
					h.diffPathView(path, true)
					h.diffOptionsView()
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
					h.diffPathView(path, false)
					h.diffOptionsView()
				})
			}
			h.commitDiffBodyView(path)
		})
	})
}

type compareWindowCommitDiffShown struct {
	loading bool
	err     string
	notice  string
	state   *editor.DiffState
	media   *mediaReview
}

func (h *compareWindowHost) commitDiffBodyView(path string) {
	center := s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center))
	muted := s.TextColor(s.Palette.TextMuted)
	ui.DynamicOn(compareLive(h, func() compareWindowCommitDiffShown {
		state := &h.state.commits
		return compareWindowCommitDiffShown{
			loading: state.diffLoading,
			err:     state.diffError,
			notice:  h.state.diffNotice,
			state:   state.diffState,
			media:   state.diffMedia,
		}
	}), func(now compareWindowCommitDiffShown) {
		switch {
		case now.loading:
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Spinner().Label(h.liveText("Loading diff"))
				ui.Text(h.liveText("Loading diff…")).Style(muted)
			})
		case now.err != "":
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Text(now.err).Selectable().Style(s.TextColor(s.Palette.Danger))
				h.actionTextButton("Try again", false, nil, h.retryCommitFileDiff)
			})
		case now.state != nil:
			if now.notice != "" {
				ui.Text(now.notice).Style(muted, smallText(1))
			}
			editor.DiffView(now.state).Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0))
		case now.media != nil:
			h.mediaReviewView(now.media, path)
		default:
			ui.Column().Style(center).Children(func() {
				ui.Text(h.liveText("No textual diff")).Style(muted)
			})
		}
	})
}

func (h *compareWindowHost) mediaReviewView(media *mediaReview, path string) {
	if media == nil {
		return
	}
	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Gap(12)).Children(func() {
		h.mediaSideView("Before", path, media.old)
		h.mediaSideView("After", path, media.new)
	})
}

func (h *compareWindowHost) mediaSideView(label, path string, preview mediaPreview) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Gap(6), s.Padding(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(h.text(label)).Style(s.FontWeight(s.Bold), s.Grow(1))
			if preview.width > 0 {
				ui.Textf("%d × %d", preview.width, preview.height).
					Style(s.TextColor(s.Palette.TextMuted), smallText(1))
			}
		})
		switch {
		case !preview.present:
			h.mediaMessage("No file on this side", "")
		case preview.unavailable != "":
			h.mediaMessage("Preview unavailable", preview.unavailable)
		case preview.problem != "" || preview.bitmap == nil:
			problem := preview.problem
			if problem == "" {
				problem = "This side could not be decoded"
			}
			h.mediaMessage("Preview unavailable", problem)
		default:
			ui.Image(preview.bitmap).Fit(ui.Contain).Role(ui.RoleImage).
				Label(h.textf("%s image: %s", h.text(label), path)).
				Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
		}
	})
}

func (h *compareWindowHost) mediaMessage(title, detail string) {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill),
		s.Align(s.Center), s.Justify(s.Center), s.Gap(4)).Children(func() {
		ui.Text(h.text(title)).Style(s.TextColor(s.Palette.TextMuted))
		if detail != "" {
			ui.Text(h.text(detail)).Style(s.TextColor(s.Palette.TextMuted), smallText(1), s.TextAlign(s.Center))
		}
	})
}
