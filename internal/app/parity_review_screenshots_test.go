package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// parityReviewFixture uses the real shell and the existing screenshot session;
// all files and app data belong to the test's temporary directories.
func parityReviewFixture(t *testing.T, conflict bool, width, height int) (*shell, *ui.Tester, *updates, *tab, *tab) {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"main.go":                        "package main\n\nfunc main() {}\n",
		"README.md":                      "# Review project\n",
		"internal/repository/session.go": "package repository\n",
		"ui/appevents.go":                "package ui\n",
		"docs/notes.md":                  "# Notes\n",
		"old.go":                         "package main\n",
	}
	if conflict {
		files["README.md"] = "# Project\n<<<<<<< HEAD\nLocal change\n=======\nIncoming change\n>>>>>>> feature\n"
	}
	for name, content := range files {
		filename := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := screenshotSnapshot()
	snapshot.Root = root
	if conflict {
		snapshot.Files = []repository.File{
			{Path: "README.md", Status: "UU", Tracked: true, Unstaged: true, HasMergeConflicts: true},
			{Path: "main.go", Status: "M ", Tracked: true, Staged: true},
		}
		snapshot.Operation = "merge"
		snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge,
			Actions: []repository.OperationAction{repository.OperationActionContinue, repository.OperationActionAbort}}
	}
	s, tt, updates, home, project := newParityShellFixture(t, screenshotOpener{snapshot: snapshot}, root, width, height)
	t.Cleanup(s.shutdown)
	return s, tt, updates, home, project
}

