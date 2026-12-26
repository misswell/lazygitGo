package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func requireProfessionalCloneURLShortcut(t *testing.T, s *shell, tt *ui.Tester) {
	t.Helper()
	for range 6 {
		redraw()
		tt.Frame()
	}
	if tab := s.activeTab(); tab == nil || !tab.isHome() {
		t.Fatal("clone shortcut did not open the repository manager on Home")
	}
	if _, ok := tt.Find("URL (Git)"); !ok {
		t.Fatalf("clone manager has no Git URL tab: %q", tt.Texts())
	}
	if !tt.Focused("Remote repository URL") {
		t.Fatalf("clone shortcut did not focus the Git URL field: %q", tt.Texts())
	}
	tt.Type("https://example.com/team/project.git")
	redraw()
	tt.Frame()
	if got := s.activeApp().cloneURL; got != "https://example.com/team/project.git" {
		t.Fatalf("URL field did not edit the clone request: %q", got)
	}
}

func TestProfessionalCloneShortcutFromRepository(t *testing.T) {
	s, tt, updated := newShellTester(t, repository.Snapshot{
		Root: nativePath("/work/project"), Branch: "main", HeadHash: "abc123",
	})
	openShellRepo(t, s, tt, updated, nativePath("/work/project"))
	clickProfessionalButton(t, tt, "History")
	redraw()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyO)
	requireProfessionalCloneURLShortcut(t, s, tt)
}

func TestProfessionalCloneShortcutFromNewTab(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	if !s.activeTab().isHome() {
		t.Fatal("fixture did not start on the new tab")
	}
	if !tt.Focused("Search recent folders") {
		t.Fatal("new tab search did not receive its initial focus")
	}
	// The new tab's search field receives autofocus; the global command must
	// still reach the clone manager from that normal initial state.
	tt.Key(ui.Cmd|ui.Shift, ui.KeyO)
	requireProfessionalCloneURLShortcut(t, s, tt)
}

func TestProfessionalCloneShortcutHomeRespectsDisabledAndCustomKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		configure func(*app)
	}{
		{"disabled", func(a *app) { a.settings.DisableShortcuts = true }},
		{"custom binding", func(a *app) {
			a.settings.KeyBindings = map[string][]string{
				"global/whitespace": {keyChordText(boundKey{ui.Cmd | ui.Shift, ui.KeyO})},
			}
		}},
		{"custom command", func(a *app) {
			a.settings.CustomCommands = []customCommandSetting{{Name: "custom", Key: keyChordText(boundKey{ui.Cmd | ui.Shift, ui.KeyO})}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, tt, _ := newShellTester(t, repository.Snapshot{})
			a := s.activeApp()
			tc.configure(a)
			redraw()
			tt.Frame()
			tt.Key(ui.Cmd|ui.Shift, ui.KeyO)
			redraw()
			tt.Frame()
			if a.cloneOpen || a.professionalHomeManagerOpen || !tt.Focused("Search recent folders") {
				t.Fatal("clone shortcut intercepted a disabled or customized key")
			}
		})
	}
}

func TestProfessionalCloneShortcutRespectsCustomBinding(t *testing.T) {
	s, tt, updated := newShellTester(t, repository.Snapshot{
		Root: nativePath("/work/project"), Branch: "main", HeadHash: "abc123",
	})
	openShellRepo(t, s, tt, updated, nativePath("/work/project"))
	a := s.activeApp()
	clickProfessionalButton(t, tt, "History")
	a.settings.KeyBindings = map[string][]string{
		"global/whitespace": {keyChordText(boundKey{ui.Cmd | ui.Shift, ui.KeyO})},
	}
	before := a.diffOptions.IgnoreWhitespace
	redraw()
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyO)
	redraw()
	tt.Frame()
	if s.activeApp() != a || a.cloneOpen {
		t.Fatal("clone shortcut took a user-customized binding")
	}
	if a.diffOptions.IgnoreWhitespace == before {
		t.Fatal("the user-customized shortcut did not run")
	}
}

func TestProfessionalCloneShortcutDoesNotLeaveDiffEditor(t *testing.T) {
	f := newDiffEditFixture(t)
	f.clickNewText(t)
	opened := false
	f.app.openHomeTab = func() { opened = true }
	f.app.openProfessionalCloneURLTab = func() { opened = true }
	f.tester.Key(ui.Cmd|ui.Shift, ui.KeyO)
	f.refresh()
	_, editing := f.app.diffEditing()
	if opened || !editing || !f.app.diffEditorFocused() {
		t.Fatal("clone shortcut interrupted the focused diff editor")
	}
}

func TestProfessionalCloneShortcutDoesNotLeaveTerminal(t *testing.T) {
	h, _, _ := monitoredTerminalTestApp(t)
	pane, ok := h.tester.Find("Terminal pane")
	if !ok {
		t.Fatal("terminal pane is missing")
	}
	h.tester.ClickAt(ui.Point{X: pane.X + pane.W/2, Y: pane.Y + pane.H/2})
	h.refresh()
	if !h.app.terminalFocused() {
		t.Fatal("terminal did not receive focus")
	}
	opened := false
	h.app.openHomeTab = func() { opened = true }
	h.app.openProfessionalCloneURLTab = func() { opened = true }
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyO)
	h.refresh()
	if opened || !h.app.terminalFocused() {
		t.Fatal("clone shortcut interrupted the focused terminal")
	}
}
