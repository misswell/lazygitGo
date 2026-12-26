package app

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Store hidden items too, so re-enabling one restores its chosen position.
type professionalNavigationItem struct {
	ID     string `json:"id"`
	Hidden bool   `json:"hidden,omitempty"`
}

type professionalNavigationTool struct {
	label   string
	icon    *ui.SVG
	section int
	panel   professionalAuxPanel
}

var professionalNavigationOrder = [...]string{"directory", "branches", "tags", "submodules", "search"}

var professionalNavigationTools = map[string]professionalNavigationTool{
	"directory":  {"Directory tree", folderIcon, sectionCode, professionalAuxNone},
	"branches":   {"Branches", branchesIcon, sectionBranches, professionalAuxBranches},
	"tags":       {"Tags", tagsIcon, sectionTags, professionalAuxTags},
	"submodules": {"Submodules", submodulesIcon, sectionSubmodules, professionalAuxSubmodules},
	"search":     {"Search", searchIcon, -1, professionalAuxNone},
}

// Always return a fresh slice. The shell shares settings across tabs.
func (a *app) professionalNavigationItems() []professionalNavigationItem {
	items := make([]professionalNavigationItem, 0, len(professionalNavigationOrder))
	seen := map[string]bool{}
	add := func(item professionalNavigationItem) {
		if _, known := professionalNavigationTools[item.ID]; known && !seen[item.ID] {
			seen[item.ID] = true
			items = append(items, item)
		}
	}
	for _, item := range a.settings.ProfessionalNavigation {
		add(item)
	}
	for _, id := range professionalNavigationOrder {
		add(professionalNavigationItem{ID: id})
	}
	return items
}

func (a *app) visibleProfessionalNavigation() []string {
	var ids []string
	for _, item := range a.professionalNavigationItems() {
		tool := professionalNavigationTools[item.ID]
		if !item.Hidden && (tool.section < 0 || a.sectionVisible(tool.section)) {
			ids = append(ids, item.ID)
		}
	}
	return ids
}

// A hidden shortcut must not leave an orphaned drawer on a returning tab,
// or reopen the tree by default on a compact window.
func (a *app) syncProfessionalNavigation() {
	for _, item := range a.professionalNavigationItems() {
		if !item.Hidden {
			continue
		}
		if item.ID == "directory" {
			a.professionalWorkspace.treeDefaultApplied = true
			a.professionalWorkspace.treeOpen = false
		}
		if panel := professionalNavigationTools[item.ID].panel; panel != professionalAuxNone && a.professional.auxPanel == panel {
			a.professional.auxPanel = professionalAuxNone
		}
	}
}

func (a *app) toggleProfessionalNavigation(id string) {
	items := a.professionalNavigationItems()
	for i, item := range items {
		if item.ID == id {
			items[i].Hidden = !item.Hidden
			a.settings.ProfessionalNavigation = items
			a.syncProfessionalNavigation()
			a.settingsChanged()
			return
		}
	}
}

func (a *app) moveProfessionalNavigation(source, target string) {
	items := a.professionalNavigationItems()
	from, to := -1, -1
	for i, item := range items {
		if item.ID == source {
			from = i
		}
		if item.ID == target {
			to = i
		}
	}
	if from < 0 || to < 0 || from == to {
		return
	}
	item := items[from]
	items = slices.Delete(items, from, from+1)
	a.settings.ProfessionalNavigation = slices.Insert(items, to, item)
	a.settingsChanged()
}

func (a *app) professionalNavigationButton(id string) {
	tool := professionalNavigationTools[id]
	switch id {
	case "directory":
		a.professionalRailButton(tool.label, "Toggle directory tree", tool.icon,
			func() bool { return a.professionalWorkspace.treeOpen }, nil, a.toggleParityDirectory)
	case "search":
		disabled := func() bool { return a.showFileSearch == nil && a.showCommandPalette == nil }
		a.professionalRailButton("Search files", "Search commands", tool.icon, nil, disabled, func() {
			if a.showCommandPalette != nil {
				a.showCommandPalette()
			} else if a.showFileSearch != nil {
				a.showFileSearch()
			}
		})
	default:
		label := a.sectionLabel(tool.section)
		a.professionalRailButton(label, label, tool.icon,
			func() bool { return a.professionalRailSelected(tool.panel) }, nil,
			func() { a.toggleProfessionalAux(tool.panel) })
	}
}

