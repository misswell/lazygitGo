package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalNavigationChip(t *testing.T, tt *ui.Tester, name string, checked bool) ui.Point {
	t.Helper()
	chip, ok := tt.AccessByRole(ui.RoleCheckBox, trf("Show %s", tr(name)))
	if !ok || chip.Offscreen || chip.Disabled || chip.Checked != checked || chip.Bounds.W <= 0 || chip.Bounds.H <= 0 {
		t.Fatalf("navigation choice %q: found=%v checked=%v disabled=%v bounds=%+v", name, ok, chip.Checked, chip.Disabled, chip.Bounds)
	}
	return ui.Point{X: chip.Bounds.X + chip.Bounds.W/2, Y: chip.Bounds.Y + chip.Bounds.H/2}
}

func TestProfessionalNavigationDragToggleAndReload(t *testing.T) {
	h := menuTestApp(t)
	a := h.app
	a.pathUserData = t.TempDir()
	a.showCommandPalette = func() {}
	h.refresh()
	beforeOrder := slices.Clone(a.settings.SectionOrder)
	beforePages := slices.Clone(a.settings.VisibleSections)
	clickProfessionalButton(t, h.tester, tr("Branches"))
	h.refresh()
	if a.professional.auxPanel != professionalAuxBranches {
		t.Fatal("branches drawer did not open")
	}
	clickProfessionalButton(t, h.tester, tr("Navigation configuration"))
	h.refresh()
	choice := func(name string, checked bool) ui.Point {
		return professionalNavigationChip(t, h.tester, name, checked)
	}
	from, to := choice("Search", true), choice("Directory tree", true)
	h.tester.Press(from, 0)
	h.tester.MoveTo(ui.Point{X: from.X + 10, Y: from.Y})
	h.tester.MoveTo(to)
	h.tester.Release(to)
	h.refresh()
	if choice("Search", true).Y >= choice("Directory tree", true).Y || a.professional.auxPanel != professionalAuxBranches {
		t.Fatal("drag failed to reorder or closed the drawer")
	}
	h.tester.ClickAt(choice("Branches", true))
	h.refresh()
	choice("Branches", false)
	if a.professional.auxPanel != professionalAuxNone || !a.sectionVisible(sectionBranches) {
		t.Fatal("hiding the rail shortcut must close only the drawer")
	}
	clickProfessionalButton(t, h.tester, trf("Move %s up", tr("Branches")))
	h.refresh()
	if choice("Branches", false).Y >= choice("Directory tree", true).Y {
		t.Fatal("hidden item did not retain its new position")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	clickProfessionalButton(t, h.tester, tr("History"))
	h.refresh()
	if _, ok := professionalControlInfo(h.tester, tr("Branches")); ok {
		t.Fatal("history brought back a hidden rail shortcut")
	}
	if professionalButtonBounds(t, h.tester, tr("Search files")).Y >= professionalButtonBounds(t, h.tester, tr("Directory tree")).Y {
		t.Fatal("visible rail did not follow the chosen order")
	}
	if !slices.Equal(beforeOrder, a.settings.SectionOrder) || !slices.Equal(beforePages, a.settings.VisibleSections) {
		t.Fatal("rail changes rewrote the workspace page preferences")
	}
	reloaded := &app{settings: loadAppSettings(a.pathUserData)}
	want := []string{"search", "directory", "tags", "submodules"}
	if got := reloaded.visibleProfessionalNavigation(); !slices.Equal(got, want) {
		t.Fatalf("after reload: got %v, want %v", got, want)
	}
	clickProfessionalButton(t, h.tester, tr("Navigation configuration"))
	h.refresh()
	h.tester.ClickAt(choice("Branches", false))
	h.refresh()
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if professionalButtonBounds(t, h.tester, tr("Branches")).Y >= professionalButtonBounds(t, h.tester, tr("Directory tree")).Y {
		t.Fatal("re-enabling Branches lost the saved position")
	}
	clickProfessionalButton(t, h.tester, tr("Branches"))
	h.refresh()
	if a.professional.auxPanel != professionalAuxBranches {
		t.Fatal("restored button did not open its drawer")
	}
	clickProfessionalButton(t, h.tester, tr("Branches"))
	h.refresh()
	if a.professional.auxPanel != professionalAuxNone || a.workspaceTab != sectionHistory {
		t.Fatal("restored drawer did not collapse on the same page")
	}
}

func TestProfessionalNavigationAllHiddenAcrossTabs(t *testing.T) {
	s, tt, _, home := newShellShot(t, true, defaultTheme)
	project := s.activeTab()
	refresh := func() { redraw(); tt.Frame(); finishFrames(tt) }
	clickProfessionalButton(t, tt, tr("Navigation configuration"))
	refresh()
	for _, name := range []string{"Directory tree", "Branches", "Tags", "Submodules", "Search"} {
		tt.ClickAt(professionalNavigationChip(t, tt, name, true))
		refresh()
		professionalNavigationChip(t, tt, name, false)
	}
	tt.Key(0, ui.KeyEscape)
	refresh()
	s.activateTab(home)
	refresh()
	s.activateTab(project)
	refresh()
	if len(project.app.visibleProfessionalNavigation()) != 0 {
		t.Fatal("switching tabs restored hidden entries")
	}
	if _, ok := professionalControlInfo(tt, tr("Directory tree")); ok {
		t.Fatal("hidden tree is still in the rail")
	}
	professionalButtonBounds(t, tt, tr("Settings"))
	clickProfessionalButton(t, tt, tr("Navigation configuration"))
	refresh()
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, trf("Show %s", tr("Navigation configuration"))); ok {
		t.Fatal("the configuration entry can hide itself")
	}
	tt.ClickAt(professionalNavigationChip(t, tt, "Directory tree", false))
	refresh()
	tt.Key(0, ui.KeyEscape)
	refresh()
	professionalButtonBounds(t, tt, tr("Directory tree"))
}

func TestProfessionalNavigationLegacyAndUnknownItems(t *testing.T) {
	a := &app{settings: defaultSettings()}
	if got := a.visibleProfessionalNavigation(); !slices.Equal(got, professionalNavigationOrder[:]) {
		t.Fatalf("legacy defaults: %v", got)
	}
	a.settings.ProfessionalNavigation = []professionalNavigationItem{
		{ID: "tags", Hidden: true}, {ID: "tags"}, {ID: "gitflow"}, {ID: "configuration"}, {ID: "search"},
	}
	if got := a.visibleProfessionalNavigation(); !slices.Equal(got, []string{"search", "directory", "branches", "submodules"}) {
		t.Fatalf("unexpected duplicate, unavailable, or missing tools: %v", got)
	}
	a.settings.ProfessionalNavigation = []professionalNavigationItem{{ID: "directory", Hidden: true}}
	a.professionalWorkspace.treeOpen = true
	a.syncProfessionalNavigation()
	if a.professionalWorkspace.treeOpen || !a.professionalWorkspace.treeDefaultApplied || !a.sectionVisible(sectionCode) {
		t.Fatal("hidden tree must stay closed on compact startup without hiding the workspace")
	}
}
