package app

import (
	"strings"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalBranchSwitchState struct {
	open              bool
	query             string
	selected          string
	search            ui.Element
	scroll            *ui.ScrollState
	restore           focusRestoreTarget
	doubleClickSwitch bool
}

type professionalBranchSwitchItem struct {
	Branch       repository.Branch
	TipUnix      int64
	Elsewhere    bool
	WorktreePath string
}

func (a *app) professionalBranchSwitchHead() string {
	for _, branch := range a.snapshot.Branches {
		if branch.Head && !branch.DetachedHead && branch.Name != "" {
			return branch.Name
		}
	}
	if a.snapshot.Head == "" && a.snapshot.Branch != "" && a.snapshot.Branch != "(no branch)" {
		return a.snapshot.Branch
	}
	return ""
}

func (a *app) professionalBranchSwitchItems() []professionalBranchSwitchItem {
	query := strings.ToLower(strings.TrimSpace(a.professionalBranchSwitch.query))
	items := make([]professionalBranchSwitchItem, 0, len(a.snapshot.Branches))
	for _, branch := range a.snapshot.Branches {
		if branch.Name == "" || branch.DetachedHead {
			continue
		}
		if query != "" && !professionalBranchSwitchMatches(branch, query) {
			continue
		}
		item := professionalBranchSwitchItem{
			Branch:    branch,
			Elsewhere: a.professionalBranchCheckedOutElsewhere(branch.Name),
		}
		if tip, ok := a.branchTips[branch.Name]; ok {
			item.TipUnix = tip.Unix
		}
		if item.Elsewhere {
			if worktree, ok := a.branchWorktree(branch.Name); ok {
				item.WorktreePath = worktree.Path
			}
		}
		items = append(items, item)
	}
	return items
}

func professionalBranchSwitchMatches(branch repository.Branch, query string) bool {
	label := strings.Join([]string{
		branch.Name,
		branch.DisplayName,
		branch.Subject,
		branch.UpstreamRemote,
		branch.UpstreamBranch,
	}, "\x00")
	return strings.Contains(strings.ToLower(label), query)
}

func (a *app) ensureProfessionalBranchSwitchSelection(preferHead bool) bool {
	state := &a.professionalBranchSwitch
	items := a.professionalBranchSwitchItems()
	if len(items) == 0 {
		changed := state.selected != ""
		state.selected = ""
		return changed
	}
	for _, item := range items {
		if item.Branch.Name == state.selected {
			return false
		}
	}
	selected := items[0].Branch.Name
	if preferHead {
		if head := a.professionalBranchSwitchHead(); head != "" {
			for _, item := range items {
				if item.Branch.Name == head {
					selected = head
					break
				}
			}
		}
	}
	changed := state.selected != selected
	state.selected = selected
	return changed
}

func (a *app) openProfessionalBranchSwitch() {
	if a == nil {
		return
	}
	if a.professionalBranchSwitch.open {
		if a.professionalBranchSwitch.search.Valid() {
			a.professionalBranchSwitch.search.Focus()
		}
		return
	}
	if a.state != stateReady || a.modalOpen() ||
		(a.shellOverlayOpen != nil && a.shellOverlayOpen()) {
		return
	}
	preference := a.professionalBranchSwitch.doubleClickSwitch
	pane := ""
	if a.keyWindow != nil {
		pane = a.focusedKeyboardPane()
	} else {
		pane = a.keyboardLastPane
	}
	a.professionalBranchSwitch = professionalBranchSwitchState{
		open:              true,
		restore:           focusRestoreTarget{app: a, pane: pane},
		doubleClickSwitch: preference,
	}
	a.ensureProfessionalBranchSwitchSelection(true)
	a.requestBranchTips(false)
	redraw()
}

func (a *app) closeProfessionalBranchSwitch(restore bool) {
	if a == nil || !a.professionalBranchSwitch.open {
		return
	}
	state := &a.professionalBranchSwitch
	target := state.restore
	state.open = false
	state.query = ""
	state.selected = ""
	state.search = ui.Element{}
	state.scroll = nil
	state.restore = focusRestoreTarget{}
	if restore && target.app == a && target.pane != "" && !a.modalOpen() {
		a.keyboardFocus = target.pane
	}
	redraw()
}

func (a *app) setProfessionalBranchSwitchQuery(query string) {
	state := &a.professionalBranchSwitch
	state.query = query
	state.selected = ""
	a.ensureProfessionalBranchSwitchSelection(true)
}

func (a *app) moveProfessionalBranchSwitch(delta int) {
	a.ensureProfessionalBranchSwitchSelection(false)
	items := a.professionalBranchSwitchItems()
	if len(items) == 0 {
		return
	}
	at := 0
	for i, item := range items {
		if item.Branch.Name == a.professionalBranchSwitch.selected {
			at = i
			break
		}
	}
	at = (at + delta + len(items)) % len(items)
	a.professionalBranchSwitch.selected = items[at].Branch.Name
	redraw()
}

func (a *app) selectProfessionalBranchSwitch(name string) {
	for _, item := range a.professionalBranchSwitchItems() {
		if item.Branch.Name == name {
			if a.professionalBranchSwitch.selected != name {
				a.professionalBranchSwitch.selected = name
				redraw()
			}
			return
		}
	}
}

func (a *app) activateSelectedProfessionalBranchSwitch() {
	a.activateProfessionalBranchSwitch(a.professionalBranchSwitch.selected)
}

func (a *app) activateProfessionalBranchSwitch(name string) {
	if name == "" || a.actionBusy || !a.canMutateGitWorkspace() {
		return
	}
	var branch repository.Branch
	found := false
	for _, item := range a.professionalBranchSwitchItems() {
		if item.Branch.Name == name {
			branch, found = item.Branch, true
			break
		}
	}
	if !found || branch.Head || branch.DetachedHead ||
		a.professionalBranchCheckedOutElsewhere(branch.Name) {
		return
	}
	a.closeProfessionalBranchSwitch(true)
	a.checkoutBranch(branch.Name)
}

func (a *app) confirmProfessionalBranchSwitchMerge(branch repository.Branch) {
	if a.confirm != nil {
		return
	}
	if branch.Head || branch.DetachedHead || a.actionBusy || !a.canMutateGitWorkspace() {
		return
	}
	a.confirmMergeBranch(branch)
	if a.confirm == nil {
		return
	}
	run := a.confirm.run
	a.confirm.run = func() {
		if run != nil {
			run()
		}
		a.closeProfessionalBranchSwitch(true)
	}
}

func (a *app) professionalBranchSwitchModal() {
	modalOverlay(func() bool { return a.professionalBranchSwitch.open }, a.professionalBranchSwitchDialog)
}

func (a *app) professionalBranchSwitchDialog() {
	back := modalBackdrop()
	modalEnter(back)
	a.registerTerminalModalShortcuts(back)
	back.OverlayShortcut(0, ui.KeyUp, handler(func() { a.moveProfessionalBranchSwitch(-1) }))
	back.OverlayShortcut(0, ui.KeyDown, handler(func() { a.moveProfessionalBranchSwitch(1) }))
	back.OverlayShortcut(0, ui.KeyEnter, handler(a.activateSelectedProfessionalBranchSwitch))
	back.OverlayShortcut(0, ui.KeyEscape, handler(func() { a.closeProfessionalBranchSwitch(true) }))
	ui.Watch(func() uint64 {
		trackUI()
		return a.snapshotSeq
	}, func(_, _ uint64) {
		if a.professionalBranchSwitch.open && a.ensureProfessionalBranchSwitchSelection(true) {
			redraw()
		}
	})
	back.Children(func() {
		panel := ui.Column().Role(ui.RoleDialog).Label(tr("Switch branch")).
			Style(s.Width(640), s.MaxWidth(s.Percent(94)), s.Height(540), s.MaxHeight(s.Percent(88)),
				s.Padding(18), s.Gap(12), s.Background(s.Palette.Background),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				themed(func(t *ui.Theme) s.Attr {
					return s.Radius(chromeRadius(t.Radius + 4))
				}))
		panel.OnPressOutside(handler(func() {
			if a.confirm == nil {
				a.closeProfessionalBranchSwitch(true)
			}
		}))
		panel.Children(func() {
			muted := s.TextColor(s.Palette.TextMuted)
			ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Icon(branchIcon).Style(s.FontSize(20), s.TextColor(s.Palette.Accent), s.NoShrink(true))
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(tr("Switch branch")).Style(s.FontSize(19), s.FontWeight(s.Bold))
					ui.Text(live(func() string {
						if head := a.professionalBranchSwitchHead(); head != "" {
							return tr("Current branch") + " · " + head
						}
						return tr("Local branches")
					})).Style(muted, smallText(1), s.SingleLine(true))
				})
				iconButton("Close", "Escape", closeIcon, nil, func() {
					a.closeProfessionalBranchSwitch(true)
				})
			})
			input := textInput(bindFunc(
				func() string { return a.professionalBranchSwitch.query },
				a.setProfessionalBranchSwitchQuery,
			)).Placeholder(tr("Filter branches")).Search()
			input.OnSubmit(handler(a.activateSelectedProfessionalBranchSwitch))
			field := recordedField(input.Element).Label(tr("Search branches")).
				AutoFocus().Ref(&a.professionalBranchSwitch.search)
			field.OnKey(safeEventBool(func(event ui.KeyEvent) bool {
				if event.Mods != 0 {
					return false
				}
				switch event.Key {
				case ui.KeyEscape:
					a.closeProfessionalBranchSwitch(true)
				case ui.KeyUp:
					a.moveProfessionalBranchSwitch(-1)
				case ui.KeyDown:
					a.moveProfessionalBranchSwitch(1)
				default:
					return false
				}
				return true
			}))
			ui.Divider()
			items := func() []professionalBranchSwitchItem {
				trackUI()
				return a.professionalBranchSwitchItems()
			}
			empty := func() bool { return len(items()) == 0 }
			ui.Show(live(empty), func() {
				ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center),
					s.Gap(8), s.Padding(24)).Children(func() {
					ui.Icon(searchIcon).Style(s.FontSize(25), s.TextColor(s.Palette.TextMuted))
					ui.Text(tr("No branches match")).Style(s.FontWeight(s.Bold))
				})
			}, func() {
				ui.ScrollView().TrackScroll(lazyScroll(&a.professionalBranchSwitch.scroll)).
					Style(s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Role(ui.RoleListBox).Label(tr("Local branches")).
						Style(s.Width(s.Fill), s.Gap(4), s.NoShrink(true)).Children(func() {
						ui.For(items, func(item professionalBranchSwitchItem) string {
							return item.Branch.Name
						}, a.professionalBranchSwitchRow)
					})
				})
			})
			ui.Divider()
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
				ui.Text(tr("↑↓ Navigate · Enter Switch · Escape Close")).
					Style(muted, smallText(1), s.Grow(1), s.MinWidth(120))
				recordedInput(ui.Checkbox(bindFunc(
					func() bool { return a.professionalBranchSwitch.doubleClickSwitch },
					func(on bool) { a.professionalBranchSwitch.doubleClickSwitch = on },
				), tr("Double-click to switch branches"))).
					Tooltip(tr("When on, clicking a branch selects it and double-clicking switches. When off, a single click switches."))
			})
		})
	})
}