type professionalNavigationDrag struct{ id string }

func (a *app) professionalNavigationConfiguration() {
	// This button lives outside the ordered set, even when all five are hidden.
	open := ui.NewSignal(false)
	button := a.professionalRailButton("Navigation configuration", "Navigation configuration", layoutIcon,
		open.Get, nil, func() { open.Set(!open.Peek()) })
	button.HasPopup(ui.PopupDialog)
	ui.Popover(button, open, func(panel ui.Element) {
		panel.Role(ui.RoleDialog).Label(tr("Navigation configuration")).Style(s.Direction(s.Vertical),
			s.Width(300), s.MaxWidth(s.Percent(90)), s.MaxHeight(s.Percent(90)), s.Gap(8), s.Padding(12))
		ui.Text(tr("Navigation configuration")).Style(s.FontWeight(s.Bold))
		ui.Text(tr("Click to toggle; drag to reorder")).Style(s.TextColor(s.Palette.TextMuted), smallText(1))
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(176), s.MinHeight(0), s.Shrink(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(6)).Children(func() {
				ui.For(live(a.professionalNavigationItems), func(item professionalNavigationItem) string {
					return item.ID
				}, a.professionalNavigationChoice)
			})
		})
		ui.Divider()
		navButton(tr("Workspace settings")).OnClick(handler(func() {
			open.Set(false)
			a.openSettingsSection(settingsPageWorkspace)
		}))
	}, ui.Placement{Side: ui.SideRight, Offset: 6})
}

func (a *app) professionalNavigationChoice(item professionalNavigationItem) {
	tool := professionalNavigationTools[item.ID]
	name := tr(tool.label)
	available := func() bool { return tool.section < 0 || a.sectionVisible(tool.section) }
	shown := func() bool { return !item.Hidden && available() }
	over := ui.NewSignal(false)
	ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
		chip := settingsChoiceChip(trf("Show %s", name), tr("Click to toggle; drag to reorder"), shown)
		chip.Disabled(liveBool(func() bool { return !available() }))
		chip.Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.When(over.Get, s.BorderColor(s.Palette.Accent), s.BorderWidth(2)))
		chip.Tooltip(live(func() string {
			if !available() {
				return tr("Enable this page in Workspace settings first")
			}
			return tr("Click to toggle; drag to reorder")
		}))
		chip.Drag(professionalNavigationDrag{item.ID})
		chip.OnDragOver(safeEvent2(func(dragged professionalNavigationDrag, on bool) {
			over.Set(on && dragged.id != item.ID)
		}))
		chip.OnDrop(safeEvent2(func(dragged professionalNavigationDrag, _ ui.Point) {
			over.Set(false)
			a.moveProfessionalNavigation(dragged.id, item.ID)
		}))
		chip.OnClick(handler(func() {
			if available() {
				a.toggleProfessionalNavigation(item.ID)
			}
		}))
		chip.Children(func() {
			ui.Icon(tool.icon).Style(s.FontSize(14))
			ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Show(liveBool(shown), func() { ui.Icon(menuCheckIcon).Style(s.FontSize(14)) })
		})
		step := func(delta int, icon *ui.SVG, label string) {
			target := func() string {
				items := a.professionalNavigationItems()
				for i, row := range items {
					if row.ID == item.ID && i+delta >= 0 && i+delta < len(items) {
						return items[i+delta].ID
					}
				}
				return ""
			}
			arrow := navButtonBase().Label(label).Tooltip(label).Disabled(liveBool(func() bool { return target() == "" }))
			arrow.Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
			arrow.OnClick(handler(func() { a.moveProfessionalNavigation(item.ID, target()) }))
			arrow.Children(func() { ui.Icon(icon).Style(s.FontSize(14)) })
		}
		step(-1, chevronUpIcon, trf("Move %s up", name))
		step(1, chevronDownIcon, trf("Move %s down", name))
	})
}
