package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func parityOpenSettings(t *testing.T, s *shell, tt *ui.Tester, source *app) *tab {
	t.Helper()
	source.openSettings()
	s.applyPending()
	redraw()
	tt.Frame()
	finishFrames(tt)
	page := s.settingsTab()
	if page == nil {
		t.Fatal("professional Settings did not open a shell tab")
	}
	return page
}

func TestParitySettingsSingleTabContextAndMemory(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(s.shutdown)
	home := s.tabs[0]
	repoA := readyShellTab(s, "/work/one")
	repoB := readyShellTab(s, "/work/two")
	repoA.app.session = fakeSession{snapshot: repoA.app.snapshot}
	repoB.app.session = fakeSession{snapshot: repoB.app.snapshot}

	s.activate(s.indexOf(repoA))
	page := parityOpenSettings(t, s, tt, repoA.app)
	if page.isHome() || page.repository() || s.isPicker(page.app) || page.app.state != stateEmpty {
		t.Fatalf("Settings tab is treated as a repository or picker: %+v", page)
	}
	if page.app.session == nil || page.app.path != "/work/one" ||
		page.app.settingsTab.returnTab != repoA || page.app.settingsTab.contextOrigin != repoA {
		t.Fatalf("Settings lost the first repository context: path=%q origin=%+v", page.app.path, page.app.settingsTab.contextOrigin)
	}
	tabsBefore := len(s.tabs)

	s.activate(s.indexOf(repoB))
	again := parityOpenSettings(t, s, tt, repoB.app)
	if again != page || len(s.tabs) != tabsBefore {
		t.Fatalf("Settings was duplicated instead of reused: tabs=%d before=%d", len(s.tabs), tabsBefore)
	}
	if again.app.path != "/work/two" || again.app.settingsTab.contextOrigin != repoB ||
		again.app.settingsTab.returnTab != repoB {
		t.Fatalf("Settings kept the wrong repository context: path=%q", again.app.path)
	}

	s.activate(s.indexOf(home))
	fromHome := parityOpenSettings(t, s, tt, home.app)
	if fromHome != page || fromHome.app.session != nil || fromHome.app.path != "" ||
		fromHome.app.settingsTab.contextOrigin != nil || fromHome.app.settingsTab.returnTab != home {
		t.Fatalf("Settings opened from Home kept a repository context: path=%q session=%v", fromHome.app.path, fromHome.app.session != nil)
	}

	fromHome.app.selectSettingsTabCategory(settingsTabCategoryAppearance)
	fromHome.app.selectSettingsTabPage(settingsPageTypography)
	fromHome.app.settingsUI.searchQuery = "font"
	fromHome.app.keybindingFilter = "font"
	s.activate(s.indexOf(repoA))
	if repoA.app.state != stateReady || repoA.app.snapshot.Root != "/work/one" {
		t.Fatal("switching to the repository tab changed its repository state")
	}
	s.activate(s.indexOf(page))
	redraw()
	tt.Frame()
	finishFrames(tt)
	tt.Key(0, ui.KeyEscape)
	s.applyPending()
	redraw()
	tt.Frame()
	finishFrames(tt)
	if s.settingsTab() != nil || s.activeTab() != repoA {
		t.Fatalf("Escape did not close Settings and return to its caller: %v", s.tabTitles())
	}
	if repoA.app.session == nil {
		t.Fatal("closing Settings shut down the repository session it borrowed")
	}

	reopened := parityOpenSettings(t, s, tt, repoA.app)
	state := reopened.app.settingsTab
	if state.category != settingsTabCategoryAppearance || state.pages[settingsTabCategoryAppearance] != settingsPageTypography ||
		reopened.app.settingsUI.searchQuery != "font" || reopened.app.keybindingFilter != "font" {
		t.Fatalf("Settings lost its page state across close: category=%d page=%d query=%q filter=%q",
			state.category, state.pages[state.category], reopened.app.settingsUI.searchQuery, reopened.app.keybindingFilter)
	}
	if saved := s.currentSavedTabs(); len(saved) != 2 {
		t.Fatalf("restoring tabs wrote the Settings page as a repository: %+v", saved)
	}
}

func TestParitySettingsClassicLayoutKeepsOverlay(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(s.shutdown)
	home := s.tabs[0]
	home.app.settings.ClassicLayout = true
	s.settings.ClassicLayout = true
	before := len(s.tabs)

	home.app.openSettings()
	redraw()
	tt.Frame()
	finishFrames(tt)
	if s.settingsTab() != nil || len(s.tabs) != before {
		t.Fatalf("Classic layout opened a Settings tab: tabs=%d before=%d", len(s.tabs), before)
	}
	if !home.app.settingsUI.open {
		t.Fatal("Classic layout did not keep the original Settings overlay")
	}
	home.app.closeSettings()
}

