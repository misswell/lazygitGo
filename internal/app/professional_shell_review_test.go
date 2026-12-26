package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParityShellRepositoryPickerSearchFoldAndReuseTab(t *testing.T) {
	s, tt, _, _ := newShellShot(t, true, defaultTheme)
	project := s.activeTab()
	api := s.tabForPath("/work/api-server", nil)
	if api == nil || api == project {
		t.Fatal("fixture needs a second open repository")
	}
	a := project.app
	a.recentFilter = "home draft"
	a.recentRepositories = nil
	for i := range 10 {
		a.recentRepositories = append(a.recentRepositories, recentRepository{Path: fmt.Sprintf("/work/history-%02d", i)})
	}
	a.recentRepositories = append(a.recentRepositories,
		recentRepository{Path: "/work/api-server", Name: "Backend", Group: "Team"},
		recentRepository{Path: "/work/other", Name: "Backend", Group: "Team"})
	refresh := func() { redraw(); tt.Frame(); finishFrames(tt) }
	refresh()
	picker := func() {
		clickProfessionalButton(t, tt, tr("Repository actions"))
		refresh()
		if !tt.Focused(tr("Search repositories")) {
			t.Fatal("repository search did not get focus")
		}
	}
	picker()
	tt.Type("backend")
	refresh()
	professionalButtonBounds(t, tt, "Backend")
	tt.Key(0, ui.KeyEnter)
	refresh()
	if s.activeTab() != project || !tt.Focused(tr("Search repositories")) {
		t.Fatal("Enter opened an ambiguous name without a selection")
	}
	clickProfessionalButton(t, tt, "Team")
	refresh()
	if _, ok := professionalControlInfo(tt, "Backend"); ok {
		t.Fatal("collapsing the group left a matching repository visible")
	}
	clickProfessionalButton(t, tt, "Team")
	refresh()
	professionalButtonBounds(t, tt, "Backend")
	tt.Key(0, ui.KeyEscape)
	refresh()
	if s.activeTab() != project || a.recentFilter != "home draft" {
		t.Fatal("cancelling the picker changed the tab or Home filter")
	}
	count := len(s.tabs)
	picker()
	tt.Type("api-server")
	refresh()
	tt.Key(0, ui.KeyDown)
	refresh()
	tt.Key(0, ui.KeyEnter)
	refresh()
	if s.activeTab() != api || len(s.tabs) != count || project.app != a || a.recentFilter != "home draft" {
		t.Fatal("path search did not activate the existing tab in isolation")
	}
}

func TestParityShellRailSearchOpensGlobalPalette(t *testing.T) {
	s, tt, _, _ := newShellShot(t, true, defaultTheme)
	page := s.activeApp().workspaceTab
	clickProfessionalButton(t, tt, tr("Search files"))
	finishFrames(tt)
	if !s.palette.open || s.palette.query != "" {
		t.Fatalf("rail search did not open global search: open=%v query=%q", s.palette.open, s.palette.query)
	}
	tt.Type("abc")
	tt.Frame()
	if s.palette.query != "abc" {
		t.Fatal("the palette did not take text focus")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if s.palette.open || s.activeApp().workspaceTab != page {
		t.Fatal("Escape did not return to the original page")
	}
	tt.Key(ui.Cmd, ui.KeyP)
	tt.Frame()
	if !s.palette.open || s.palette.query != "/" {
		t.Fatal("dedicated file search is no longer reachable")
	}
}
