package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalSettingsFileToolsNavigationAndCancel(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous; seekSetting("") })
	shell, tester, _ := newShellTester(t, repository.Snapshot{})
	t.Cleanup(shell.shutdown)
	page := parityOpenSettings(t, shell, tester, shell.tabs[0].app)
	clickProfessionalButton(t, tester, "Tools")
	finishFrames(tester)
	if page.app.settingsUI.page != professionalSettingsPageFileTools {
		t.Fatal("Tools did not open the extension tables")
	}
	for _, label := range []string{"Diff tools", "Merge tools", "File extension", "Tool", "Path", "Arguments", "Workspace", "Editor", "LSP", "Commands", "Storage & cache", "Updates"} {
		if !tester.HasText(label) {
			t.Errorf("missing %q", label)
		}
	}
	for _, label := range []string{"Add diff tool", "Add merge tool"} {
		clickProfessionalButton(t, tester, label)
		finishFrames(tester)
		if !tester.HasText("Choose executable") {
			t.Fatal("missing native program picker")
		}
		clickProfessionalButton(t, tester, "Cancel")
		finishFrames(tester)
		if len(page.app.settings.FileTools) != 0 || tester.HasText("Choose executable") {
			t.Fatal("cancel did not discard the draft")
		}
	}
	if !tester.HasText("Open") {
		t.Fatal("the selected change action should display the short Open label")
	}
	clickProfessionalButton(t, tester, "Open selected change")
	finishFrames(tester)
	if page.app.confirm != nil || !tester.HasText(fileToolUnavailable) {
		t.Fatal("Home must not use an unrelated repository")
	}
	item := &fileToolResult{path: "review.txt", text: "resolved"}
	page.app.settingsTab.fileTools.merged.Set(item)
	clickProfessionalButton(t, tester, "Editor")
	finishFrames(tester)
	if page.app.settingsUI.page != settingsPageEditor || page.app.settingsTab.category != settingsTabCategoryTools {
		t.Fatal("existing editor preferences are unreachable")
	}
	clickProfessionalButton(t, tester, "Diff and merge tools")
	finishFrames(tester)
	if !tester.HasText("Save merged copy") || page.app.settingsTab.fileTools.merged.Peek() != item || page.app.settingsTab.clone().fileTools != nil {
		t.Fatal("the unsaved result must survive navigation but must not enter tab memory")
	}
	matches := page.app.professionalSettingsSearchMatches("external merge")
	for _, match := range matches {
		if match.option.page == professionalSettingsPageFileTools && match.category == settingsTabCategoryTools {
			return
		}
	}
	t.Fatal("file tools are missing from search")
}

func TestProfessionalSettingsFileToolsTranslations(t *testing.T) {
	for _, code := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, key := range []string{"Diff and merge tools", "Diff tools", "Merge tools", "File extension", "e.g. .txt", "Tool", "Arguments", "Add diff tool", "Add merge tool", "Choose executable", "Open selected change", "No tools configured", "Discard unsaved merge result", fileToolInvalid, fileToolBadRule, fileToolUnavailable, fileToolNoMatch, fileToolFailure, fileToolScope, fileToolSaveError} {
			if i18n.Translations[code][key] == "" {
				t.Errorf("%s: missing %q", code, key)
			}
		}
	}
}
