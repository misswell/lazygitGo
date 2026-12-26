package app

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Keep the standard menu roles and accelerators. The window already dispatches
// page shortcuts with editor, terminal and custom-binding precedence. A native
// accelerator for the same key would consume it before that dispatch.
type nativeMenuCommand struct {
	item *mygo.MenuItem
	spec commandSpec
}

func nativeMenuAvailable(ctx commandContext, spec commandSpec) bool {
	a, s := ctx.App, ctx.Shell
	if a == nil || s == nil || spec.Resolve == nil || spec.Run == nil || s.palette.open || s.activity.open || a.modalOpen() ||
		a.professionalBranchSwitch.open || a.keyEdit.recording != "" || a.state == stateLoading {
		return false
	}
	if a.professionalHomeManagerOpen || spec.ID == commandOpenPull && len(a.snapshot.Remotes) == 0 {
		return false
	}
	state := spec.resolve(ctx)
	return state.Visible && state.Enabled
}

var nativeMenuSymbols = strings.NewReplacer("Cmd+Shift+", "⇧⌘", "Cmd+", "⌘", "Ctrl+", "⌃", "Shift+", "⇧", "Alt+", "⌥")

func nativeMenuHint(a *app, spec commandSpec) string {
	// Only the page aliases have a hint here. Plain Git keys such as p and
	// f depend on the currently focused panel.
	if a == nil || spec.Chord != "" && spec.ID != "changes/apply-patch" {
		return ""
	}
	return nativeMenuSymbols.Replace(spec.navigationChord(a))
}

func (s *shell) nativeMenuItem(spec commandSpec, label string) *mygo.MenuItem {
	return &mygo.MenuItem{
		ID: "ugitgo/" + string(spec.ID), Label: tr(label), Disabled: !nativeMenuAvailable(s.commandContext(), spec),
		Badge: nativeMenuHint(s.activeApp(), spec),
		Click: safeEvent2(func(_ *mygo.MenuItem, win *mygo.Window) {
			if win != nil && win != s.window {
				return
			}
			source := s.activeTab()
			s.request(func() {
				ctx := s.commandContext()
				if s.activeTab() == source && nativeMenuAvailable(ctx, spec) {
					spec.Run(ctx)
				}
			})
		}),
	}
}

func (s *shell) nativeCommandMenu(base *mygo.Menu) (*mygo.Menu, []nativeMenuCommand) {
	byID := make(map[commandID]commandSpec)
	for _, spec := range staticCommandSpecs() {
		byID[spec.ID] = spec
	}
	byID["commands/palette-search"] = commandSpec{
		ID: "commands/palette-search",
		Resolve: func(ctx commandContext) commandState {
			if ctx.Shell.activeTab().isHome() {
				return commandState{Visible: true, Enabled: !ctx.App.settings.ClassicLayout && ctx.App.keyWindow != nil}
			}
			return readyAppState(ctx)
		},
		Run: func(ctx commandContext) {
			if ctx.Shell.activeTab().isHome() {
				// The mounted Home owns its search field. Find its action by
				// identity so a custom Cmd+K never runs from a menu click.
				for _, table := range windowKeyTables {
					if table.window != ctx.App.keyWindow {
						continue
					}
					var focus func()
					table.read(func(_ ui.Modifiers, _ ui.Key, def shortcutDefinition, run func()) {
						if def.id == "home/search" {
							focus = run
						}
					})
					if focus != nil {
						focus()
						break
					}
				}
				return
			}
			ctx.Shell.openCommandPalette()
		},
	}
	byID["repository/show-folder"] = commandSpec{
		ID: "repository/show-folder",
		Resolve: func(ctx commandContext) commandState {
			state := repositoryStateAllowBusy(ctx)
			state.Enabled = state.Enabled && ctx.App.snapshot.Root != "" && !ctx.App.location.IsRemote()
			return state
		},
		Run: func(ctx commandContext) { revealCodeItemInFolder(ctx.App.snapshot.Root) },
	}
	byID["repository/open-browser"] = commandSpec{
		ID: "repository/open-browser",
		Resolve: func(ctx commandContext) commandState {
			state := remoteWebAddressCommandState(ctx)
			if state.Enabled {
				remote, _ := ctx.App.webRemote()
				state.Enabled = ctx.App.remoteWebAddress(remote) != ""
			}
			return state
		},
		Run: func(ctx commandContext) {
			if remote, ok := ctx.App.webRemote(); ok {
				ctx.App.openRemoteWebURL(ctx.App.services, remote)
			}
		},
	}
	var commands []nativeMenuCommand
	item := func(id commandID, label string) *mygo.MenuItem {
		spec := byID[id]
		button := s.nativeMenuItem(spec, label)
		commands = append(commands, nativeMenuCommand{button, spec})
		return button
	}
	file := []*mygo.MenuItem{
		item("tabs/new-home", "Open a new Home tab"),
		item("repository/open-folder", "Open folder"),
		item("repository/clone", "Clone repository"),
		item("repository/recent", "Recent repositories"),
		mygo.Separator(),
		item("global/scheduled-tasks", "Scheduled tasks"),
		item("global/table-compare", "Table compare"),
	}
	repo := &mygo.MenuItem{ID: "ugitgo/repository", Label: tr("Repository"), Submenu: []*mygo.MenuItem{
		item(commandOpenPull, "Update"),
		item(commandOpenFetch, "Fetch"),
		item("changes/apply-patch", "Apply patch"),
		mygo.Separator(),
		item("repository/open-browser", "Open in browser"),
		item("repository/show-folder", "Show in file manager"),
		item(commandOpenTerminal, "Toggle Terminal"),
		item(commandOpenSettings, "Settings"),
		item("workspace/tags", "Tags"),
	}}
	view := []*mygo.MenuItem{
		item(commandOpenChanges, "Changes"),
		item("workspace/history", "History"),
		item("commands/palette-search", "Search commands"),
		item("branches/open-list", "Switch branch"),
		item("workspace/compare", "Compare refs"),
		item(commandOpenCockpit, "Overview"),
		item("workspace/stash", "Stash"),
		item(commandOpenRefresh, "Refresh the repository"),
	}
	var items []*mygo.MenuItem
	for _, original := range base.Items() {
		switch original.Role {
		case mygo.RoleFileMenu, mygo.RoleViewMenu:
			extra := file
			if original.Role == mygo.RoleViewMenu {
				items = append(items, repo)
				extra = view
			}
			items = append(items, &mygo.MenuItem{ID: original.ID, Role: original.Role, Label: original.Label,
				Submenu: append(append(extra, mygo.Separator()), original.Submenu...)})
		default:
			items = append(items, original)
		}
	}
	return mygo.NewMenu(items), commands
}

func (s *shell) refreshNativeCommands(commands []nativeMenuCommand) {
	ctx := s.commandContext()
	for _, command := range commands {
		if enabled := nativeMenuAvailable(ctx, command.spec); command.item.IsEnabled() != enabled {
			command.item.SetEnabled(enabled)
		}
		if hint := nativeMenuHint(ctx.App, command.spec); hint != command.item.Badge {
			command.item.SetBadge(hint)
		}
	}
}