func (a *app) professionalBranchSwitchRow(item professionalBranchSwitchItem) {
	branch := item.Branch
	display := branchDisplay(branch)
	head := a.professionalBranchSwitchHead()
	current := head != "" && branch.Name == head
	selected := liveBool(func() bool { return a.professionalBranchSwitch.selected == branch.Name })
	unavailable := current || item.Elsewhere
	tip := trf("Switch to %s", display)
	if current {
		tip = tr("Current branch")
	} else if item.Elsewhere {
		tip = trf("%s is checked out in another worktree", display)
		if item.WorktreePath != "" {
			tip += "\n" + trf("Open it there to change it: %s", item.WorktreePath)
		}
	}
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
		main := navButtonBase().Role(ui.RoleOption).Label(display).Tooltip(tip).
			AccessSelected(selected).Checked(liveBool(func() bool { return current }))
		main.Style(s.Direction(s.Horizontal), s.Grow(1), s.MinWidth(0), s.Height(42),
			s.Align(s.Center), s.Gap(8), s.Padding(0, 8),
			themed(func(t *ui.Theme) s.Attr {
				return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)))
			}),
			s.Dynamic(func() s.Attr {
				if selected() {
					return s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderWidth(1),
						s.BorderColor(s.Palette.Accent.Alpha(0.55)), s.TextColor(s.Palette.Text))
				}
				return s.Hover(s.Background(s.Palette.SurfaceHover))
			}))
		if unavailable {
			main.Disabled(true)
		} else {
			main.Disabled(liveBool(func() bool { return a.actionBusy || !a.canMutateGitWorkspace() }))
			main.OnClick(handler(func() {
				a.selectProfessionalBranchSwitch(branch.Name)
				if !a.professionalBranchSwitch.doubleClickSwitch {
					a.activateProfessionalBranchSwitch(branch.Name)
				}
			}))
			main.OnPointer(safeEvent(onDoubleClick(func() {
				if a.professionalBranchSwitch.doubleClickSwitch {
					a.selectProfessionalBranchSwitch(branch.Name)
					a.activateProfessionalBranchSwitch(branch.Name)
				}
			})))
		}
		ui.Watch(selected, func(chosen, _ bool) {
			if chosen {
				main.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
		main.Children(func() {
			ui.Box().Style(s.Width(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if current {
					ui.Icon(menuCheckIcon).Label(tr("Current branch")).
						Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
					return
				}
				ui.Icon(branchIcon).Style(s.FontSize(14), s.Dynamic(func() s.Attr {
					if selected() {
						return s.TextColor(s.Palette.Accent)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
			ui.Text(display).Style(s.Grow(1), s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Semibold),
				s.Dynamic(func() s.Attr {
					if unavailable {
						return s.TextColor(s.Palette.TextMuted)
					}
					return s.TextColor(s.Palette.Text)
				}))
			if item.Elsewhere {
				ui.Text(tr("Worktree")).Style(smallText(1), s.TextColor(s.Palette.Warning), s.NoShrink(true))
			}
			if item.TipUnix > 0 {
				ui.Text(relativeTime(time.Unix(item.TipUnix, 0))).
					Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
		})
		if !current {
			mergeLabel := tr("Merge into current")
			mergeTip := mergeLabel
			if head != "" {
				mergeTip = trf("Merge %s into %s?", display, head)
			}
			merge := navButtonBase().Label(mergeLabel).Tooltip(mergeTip)
			merge.Style(s.Direction(s.Horizontal), s.Height(42), s.NoShrink(true), s.Padding(0, 10),
				s.Align(s.Center), s.Justify(s.Center),
				themed(func(t *ui.Theme) s.Attr {
					return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
				}))
			merge.Disabled(liveBool(func() bool {
				return a.actionBusy || !a.canMutateGitWorkspace() || a.professionalBranchSwitchHead() == ""
			}))
			merge.OnClick(handler(func() { a.confirmProfessionalBranchSwitchMerge(branch) }))
			merge.Children(func() {
				ui.Text(tr("Merge into current")).
					Style(smallText(1), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		}
	})
}