func TestParityReviewScreenshots(t *testing.T) {
	dir := os.Getenv("MYGO_SHOTS")
	if dir == "" {
		t.Skip("set MYGO_SHOTS to a directory to write parity review screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	beforeLanguage := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	shot := func(t *testing.T, tt *ui.Tester, name string) {
		t.Helper()
		redraw()
		tt.Frame()
		finishFrames(tt)
		saveScreenshot(t, dir, name, tt)
	}
	click := func(t *testing.T, tt *ui.Tester, label string) {
		t.Helper()
		if err := tt.Click(tr(label)); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		redraw()
		tt.Frame()
		finishFrames(tt)
	}

	t.Run("compact home", func(t *testing.T) {
		s, tt, updates, home, _ := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "Home")
		updates.pump(t, tt, "compact home", func() bool {
			return s.activeTab() == home && tt.HasText(tr("Clone repository")) && tt.HasText(tr("Open repository"))
		})
		shot(t, tt, "review-compact-home")
	})

	t.Run("compact clone Git URL", func(t *testing.T) {
		s, tt, updates, home, _ := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "Home")
		updates.pump(t, tt, "compact home", func() bool { return s.activeTab() == home })
		click(t, tt, "Clone repository")
		updates.pump(t, tt, "clone manager", func() bool { return home.app.professionalHomeManagerOpen })
		// Always select the Git URL tab: a hosted-services default must not
		// accidentally produce a screenshot of the wrong clone page.
		click(t, tt, "URL (Git)")
		updates.pump(t, tt, "Git URL form", func() bool {
			_, ok := tt.AccessByRole(ui.RoleTextField, tr("Remote repository URL"))
			return home.app.cloneOpen && ok
		})
		shot(t, tt, "review-compact-clone")
	})

	t.Run("compact open", func(t *testing.T) {
		s, tt, updates, home, _ := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "Home")
		updates.pump(t, tt, "compact home", func() bool { return s.activeTab() == home })
		click(t, tt, "Open repository")
		updates.pump(t, tt, "open manager", func() bool { return home.app.professionalHomeManagerOpen })
		click(t, tt, "Open…")
		updates.pump(t, tt, "folder path form", func() bool {
			_, ok := tt.AccessByRole(ui.RoleTextField, tr("Folder path"))
			return ok
		})
		shot(t, tt, "review-compact-open")
	})

	t.Run("compact changes", func(t *testing.T) {
		_, tt, updates, _, project := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "History")
		updates.pump(t, tt, "history navigation", func() bool { return project.app.workspaceTab == sectionHistory })
		click(t, tt, "Changes navigation")
		updates.pump(t, tt, "compact changes diff", func() bool {
			a := project.app
			return a.workspaceTab == sectionChanges && !a.diffLoading && a.diffState != nil
		})
		shot(t, tt, "review-compact-changes")
	})

	t.Run("compact history", func(t *testing.T) {
		_, tt, updates, _, project := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "History")
		updates.pump(t, tt, "compact history files", func() bool {
			a := project.app
			selected := commitHashAt(a.visibleCommits(), a.selectedCommit)
			return a.workspaceTab == sectionHistory && selected != "" && a.commitFilesHash == selected && !a.commitFilesLoading && len(a.commitFiles) > 0
		})
		shot(t, tt, "review-compact-history")
	})

	t.Run("conflict", func(t *testing.T) {
		_, tt, updates, _, project := parityReviewFixture(t, true, 1864, 1050)
		click(t, tt, "Changes navigation")
		click(t, tt, "View conflicts")
		updates.pump(t, tt, "conflict content", func() bool {
			a := project.app
			return a.workspaceTab == sectionChanges && !a.diffLoading && (a.conflictState != nil || a.conflictSides != nil)
		})
		shot(t, tt, "review-conflict")
	})

	t.Run("narrow workspace", func(t *testing.T) {
		_, tt, updates, _, project := parityReviewFixture(t, false, 1024, 660)
		click(t, tt, "Workspace")
		updates.pump(t, tt, "workspace grid", func() bool {
			w := &project.app.professionalWorkspace
			return project.app.workspaceTab == sectionCode && w.active && w.loaded && !w.loading && w.treeOpen && w.viewMode == professionalWorkspaceGridView
		})
		shot(t, tt, "review-workspace-grid-1024")
	})

	t.Run("branch switch and history preview", func(t *testing.T) {
		_, tt, updates, _, project := parityReviewFixture(t, false, 1864, 1050)
		click(t, tt, "History")
		updates.pump(t, tt, "history files", func() bool {
			a := project.app
			selected := commitHashAt(a.visibleCommits(), a.selectedCommit)
			return a.workspaceTab == sectionHistory && selected != "" && a.commitFilesHash == selected && !a.commitFilesLoading && len(a.commitFiles) > 0
		})
		click(t, tt, "Switch branch")
		updates.pump(t, tt, "branch switch dialog", func() bool { return project.app.professionalBranchSwitch.open })
		shot(t, tt, "review-branch-switch")
		tt.Key(0, ui.KeyEscape)
		redraw()
		tt.Frame()
		finishFrames(tt)
		if project.app.professionalBranchSwitch.open {
			t.Fatal("Escape did not close branch switch")
		}
		if err := tt.Click("main.go"); err != nil {
			t.Fatalf("open history file: %v", err)
		}
		updates.pump(t, tt, "history file preview", func() bool {
			a := project.app
			return a.historyFilter.filePreview.open && a.commitDiffPath == "main.go" && a.commitDiffState != nil && !a.commitDiffLoading
		})
		shot(t, tt, "review-history-file-preview")
	})

	t.Run("settings", func(t *testing.T) {
		s, tt, updates, _, _ := parityReviewFixture(t, false, 1864, 1050)
		click(t, tt, "Settings")
		s.applyPending()
		updates.pump(t, tt, "settings tab", func() bool { return s.settingsTab() != nil && s.activeTab() == s.settingsTab() })
		page := s.settingsTab()
		if page.app.settingsTab.category != settingsTabCategoryAccount {
			t.Fatal("settings did not open Account")
		}
		shot(t, tt, "review-settings-account")
		click(t, tt, "Commit templates")
		updates.pump(t, tt, "commit templates", func() bool { return page.app.settingsTab.category == settingsTabCategoryCommitTemplates })
		shot(t, tt, "review-settings-templates")
		click(t, tt, "Advanced")
		updates.pump(t, tt, "advanced settings", func() bool { return page.app.settingsTab.category == settingsTabCategoryAdvanced })
		shot(t, tt, "review-settings-advanced")
	})

	t.Run("repository path", func(t *testing.T) {
		s, tt, updates, home, _ := parityReviewFixture(t, false, 1864, 1050)
		click(t, tt, "Home")
		updates.pump(t, tt, "home", func() bool { return s.activeTab() == home })
		click(t, tt, "Open repository")
		updates.pump(t, tt, "repository manager", func() bool { return home.app.professionalHomeManagerOpen })
		click(t, tt, "Open…")
		if _, ok := tt.Find(tr("Folder path")); !ok {
			t.Fatal("repository path field is missing")
		}
		shot(t, tt, "review-repository-open-path")
	})

	for _, tool := range []struct{ label, id, name, content string }{
		{"Scheduled tasks", "scheduled-tasks", "review-scheduled-tasks", "Task list"},
		{"Table compare", "table-compare", "review-table-compare", "Source and target files"},
	} {
		t.Run(tool.id, func(t *testing.T) {
			s, tt, updates, home, _ := parityReviewFixture(t, false, 1864, 1050)
			click(t, tt, "Home")
			updates.pump(t, tt, "home", func() bool { return s.activeTab() == home })
			click(t, tt, tool.label)
			s.applyPending()
			updates.pump(t, tt, tool.label, func() bool {
				active := s.activeTab()
				return active != nil && active.isUtility() && active.app.utilityTab.id == tool.id && tt.HasText(tr(tool.content))
			})
			shot(t, tt, tool.name)
			if tool.id == "scheduled-tasks" {
				click(t, tt, "New scheduled task")
				if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Task name")); !ok {
					t.Fatal("new task form did not open")
				}
				shot(t, tt, "review-scheduled-task-new")
			}
		})
	}
}
