package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalCommitTemplateResolutionAndPersistence(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	settings.PersonalCommitTemplate = "personal\n\nbody"
	settings.RepositoryCommitTemplates = map[string]string{hostingBindingKey("/work/one"): "repo one"}
	if got := settings.effectiveCommitTemplate("/work/one"); got != "" {
		t.Fatalf("disabled template = %q", got)
	}
	settings.CommitTemplatesEnabled = true
	if err := saveAppSettings(dir, settings); err != nil {
		t.Fatal(err)
	}
	loaded := loadAppSettings(dir)
	if got := loaded.effectiveCommitTemplate("/work/one"); got != "repo one" {
		t.Fatalf("repository template = %q", got)
	}
	if got := loaded.effectiveCommitTemplate("/work/two"); got != "personal\n\nbody" {
		t.Fatalf("fallback = %q", got)
	}
}

func TestProfessionalCommitTemplateEditing(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tester, shell.tabs[0].app)
	page.app.pathUserData = t.TempDir()
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Use commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !page.app.settings.CommitTemplatesEnabled || !loadAppSettings(page.app.pathUserData).CommitTemplatesEnabled {
		t.Fatal("template switch was not saved")
	}
	if err := tester.Click("Personal template"); err != nil {
		t.Fatal(err)
	}
	tester.Type("personal message")
	if err := tester.Click("Cancel · Personal template"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settings.PersonalCommitTemplate != "" {
		t.Fatal("cancel saved the draft")
	}
	if err := tester.Click("Personal template"); err != nil {
		t.Fatal(err)
	}
	tester.Type("saved message")
	if err := tester.Click("Save · Personal template"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if got := loadAppSettings(page.app.pathUserData).PersonalCommitTemplate; got != "saved message" {
		t.Fatalf("saved template = %q", got)
	}
	tester.Key(0, ui.KeyEscape)
}

func TestProfessionalRepositoryTemplateSaveAndCancelStayScoped(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	first := readyShellTab(shell, "/work/one")
	first.app.session = fakeSession{snapshot: first.app.snapshot}
	shell.activate(shell.indexOf(first))
	page := parityOpenSettings(t, shell, tester, first.app)
	page.app.pathUserData = t.TempDir()
	if err := tester.Click("Commit templates"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Repository template"); err != nil {
		t.Fatal(err)
	}
	tester.Type("first repository")
	if err := tester.Click("Save · Repository template"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if got := loadAppSettings(page.app.pathUserData).RepositoryCommitTemplates[hostingBindingKey("/work/one")]; got != "first repository" {
		t.Fatalf("saved first repository template = %q", got)
	}
	if err := tester.Click("Repository template"); err != nil {
		t.Fatal(err)
	}
	tester.Key(ui.Ctrl, ui.KeyA)
	tester.Type("discarded")
	if err := tester.Click("Cancel · Repository template"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.app.settings.RepositoryCommitTemplates[hostingBindingKey("/work/one")] != "first repository" {
		t.Fatal("cancel changed the saved template")
	}
	if page.app.settings.RepositoryCommitTemplates[hostingBindingKey("/work/two")] != "" {
		t.Fatal("template leaked into another repository")
	}
}