func TestParitySettingsLayoutAndAdvancedReachability(t *testing.T) {
	beforeLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	s, tt, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(s.shutdown)
	home := s.tabs[0]
	page := parityOpenSettings(t, s, tt, home.app)

	// Account has two aligned rails. Verify the regular single-rail geometry
	// on a page that uses it, after actually leaving the account layout.
	clickProfessionalButton(t, tt, tr("Advanced"))
	finishFrames(tt)
	if page.app.settingsTab.category != settingsTabCategoryAdvanced {
		t.Fatal("Advanced did not open from Account")
	}
	if _, found := professionalControlInfo(tt, "github.com"); found {
		t.Fatal("the account rail is still present in Advanced")
	}
	account := professionalButtonBounds(t, tt, tr("Account"))
	git := professionalButtonBounds(t, tt, tr("Git"))
	if absF(account.X-20) > 1.5 || absF(account.Y-65) > 1.5 ||
		absF(account.W-settingsTabOptionWidth) > 1.5 || absF(account.H-settingsTabOptionHeight) > 1.5 {
		t.Fatalf("Settings category geometry = %+v, want x=20 y=65 150x37", account)
	}
	if absF(git.Y-account.Y-settingsTabOptionStep) > 1.5 {
		t.Fatalf("Settings category vertical step = %v, want %v", git.Y-account.Y, settingsTabOptionStep)
	}
	search, ok := tt.AccessByRole(ui.RoleTextField, "Search settings")
	if !ok {
		t.Fatal("Settings content is missing the search field")
	}
	if absF(search.Bounds.X-settingsTabRailWidth-settingsTabContentGap) > 1.5 || absF(search.Bounds.Y-65) > 1.5 {
		t.Fatalf("Settings content starts at %+v, want x=%v y=65", search.Bounds, settingsTabRailWidth+settingsTabContentGap)
	}
	closeButton := professionalButtonBounds(t, tt, tr("Close settings"))
	contentRight := settingsTabRailWidth + settingsTabContentGap + settingsTabContentMaxWidth
	if closeButton.X+closeButton.W > contentRight+1.5 || closeButton.X+closeButton.W < contentRight-80 {
		t.Fatalf("Settings content width is not capped at %v: close button right=%v", settingsTabContentMaxWidth, closeButton.X+closeButton.W)
	}
	for _, label := range settingsTabCategoryLabels {
		if _, found := professionalControlInfo(tt, tr(label)); !found {
			t.Errorf("Settings category missing %q", tr(label))
		}
	}

	page.app.selectSettingsTabCategory(settingsTabCategoryAdvanced)
	redraw()
	tt.Frame()
	finishFrames(tt)
	reached := make(map[int]bool, len(settingsTabAdvancedPages))
	for _, item := range settingsTabAdvancedPages {
		reached[item.page] = true
	}
	for _, required := range []int{
		settingsPageAppearance, settingsPageLayout, settingsPageTypography, settingsPageWorkspace,
		settingsPageBehavior, settingsPageEditor, settingsPageLSP, settingsPageHooks,
		settingsPageIdentities, settingsPageSSHProfiles, settingsPageCommands,
		settingsPageCache, settingsPageUpdates,
	} {
		if !reached[required] {
			t.Errorf("Advanced settings cannot reach page %d", required)
		}
	}
}

func TestParitySettingsUtilityTabs(t *testing.T) {
	s, tt, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(s.shutdown)
	home := s.tabs[0]
	before := len(s.tabs)

	home.app.openUtilityTab("table-compare", "Table compare", func(page *app) {
		ui.Text("Table compare body")
	})
	s.applyPending()
	redraw()
	tt.Frame()
	finishFrames(tt)
	first := s.activeTab()
	if first == nil || !first.isUtility() || first.isHome() || first.repository() || s.isPicker(first.app) {
		t.Fatalf("utility tab is mistaken for another page: %+v", first)
	}
	if first.title() != "Table compare" || first.app.state != stateEmpty || len(s.tabs) != before+1 {
		t.Fatalf("table compare tab = title %q state %v tabs %d", first.title(), first.app.state, len(s.tabs))
	}
	if len(s.currentSavedTabs()) != 0 {
		t.Fatal("utility tabs were written as repository restore targets")
	}

	home.app.openUtilityTab("table-compare", "Table compare", func(page *app) {
		ui.Text("Table compare reopened")
	})
	s.applyPending()
	redraw()
	tt.Frame()
	finishFrames(tt)
	if s.activeTab() != first || len(s.tabs) != before+1 {
		t.Fatalf("reopening the same utility duplicated its tab: %d tabs", len(s.tabs))
	}

	home.app.openUtilityTab("scheduled-tasks", "Scheduled tasks", func(page *app) {
		ui.Text("Scheduled tasks body")
	})
	s.applyPending()
	redraw()
	tt.Frame()
	finishFrames(tt)
	second := s.activeTab()
	if second == first || !second.isUtility() || second.title() != "Scheduled tasks" || len(s.tabs) != before+2 {
		t.Fatalf("scheduled tasks tab was not independent: title=%q tabs=%d", second.title(), len(s.tabs))
	}
	if !s.canClose(first) || !s.canClose(second) {
		t.Fatal("utility tabs must close like ordinary tabs")
	}
	s.closeTab(second)
	s.closeTab(first)
	if len(s.tabs) != before || len(s.currentSavedTabs()) != 0 {
		t.Fatalf("closing utility tabs left %d tabs, saved=%+v", len(s.tabs), s.currentSavedTabs())
	}
}

func absF(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
