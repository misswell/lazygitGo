package app

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalRepositoryGroup struct {
	kind   int
	custom string
}

type professionalRepositoryChoice struct {
	group      professionalRepositoryGroup
	name, path string
	count      int
	collapsed  bool
}

func (row professionalRepositoryChoice) key() string {
	if row.path != "" {
		return row.path
	}
	return "\x00" + strconv.Itoa(row.group.kind) + "/" + row.group.custom
}

// Keep the popover's search and folds independent of Home. A custom group
// may have the same display name as a built-in group.
func (a *app) professionalRepositoryChoices(root, query string, folded map[professionalRepositoryGroup]bool) []professionalRepositoryChoice {
	groups := make(map[professionalRepositoryGroup][]professionalRepositoryChoice)
	var order []professionalRepositoryGroup
	root = cleanRecentPath(root)
	for _, index := range filterRecent(a.recentRepositories, query) {
		repo := a.recentRepositories[index]
		if repo.Path == "" || cleanRecentPath(repo.Path) == root {
			continue
		}
		group := professionalRepositoryGroup{kind: professionalRecentGroup(repo)}
		if name := strings.TrimSpace(repo.Group); name != "" {
			group = professionalRepositoryGroup{kind: len(professionalRecentGroupLabels), custom: name}
		}
		if _, ok := groups[group]; !ok {
			order = append(order, group)
		}
		groups[group] = append(groups[group], professionalRepositoryChoice{group: group, name: repo.displayName(), path: repo.Path})
	}
	slices.SortFunc(order, func(x, y professionalRepositoryGroup) int {
		if x.kind != y.kind {
			return x.kind - y.kind
		}
		return strings.Compare(x.custom, y.custom)
	})
	var rows []professionalRepositoryChoice
	for _, group := range order {
		name := group.custom
		if name == "" {
			name = tr(professionalRecentGroupLabels[group.kind])
		}
		rows = append(rows, professionalRepositoryChoice{group: group, name: name, count: len(groups[group]), collapsed: folded[group]})
		if !folded[group] {
			rows = append(rows, groups[group]...)
		}
	}
	return rows
}

func (a *app) professionalRepositoryPicker(button ui.Element, root string) {
	open := ui.NewSignal(false)
	button.HasPopup(ui.PopupDialog).OnClick(handler(func() { open.Set(!open.Peek()) }))
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr("Repositories")).Style(s.Direction(s.Vertical), s.Width(360),
			s.MaxWidth(s.Percent(94)), s.Height(400), s.MaxHeight(s.Percent(80)), s.Padding(10), s.Gap(6))
		folded := map[professionalRepositoryGroup]bool{}
		query := ui.NewSignal("")
		selected := ui.NewSignal("")
		ui.Watch(query.Get, func(_, _ string) {
			clear(folded)
			selected.Set("")
		})
		choices := ui.NewMemoFunc(live(func() []professionalRepositoryChoice {
			return a.professionalRepositoryChoices(root, query.Get(), folded)
		}), slices.Equal[[]professionalRepositoryChoice])
		activate := func(path string) {
			open.Set(false)
			if a.openTab != nil {
				a.openTab(path, a.pickerOpenPolicy())
			} else {
				a.openRecent(path)
			}
		}
		field := searchField(query).Placeholder(tr("Search repositories"))
		recordedField(field.Element).Label(tr("Search repositories")).AutoFocus()
		field.OnKey(safeEventBool(func(event ui.KeyEvent) bool {
			if event.Mods != 0 || event.Key != ui.KeyUp && event.Key != ui.KeyDown {
				return false
			}
			var paths []string
			for _, row := range choices.Peek() {
				if row.path != "" {
					paths = append(paths, row.path)
				}
			}
			if n := len(paths); n > 0 {
				i := slices.Index(paths, selected.Peek())
				if event.Key == ui.KeyUp {
					i = max(0, i) + n - 1
				} else {
					i++
				}
				selected.Set(paths[i%n])
			}
			return true
		}))
		field.OnSubmit(handler(func() {
			var target string
			for _, row := range choices.Peek() {
				if row.path == "" || selected.Peek() != "" && selected.Peek() != row.path {
					continue
				}
				if target != "" {
					return
				}
				target = row.path
			}
			if target != "" {
				activate(target)
			}
		}))
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(menuCheckIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
			ui.Text(repoName(root)).Tooltip(root).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Bold))
			if a.openHomeTab != nil {
				navButton(tr("Open folder")).OnClick(handler(func() { open.Set(false); a.openHomeTab() }))
			}
		})
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(2)).Children(func() {
				ui.Show(func() bool { return len(choices.Get()) == 0 }, func() {
					ui.Text(tr("No matching repositories")).Style(s.TextColor(s.Palette.TextMuted))
				})
				ui.For(choices.Get, professionalRepositoryChoice.key, func(row professionalRepositoryChoice) {
					item := navButtonBase().Label(row.name)
					item.Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(6, 8), s.Gap(5), s.Align(s.Center),
						s.Hover(s.Background(s.Palette.SurfaceHover)))
					if row.path == "" {
						item.OnClick(handler(func() {
							selected.Set("")
							folded[row.group] = !folded[row.group]
						}))
						item.Children(func() {
							icon := chevronDownIcon
							if row.collapsed {
								icon = chevronRightIcon
							}
							ui.Icon(icon).Style(s.FontSize(12))
							ui.Text(row.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Bold))
							ui.Text(strconv.Itoa(row.count)).Style(s.TextColor(s.Palette.TextMuted))
						})
						return
					}
					chosen := func() bool { return selected.Get() == row.path }
					item.Style(s.When(chosen, s.Background(s.Palette.Accent.Alpha(0.18))))
					ui.Watch(chosen, func(on, _ bool) {
						if on {
							item.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					})
					item.Tooltip(row.path).OnClick(handler(func() { activate(row.path) }))
					item.Children(func() {
						ui.Text(row.name).Style(s.SingleLine(true), s.MinWidth(0), s.MaxWidth(150))
						ui.Text(row.path).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
					})
				})
			})
		})
	})
}
