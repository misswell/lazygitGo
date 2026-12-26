package app

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Load saved locations off the UI thread; a closed or replaced picker ignores the result.
func (a *app) openProfessionalRestoreRepositories(home *professionalHomeState) {
	home.restoreSelected = make(map[string]bool)
	home.restoreSaved = nil
	home.restoreSequence++
	sequence := home.restoreSequence
	home.restoreOpen.Set(true)
	dir := a.dataDir()
	if dir == "" {
		return
	}
	go func() {
		defer a.recoverBackground()
		saved := loadSavedTabs(filepath.Join(dir, "open-tabs.json"))
		a.update(func() {
			if !home.restoreOpen.Peek() || home.restoreSequence != sequence {
				return
			}
			home.restoreSaved = saved
			home.restoreRevision++
		})
	}()
}

// The picker reopens known locations only; it does not invoke repository
// recovery, change refs, or restore a worktree snapshot.
func (a *app) professionalRestoreRepositoriesDialog(home *professionalHomeState) {
	closeDialog := func() {
		home.restoreSequence++
		home.restoreOpen.Set(false)
		home.restoreSelected = make(map[string]bool)
	}
	a.actionDialog(liveBool(home.restoreOpen.Get), 620, "Restore repositories", closeDialog, func(_, _ ui.Element) {
		a.dialogHeader(folderOpenIcon, tr("Restore repositories"), func() string {
			return tr("Select known repositories to reopen. Git history and files are not changed.")
		}, "Close restore repositories", closeDialog)
		ui.DynamicOn(live(func() int { return home.restoreRevision }), func(_ int) {
			saved := home.restoreSaved
			seen := make(map[string]bool)
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(340), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Text(tr("Previously open repositories")).Style(s.FontWeight(s.Bold))
					for _, tab := range saved {
						path := tab.Path
						seen[cleanRecentPath(path)] = true
						a.professionalRestoreChoice(home, path)
					}
					if len(saved) == 0 {
						ui.Text(tr("No saved open repositories")).Style(s.TextColor(s.Palette.TextMuted))
					}
					ui.Text(tr("Recent repositories")).Style(s.FontWeight(s.Bold))
					count := 0
					for _, repo := range a.recentRepositories {
						if repo.EditorOnly || seen[cleanRecentPath(repo.Path)] {
							continue
						}
						seen[cleanRecentPath(repo.Path)] = true
						count++
						a.professionalRestoreChoice(home, repo.Path)
					}
					if count == 0 {
						ui.Text(tr("No other recent repositories")).Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			dialogSecondaryButton(tr("Cancel")).OnClick(handler(closeDialog))
			navPrimaryButton(tr("Restore")).Label(tr("Restore selected repositories")).Disabled(liveBool(func() bool { return a.openTab == nil || len(home.restoreSelected) == 0 })).OnClick(handler(func() {
				var paths []string
				for path, selected := range home.restoreSelected {
					if selected {
						paths = append(paths, path)
					}
				}
				closeDialog()
				for _, path := range paths {
					a.openTab(path, openGitOnly)
				}
			}))
		})
	})
}

func (a *app) professionalRestoreChoice(home *professionalHomeState, path string) {
	selected := bindFunc(func() bool { return home.restoreSelected[path] }, func(on bool) {
		if on {
			home.restoreSelected[path] = true
		} else {
			delete(home.restoreSelected, path)
		}
		redraw()
	})
	recordedInput(ui.Checkbox(selected, path)).Tooltip(path)
}
