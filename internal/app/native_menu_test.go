package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func reviewNativeMenu(s *shell) (*mygo.Menu, []nativeMenuCommand) {
	base := mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleFileMenu, Submenu: []*mygo.MenuItem{{ID: "close", Role: mygo.RoleClose}}},
		{Role: mygo.RoleEditMenu, Submenu: []*mygo.MenuItem{{ID: "copy", Role: mygo.RoleCopy}}},
		{Role: mygo.RoleViewMenu, Submenu: []*mygo.MenuItem{{ID: "zoom", Role: mygo.RoleZoomIn}}},
	})
	return s.nativeCommandMenu(nativeApplicationHelpMenu(base, s))
}

func reviewMenuAction(t *testing.T, menu *mygo.Menu, id string) *mygo.MenuItem {
	t.Helper()
	item := menu.ItemByID("ugitgo/" + id)
	if item == nil || item.Click == nil {
		t.Fatalf("missing native action %s", id)
	}
	return item
}

func TestNativeMenuRepositoryScope(t *testing.T) {
	s := newShell(nil)
	page := readyShellTab(s, "/work/a")
	a := page.app
	a.session = fakeSession{snapshot: a.snapshot}
	menu, commands := reviewNativeMenu(s)
	if state := paletteSpec(t, commandOpenPull).resolve(s.commandContext()); !state.Visible || state.Enabled || state.DisabledReason == "" {
		t.Fatal("the palette must explain why Update is unavailable without a remote")
	}
	for _, id := range []string{"close", "copy", "zoom", "current-page-shortcuts", "ugitgo/repository"} {
		if menu.ItemByID(id) == nil {
			t.Fatalf("missing menu item %s", id)
		}
	}
	for _, id := range []string{"repository/pull", "repository/fetch", "repository/open-browser"} {
		if reviewMenuAction(t, menu, id).IsEnabled() {
			t.Errorf("%s enabled without a remote", id)
		}
	}
	a.snapshot.Remotes = []repository.Remote{{Name: "origin", URLs: []string{"https://github.com/example/project.git"}}}
	s.refreshNativeCommands(commands)
	for _, id := range []string{"repository/pull", "repository/fetch", "repository/open-browser"} {
		if !reviewMenuAction(t, menu, id).IsEnabled() {
			t.Errorf("%s still disabled with a usable origin", id)
		}
	}
	pull := reviewMenuAction(t, menu, "repository/pull")
	pull.Click(pull, nil)
	a.snapshot.Remotes = nil
	s.applyPending()
	if a.confirm != nil {
		t.Fatal("queued update acted on a remote that had disappeared")
	}
}

func TestNativeMenuRechecksTabAndDialog(t *testing.T) {
	s := newShell(nil)
	s.pathUserData = t.TempDir()
	one := readyShellTab(s, "/work/a")
	two := readyShellTab(s, "/work/b")
	// A ready tab without a session is an editor-only folder. Both targets
	// must actually support History to exercise the delayed menu guards.
	one.app.session = fakeSession{snapshot: one.app.snapshot}
	two.app.session = fakeSession{snapshot: two.app.snapshot}
	one.app.workspaceTab, two.app.workspaceTab = sectionChanges, sectionChanges
	two.app.settings.CommitsAsHistory = false
	menu, _ := reviewNativeMenu(s)
	history := reviewMenuAction(t, menu, "workspace/history")
	if !history.IsEnabled() {
		t.Fatal("History unavailable on the first Git tab")
	}
	history.Click(history, nil)
	if len(s.pending) != 1 || one.app.workspaceTab != sectionChanges {
		t.Fatal("native History must queue its callback before navigating")
	}
	s.active = 1
	s.applyPending()
	if one.app.workspaceTab != sectionChanges || two.app.workspaceTab != sectionChanges {
		t.Fatal("queued menu navigation followed a tab change")
	}
	history.Click(history, nil)
	two.app.confirm = &confirmRequest{}
	s.applyPending()
	if two.app.workspaceTab != sectionChanges || two.app.confirm == nil {
		t.Fatal("queued navigation displaced a confirmation")
	}
	two.app.confirm = nil
	history.Click(history, nil)
	if len(s.pending) != 1 || two.app.workspaceTab != sectionChanges {
		t.Fatal("native History bypassed the shell queue on the second tab")
	}
	s.applyPending()
	if two.app.workspaceTab != sectionHistory || !two.app.settings.CommitsAsHistory ||
		one.app.workspaceTab != sectionChanges || len(s.pending) != 0 {
		t.Fatalf("native History did not switch only the current Git tab: first=%d second=%d history=%v pending=%d",
			one.app.workspaceTab, two.app.workspaceTab, two.app.settings.CommitsAsHistory, len(s.pending))
	}
}

func TestNativeMenuSearchAndClone(t *testing.T) {
	s, tt, a := readyPaletteShell(t)
	menu, _ := reviewNativeMenu(s)
	search := reviewMenuAction(t, menu, "commands/palette-search")
	clone := reviewMenuAction(t, menu, "repository/clone")
	if search.Accelerator != "" || clone.Accelerator != "" || search.Badge == "" || clone.Badge == "" {
		t.Fatal("menu hints must leave shortcut dispatch to the active page")
	}
	search.Click(search, nil)
	redraw()
	tt.Frame()
	if !s.palette.open || !tt.Focused("Search commands") {
		t.Fatal("native search did not focus the command palette")
	}
	tt.Key(0, ui.KeyEscape)
	redraw()
	tt.Frame()
	recent := reviewMenuAction(t, menu, "repository/recent")
	recent.Click(recent, nil)
	redraw()
	tt.Frame()
	if !s.palette.open || s.palette.query != "~" || !tt.Focused("Search commands") {
		t.Fatal("recent repositories menu did not open the focused repository search")
	}
	s.closeCommandPalette(true)
	redraw()
	tt.Frame()
	clone.Click(clone, nil)
	requireProfessionalCloneURLShortcut(t, s, tt)
	if s.activeApp() == a || a.state != stateReady {
		t.Fatal("native clone replaced the open repository")
	}
}
