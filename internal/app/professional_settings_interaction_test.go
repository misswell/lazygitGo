package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalSettingsNavigationAndSearchInteraction(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language; seekSetting("") })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tester, shell.tabs[0].app)
	if page.app.settingsTab.category != settingsTabCategoryAccount || !tester.HasText("Git hosting settings") {
		t.Fatal("settings should start with the real hosting configuration")
	}
	if err := tester.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Text & fonts"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settingsUI.page != settingsPageTypography {
		t.Fatal("secondary navigation did not open typography")
	}
	if err := tester.Click("Search settings"); err != nil {
		t.Fatal(err)
	}
	tester.Type("prune")
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Prune stale remote-tracking branches on fetch — Behavior"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settingsUI.page != settingsPageBehavior || page.app.settingsTab.category != settingsTabCategoryGit || page.app.settingsUI.searchQuery != "" {
		t.Fatal("search did not navigate to the matching Git setting")
	}
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !tester.HasText("Personal template") || !tester.HasText("Open a Git repository to edit its template.") || !tester.HasText("Open a Git repository to begin") {
		t.Fatal("template editor or repository scope is missing")
	}
	tester.Key(0, ui.KeyEscape)
	shell.applyPending()
	redraw()
	tester.Frame()
	finishFrames(tester)
	if shell.settingsTab() != nil {
		t.Fatal("Escape did not close settings")
	}
}

func TestProfessionalSettingsPatternCancelKeepsRepositoryScope(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	repo := readyShellTab(shell, "/work/one")
	repo.app.session = fakeSession{snapshot: repo.app.snapshot}
	shell.activate(shell.indexOf(repo))
	page := parityOpenSettings(t, shell, tester, repo.app)
	page.app.settings.CommitPatterns = map[string]string{
		hostingBindingKey("/work/one"): "^one:",
		hostingBindingKey("/work/two"): "^two:",
	}
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Commit format check"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Pattern"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("^changed:")
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.commitPattern() != "^one:" || page.app.settings.CommitPatterns[hostingBindingKey("/work/two")] != "^two:" {
		t.Fatal("cancel changed a repository pattern")
	}
}
