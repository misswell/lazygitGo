package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestCommitTypeSettingUpdatesSelectedHistoryAndGraphViews(t *testing.T) {
	h, _ := historyHarness(t)
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	commits := append([]repository.Commit(nil), h.app.snapshot.Commits...)
	commits[0].Subject = "feat: show selected detail"
	commits[1].Subject = "fix: show listed commit"
	h.app.snapshot.Commits = commits
	h.app.historyFilter.matches, h.app.graphFilter.matches = commits, commits
	h.app.changed()
	h.refresh()

	toggle := func() {
		t.Helper()
		h.app.openSettings()
		h.refresh()
		if err := h.tester.Click("Behavior settings"); err != nil {
			t.Fatalf("open behavior settings: %v", err)
		}
		h.refresh()
		scrollSettingIntoView(t, h.tester, h.refresh, "Show commit types as tags")
		if err := h.tester.Click("Show commit types as tags"); err != nil {
			t.Fatalf("toggle commit types: %v", err)
		}
		h.refresh()
		if err := h.tester.Click("Done"); err != nil {
			t.Fatalf("close settings: %v", err)
		}
		h.refresh()
	}
	for _, section := range []int{sectionHistory, sectionGraph} {
		h.app.setWorkspaceTab(section)
		h.refresh()
		h.settle(t)
		if !h.hasExact("feat") || !h.hasExact("fix") {
			t.Fatalf("section %d did not show commit tags: %q", section, h.texts())
		}
		toggle()
		if !h.app.settings.HideCommitTypeTags || h.hasExact("feat") || h.hasExact("fix") || !h.tester.HasText("feat: show selected detail") || !h.tester.HasText("fix: show listed commit") {
			t.Fatalf("section %d did not show plain titles: %q", section, h.texts())
		}
		toggle()
		if h.app.settings.HideCommitTypeTags || !h.hasExact("feat") || !h.hasExact("fix") {
			t.Fatalf("section %d did not restore commit tags: %q", section, h.texts())
		}
		if section == sectionHistory {
			h.waitFor(t, "commit files", func() bool { return len(h.app.commitFiles) > 0 && !h.app.commitFilesLoading })
			if err := h.tester.Click("one.txt"); err != nil {
				t.Fatalf("open History preview: %v", err)
			}
			h.refresh()
			toggle()
			if !h.app.historyFilter.filePreview.open || h.app.historyFilter.filePreview.file.Path != "one.txt" || h.hasExact("feat") || !h.tester.HasText("feat: show selected detail") {
				t.Fatal("changing the setting lost the preview or did not refresh its selected title")
			}
			toggle()
		}
	}
}
