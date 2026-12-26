package app

import (
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalHomeLeftWidth       float32 = 180
	professionalHomeCenterWidth     float32 = 500
	professionalHomeActionHeight    float32 = 36
	professionalHomeActionGap       float32 = 20
	professionalHomeRowHeight       float32 = 31
	professionalHomeListHeight      float32 = 322
	professionalManagerHeaderHeight float32 = 50
	professionalManagerSidebarWidth float32 = 140
	professionalManagerButtonWidth  float32 = 100
	professionalManagerButtonHeight float32 = 39
	professionalManagerMainMaxWidth float32 = 860
	professionalManagerRowHeight    float32 = 60
)

func (a *app) professionalPickerPage(home *professionalHomeState, topInset float32) {
	ui.Watch(live(func() bool { return a.professionalCloneURLRequested }), func(requested, _ bool) {
		if !requested {
			return
		}
		a.professionalCloneURLRequested = false
		if a.state == stateEmpty || a.state == stateError {
			a.openProfessionalCloneURLManager(home)
		}
	})
	ui.OnCleanup(safeEvent0(func() {
		home.openBrowseSeq++
		home.clonePrefsSeq++
		if home.cloneTab.Peek() == professionalCloneGitHub {
			a.clonePicker.stop()
		}
		if a.professionalHomeManagerOpen {
			a.professionalHomeManagerOpen = false
		}
		if a.cloneOpen && a.state != stateCloning {
			a.closeCloneForm()
		}
	}))
	a.syncRecent()
	a.syncProfessionalRecent(home)
	addWindowKeys(pageKeysRank, func(_ shortcutDefinition, run func()) { run() }, func(bind keyBinder) {
		if a.state == stateCloning || a.state == stateLoading ||
			a.shellOverlayOpen != nil && a.shellOverlayOpen() {
			return
		}
		manager := home.managerOpen.Peek()
		bind(ui.Cmd, ui.KeyK, shortcut("home/search", "Cmd+K", tr("Focus repository search")), func() {
			if manager {
				if home.managerSearch.Valid() {
					home.managerSearch.Focus()
				}
				return
			}
			if home.homeSearch.Valid() {
				home.homeSearch.Focus()
			}
		})
		if manager {
			bind(0, ui.KeyEscape, shortcut("home/manager-close", "Esc", tr("Close repository manager")), func() {
				a.closeProfessionalManager(home)
			})
			if home.managerSection.Peek() == professionalManagerOpen &&
				home.openView.Peek() != professionalOpenPath {
				bind(0, ui.KeyUp, shortcutDefinition{}, func() { a.moveRecentSelection(home, -1) })
				bind(0, ui.KeyDown, shortcutDefinition{}, func() { a.moveRecentSelection(home, 1) })
			}
			return
		}
		if !a.hasRecentHistory() || len(a.professionalRecentOrder(home)) == 0 {
			return
		}
		bind(0, ui.KeyUp, shortcutDefinition{}, func() { a.moveRecentSelection(home, -1) })
		bind(0, ui.KeyDown, shortcutDefinition{}, func() { a.moveRecentSelection(home, 1) })
	})

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background))
	a.observeClicks(root).Children(func() {
		a.homeBackgroundView()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.DynamicOn(live(home.managerOpen.Get), func(manager bool) {
					if manager {
						a.professionalRepositoryManagerView(home)
						return
					}
					a.professionalHomeView(home, topInset)
				})
			})
			a.professionalStatusBar()
		})
		a.professionalRestoreRepositoriesDialog(home)
	})
}

func (a *app) professionalHomeView(home *professionalHomeState, topInset float32) {
	window := ui.Current()
	ui.DynamicOn(live(func() int {
		width := window.Size().Get().Width
		if width >= 740 {
			return 3
		}
		if width >= 540 {
			return 2
		}
		return 1
	}), func(columns int) {
		if columns == 3 {
			top := max(95-topInset, float32(0))
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(top, 50, 24, 50),
				s.Gap(50), s.Align(s.Start)).Children(func() {
				a.professionalHomeActions(home, false)
				centerWidth := func() float32 {
					return min(professionalHomeCenterWidth, max(float32(260), window.Size().Get().Width-480))
				}
				a.professionalHomeCenter(home, true, centerWidth)
				a.professionalHomeRight(home, true, func() float32 { return min(float32(220), window.Size().Get().Width-380-centerWidth()) })
			})
			return
		}
		if columns == 2 {
			top := max(95-topInset, float32(0))
			ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(top, 24, 28, 24), s.Gap(24), s.Align(s.Start)).Children(func() {
					a.professionalHomeActions(home, true)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(28)).Children(func() {
						width := func() float32 {
							return min(professionalHomeCenterWidth, max(float32(0), window.Size().Get().Width-252))
						}
						a.professionalHomeCenter(home, false, width)
						a.professionalHomeRight(home, false, width)
					})
				})
			})
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(28, 24, 28, 24), s.Gap(28)).Children(func() {
				a.professionalHomeActions(home, true)
				width := func() float32 { return min(professionalHomeCenterWidth, max(float32(0), window.Size().Get().Width-48)) }
				a.professionalHomeCenter(home, false, width)
				a.professionalHomeRight(home, false, width)
			})
		})
	})
}

func (a *app) professionalHomeActions(home *professionalHomeState, compact bool) {
	column := recordGroup(ui.Column().Key("professional-home-actions")).Style(
		s.Width(professionalHomeLeftWidth), s.NoShrink(true), s.Gap(professionalHomeActionGap))
	if !compact {
		column.Style(s.Height(s.Fill))
	}
	column.Children(func() {
		home.cloneButton = a.professionalHomeAction("Clone repository", "Clone repository", "Clone a remote repository",
			downloadIcon, true, func() {
				a.ensureProfessionalCloneParent()
				a.openCloneForm()
				a.openProfessionalManager(home, professionalManagerClone)
			})
		a.professionalHomeAction("Open repository", "Open repository", "Open a local folder or repository",
			folderOpenIcon, true, func() { a.openProfessionalManager(home, professionalManagerOpen) })
		a.professionalHomeAction("New repository", "New repository", "Create a new local Git repository",
			initRepoIcon, true, func() { a.openProfessionalManager(home, professionalManagerNew) })
		a.professionalHomeAction("Restore", "Restore", "Reopen saved or recent repositories",
			softResetIcon, true, func() { a.openProfessionalRestoreRepositories(home) })
		a.professionalHomeAction("Settings", "Settings", "Open settings (Ctrl+,)",
			settingsIcon, true, a.openSettings)
		if !compact {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
		a.professionalHomeAction("Scheduled tasks", "Scheduled tasks",
			"Configure scheduled Git syncs and safe updates in a separate tab.", refreshIcon, true, func() {
				if a.openUtilityTab == nil {
					return
				}
				a.openUtilityTab("scheduled-tasks", tr("Scheduled tasks"), func(page *app) {
					page.professionalSchedulePage()
				})
			})
		if a.openUtilityTab != nil {
			a.professionalHomeAction("Table compare", "Table compare",
				"Compare CSV, TSV, and XLSX tables in a separate tab.", sectionIcons[sectionCompare], true, func() {
					a.openUtilityTab("table-compare", tr("Table compare"), func(page *app) {
						page.professionalTableComparePage()
					})
				})
		} else {
			a.professionalHomeAction("Table compare", "Table compare",
				"Table compare is unavailable in this window.", sectionIcons[sectionCompare], false, nil)
		}
	})
}

func (a *app) professionalHomeAction(label, accessible, tooltip string, icon *ui.SVG, enabled bool, run func()) ui.Element {
	button := navButtonBase().Key("professional-home-"+label).Label(tr(accessible)).Tooltip(tr(tooltip)).
		Style(s.Width(professionalHomeLeftWidth), s.Height(professionalHomeActionHeight), s.NoShrink(true),
			s.Padding(0, 12), s.Gap(10), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0),
			cornerRadius(6), classicBevel(false),
			restyled(func(t *ui.Theme) s.Attr {
				if !enabled {
					return s.Of(s.Background(s.Transparent), s.TextColor(t.TextMuted.Alpha(0.65)))
				}
				return s.Of(s.Background(s.Transparent), s.TextColor(t.Text),
					s.Hover(s.Background(t.SurfaceHover)))
			})).Disabled(!enabled)
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(15), s.NoShrink(true), restyled(func(t *ui.Theme) s.Attr {
			if !enabled {
				return s.TextColor(t.TextMuted.Alpha(0.55))
			}
			return s.TextColor(t.Accent)
		}))
		ui.Text(tr(label)).Style(s.FontSize(13), s.SingleLine(true))
	})
	if enabled && run != nil {
		button.OnClick(handler(run))
	}
	return button
}

func (a *app) professionalHomeCenter(home *professionalHomeState, wide bool, width func() float32) {
	services := currentServices()
	column := recordGroup(ui.Column().Key("professional-home-center")).Style(
		s.Dynamic(func() s.Attr { return s.Width(width()) }), s.NoShrink(true), s.Gap(14))
	if wide {
		column.Style(s.Height(s.Fill))
	}
	column.Children(func() {
		input := searchField(bind(&a.recentFilter))
		input.Label(tr("Search recent folders"))
		input.Placeholder(tr("Search repositories (⌘K)"))
		input.AutoFocus()
		a.onKeyShortcut(input.Element, ui.Cmd|ui.Shift, ui.KeyO,
			shortcut(professionalCloneShortcutID, cmdShortcutChord()+"+Shift+O", tr("Clone repository")),
			func() bool { return a.professionalCloneShortcutAvailable(true) },
			func() { a.requestProfessionalCloneURL(true) })
		input.OnSubmit(handler(func() {
			a.syncRecent()
			a.syncProfessionalRecent(home)
			if a.selectedRecent >= 0 && a.selectedRecent < len(a.recentRepositories) {
				a.openRecent(a.recentRepositories[a.selectedRecent].Path)
			}
		}))
		home.homeSearch = recordedInput(input.Element).Label(tr("Search recent folders")).
			Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(6), classicBevel(false))

		ui.Row().Key("professional-home-tabs").Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center),
			s.Gap(24)).Children(func() {
			a.professionalHomeTab(home, "Recent", "Show recent repositories", professionalRecentRecent, width)
			a.professionalHomeTab(home, "Favorites", "Show pinned repositories", professionalRecentFavorites, width)
			a.professionalHomeTab(home, "All", "Show all repositories", professionalRecentAll, width)
		})

		ui.DynamicOn(live(func() int {
			switch {
			case a.state == stateError:
				return 1
			case a.offerInitPath != "":
				return 2
			}
			return 0
		}), func(kind int) {
			switch kind {
			case 1:
				a.pickerErrorView()
			case 2:
				a.initPromptView()
			}
		})

		ui.Show(live(func() bool { return a.settings.HomeRecentHidden }), func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(professionalHomeListHeight), s.Align(s.Center),
				s.Justify(s.Center), s.Gap(8), s.Padding(16)).Children(func() {
				ui.Icon(eyeIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
				ui.Text(tr("Recent repositories are hidden.")).Style(s.FontSize(13), s.FontWeight(s.Bold))
				navButton(tr("Show recent repositories")).OnClick(handler(func() {
					a.settings.HomeRecentHidden = false
					a.saveSettings()
					redraw()
				}))
			})
		}, func() {
			ui.Show(live(func() bool {
				return len(filterRecentMode(a.recentRepositories, "", nil)) > 0
			}), func() {
				ui.Text(live(func() string {
					switch home.recentView.Get() {
					case professionalRecentFavorites:
						return tr("Favorite repositories")
					case professionalRecentAll:
						return tr("All repositories")
					default:
						return tr("Recent repositories")
					}
				})).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true))
			})

			ui.Show(live(func() bool {
				a.syncRecent()
				a.syncProfessionalRecent(home)
				return len(a.professionalRecentOrder(home)) == 0
			}), func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(professionalHomeListHeight), s.Align(s.Center),
					s.Justify(s.Center), s.Gap(6), s.Padding(16)).Children(func() {
					ui.Icon(searchIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
					ui.Text(live(func() string {
						if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
							return tr("Ready when you are.")
						}
						if home.recentView.Get() == professionalRecentFavorites && !a.professionalRecentHasFavorites() {
							return tr("No favorite repositories yet")
						}
						return tr("No folders match your search")
					})).Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Text(live(func() string {
						if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
							return tr("Open a local folder or clone a repository to get started.")
						}
						if home.recentView.Get() == professionalRecentFavorites && !a.professionalRecentHasFavorites() {
							return tr("Pin a repository from its More actions menu to keep it here.")
						}
						return tr("Try a different name or path.")
					})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
				})
			}, func() {
				list := ui.ScrollView().Label(tr("Repositories")).KeepScrollbars(true).
					Style(s.Width(s.Fill), s.Height(professionalHomeListHeight), s.NoShrink(true))
				ui.AfterFrame(safeEvent0(func() { a.homeListRect = list.Bounds() }))
				list.Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
						ui.For(live(func() []professionalRecentItem {
							a.syncRecent()
							a.syncProfessionalRecent(home)
							return a.professionalRecentItems(home)
						}), func(item professionalRecentItem) recentHistoryKey {
							if item.kind == professionalRecentHeader {
								return recentHistoryKey{path: item.header}
							}
							return item.key
						}, func(item professionalRecentItem) {
							if item.kind == professionalRecentHeader {
								return
							}
							a.professionalCompactRecentRow(home, item.key, list, services)
						})
					})
				})
			})

			ui.Text(live(func() string {
				a.syncRecent()
				a.syncProfessionalRecent(home)
				count := len(a.professionalRecentOrder(home))
				label := "%d folders"
				if count == 1 {
					label = "%d folder"
				}
				return trf(label, count)
			})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
		})

		if wide {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
	})
}

func (a *app) professionalHomeTab(home *professionalHomeState, label, tooltip string, view int, width func() float32) {
	active := func() bool { return home.recentView.Peek() == view }
	button := navButtonBase().Key("professional-home-tab-"+label).Label(tr(label)).Tooltip(tr(tooltip)).
		Style(s.Height(24), s.Padding(0, 2), s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(0), s.Background(s.Transparent), classicBevel(false),
			restyled(func(t *ui.Theme) s.Attr {
				if active() {
					return s.TextColor(t.Accent)
				}
				return s.Of(s.TextColor(t.TextMuted), s.Hover(s.TextColor(t.Text)))
			}))
	button.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
			ui.Text(tr(label)).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
			ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(min(float32(100), max(float32(0), (width()-60)/3))) }), s.Height(2), restyled(func(t *ui.Theme) s.Attr {
				if active() {
					return s.Background(t.Accent)
				}
				return s.Background(s.Transparent)
			}))
		})
	})
	button.OnClick(handler(func() {
		home.recentView.Set(view)
		a.syncProfessionalRecent(home)
		redraw()
	}))
}

func (a *app) professionalCompactRecentRow(home *professionalHomeState, key recentHistoryKey, list ui.Element, services uiServices) {
	window := ui.Current()
	repositoryFor := func() recentRepository {
		if i := a.recentIndex(key); i >= 0 {
			return a.recentRepositories[i]
		}
		return recentRepository{Path: key.path, EditorOnly: key.editorOnly}
	}
	selected := func() bool {
		a.syncProfessionalRecent(home)
		return a.selectedRecent >= 0 && a.selectedRecent == a.recentIndex(key)
	}
	row := ui.Row().Focusable().Role(ui.RoleButton).Label(trf("Open %s", key.path)).FocusRing(true).
		AccessSelected(live(selected))
	row.Style(s.Width(s.Fill), s.Height(professionalHomeRowHeight), s.NoShrink(true), s.Align(s.Stretch),
		s.Overflow(s.Clip), cornerRadius(4), s.BorderWidth(0), classicBevel(false),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Background(t.Accent.Alpha(0.16)), s.Hover(s.Background(t.Accent.Alpha(0.22))))
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		}))
	recordedInput(row)
	stopArea(row, list)
	skipStop(row, func() bool { return !selected() })
	var first ui.Element
	own := func() bool { return selected() && row.Focused() }
	a.onKeyShortcut(row, 0, ui.KeyUp, shortcut("home/recent-up", "Up", tr("Choose the repository above")), own,
		func() { a.moveRecentSelectionFrom(home, -1, true) })
	a.onKeyShortcut(row, 0, ui.KeyDown, shortcut("home/recent-down", "Down", tr("Choose the repository below")), own,
		func() { a.moveRecentSelection(home, 1) })
	a.onKeyShortcut(row, 0, ui.KeyRight, shortcut("home/recent-actions", "Right", tr("Move to the repository's actions")), own,
		func() { a.focusStop(first) })
	a.onKeyShortcut(row, 0, ui.KeyLeft, shortcut("home/recent-left", "Left", tr("Move to the left side of the page")), own,
		func() {
			if home.homeSearch.Valid() {
				home.homeSearch.Focus()
				return
			}
			a.moveFromStop(row, -1, 0)
		})
	a.onKeyShortcut(row, 0, ui.KeyEnter, shortcut("home/recent-open", "Enter", tr("Open")), own, func() {
		if !a.recentMulti {
			a.openRecent(key.path)
		}
	})
	ui.Watch(live(selected), func(chosen, _ bool) {
		if chosen {
			a.homeRowStop = row
		}
	})
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if !a.revealRecent || !selected() {
			return
		}
		a.revealRecent = false
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if !window.FocusTakesText() {
			row.Focus()
		}
	})
	selectRow := func() {
		if i := a.recentIndex(key); i >= 0 {
			a.selectedRecent = i
			a.homeRowStop = row
			a.revealRecent = false
		}
	}
	row.OnClick(handler(func() {
		selectRow()
		row.Focus()
	}))
	row.OnPointer(safeEvent(onDoubleClick(func() {
		if a.recentMulti {
			return
		}
		selectRow()
		a.openRecent(key.path)
	})))
	row.PopoverMenu(safeEvent(func(m *ui.Menu) { a.recentRowMenu(m, repositoryFor(), services) }))
	row.Children(func() {
		ui.Box().Style(s.Width(2), s.Height(s.Fill), restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Background(t.Accent)
			}
			return s.Background(s.Transparent)
		}))
		ui.DynamicOn(live(repositoryFor), func(repo recentRepository) {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 8, 0, 8), s.Gap(8)).Children(func() {
				ui.Text(repo.displayName()).Style(s.FontSize(13), s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
				if repo.Pinned {
					ui.Icon(pinIcon).Style(s.FontSize(11), s.NoShrink(true), s.TextColor(s.Palette.Accent)).
						Label(tr("Pinned")).Tooltip(tr("Pinned to the top"))
				}
				ui.Text(repo.Path).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted),
					s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1))
				if identity := professionalRecentIdentityLabel(repo); identity != "" {
					ui.Text(identity).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true), s.NoShrink(true))
				}
				first = a.professionalCompactRecentActions(home, repo, row, selected, services)
			})
		})
	})
}

func professionalRecentIdentityLabel(repo recentRepository) string {
	_, remote := canonicalRemoteReference(repo.Path)
	if remote {
		return tr("Remote")
	}
	identity := strings.TrimSpace(repo.Branch)
	if identity == "(no branch)" {
		identity = ""
	}
	if repo.Worktree {
		if identity == "" {
			identity = strings.TrimSpace(repo.WorktreeName)
		}
		if identity == "" {
			return tr("Worktree")
		}
		return tr("Worktree") + " · " + identity
	}
	return identity
}

func (a *app) professionalCompactRecentActions(home *professionalHomeState, repo recentRepository, row ui.Element, selected func() bool, services uiServices) ui.Element {
	window := ui.Current()
	var first ui.Element
	action := func(label, tooltip string, icon *ui.SVG, grey ...func() bool) ui.Element {
		button := navButtonBase().Label(label).Tooltip(tooltip).
			Style(s.Width(26), s.Height(26), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
				cornerRadius(4), homeButtonHover(s.Palette.SurfacePressed))
		button.Children(func() {
			ui.Icon(icon).Style(s.FontSize(14), restyled(func(t *ui.Theme) s.Attr {
				if len(grey) > 0 && grey[0]() {
					return s.TextColor(t.TextMuted.Alpha(0.35))
				}
				return s.TextColor(t.Text)
			}))
		})
		skipStop(button, func() bool { return !selected() })
		stopVertical(button, func(dir float32) {
			a.revealRecent = true
			a.moveRecentSelectionFrom(home, int(dir), true)
		})
		if !first.Valid() {
			first = button
			stopBack(button, row)
		}
		return button
	}
	ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Padding(0, 4, 0, 0)).Children(func() {
		pinLabel := "Pin to top"
		if repo.Pinned {
			pinLabel = "Unpin from top"
		}
		action(tr(pinLabel)+" "+repo.Path, tr(pinLabel), pinIcon).OnClick(handler(func() {
			a.setRecentPinned(repo.Path, repo.EditorOnly, !repo.Pinned)
			redraw()
		}))
		if repo.EditorOnly {
			none := tr("This folder is not a Git repository, so it has no worktrees")
			button := navButtonBase().Label(tr("Open worktree")+" "+repo.Path).Tooltip(none).Disabled(true).
				Style(s.Width(26), s.Height(26), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Transparent), s.BorderWidth(0))
			button.Children(func() {
				ui.Icon(worktreesIcon).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted.Alpha(0.35)))
			})
		} else {
			gone := func() bool { return a.recentFolderGone(repo.Path) }
			none := func() bool { return gone() || a.recentNoWorktrees[cleanRecentPath(repo.Path)] }
			worktrees := action(tr("Open worktree")+" "+repo.Path, "", worktreesIcon, none).
				Tooltip(live(func() string {
					if gone() {
						return tr("Repository folder no longer exists")
					}
					if none() {
						return tr("No linked worktrees")
					}
					return tr("Choose a main or linked worktree to open")
				})).
				Disabled(liveBool(func() bool {
					state := &a.homeWorktrees
					return gone() || none() && !(state.dropdown && state.menuOpen && state.source == repo.Path)
				}))
			a.recentWorktreeMenu(window, worktrees, repo.Path)
		}
		gone := func() bool { return a.recentFolderGone(repo.Path) }
		action(trf("Open %s in editor", repo.Path), "", fileCodeIcon, gone).
			Tooltip(live(func() string {
				if gone() {
					return tr("Repository folder no longer exists")
				}
				return tr("Open in built-in editor")
			})).Disabled(liveBool(gone)).
			OnClick(handler(func() { a.openRecentInEditor(repo.Path) }))
		more := action(tr("More actions")+" "+repo.Path, tr("More actions"), moreIcon)
		more.PopoverMenuButton(safeEvent(func(m *ui.Menu) { a.recentRowMenu(m, repo, services) }),
			ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		keepStopArrows(more)
	})
	return first
}

func (a *app) professionalHomeRight(home *professionalHomeState, wide bool, width func() float32) {
	column := recordGroup(ui.Column().Key("professional-home-links")).Style(
		s.Dynamic(func() s.Attr { return s.Width(width()) }), s.NoShrink(true), s.Gap(4))
	if wide {
		column.Style(s.Height(s.Fill))
	}
	column.Children(func() {
		a.professionalHomeLink("Resources", "Open the ugitgo project page", externalLinkIcon, func() {
			currentServices().OpenURL(projectRepositoryURL)
		})
		a.professionalHomeLink("Learn Git", "Open the ugitgo guide", gitIcon, func() {
			currentServices().OpenURL(projectRepositoryURL + "/blob/main/docs/guide.md")
		})
		a.professionalHomeLink("Feedback", "Report an issue or request a feature", inboxIcon, func() {
			currentServices().OpenURL(projectRepositoryURL + "/issues")
		})
		more := a.professionalHomeLinkButton(tr("More tools"), tr("More tools and home options"), moreIcon)
		more.PopoverMenuButton(safeEvent(func(m *ui.Menu) { a.professionalHomeMoreMenu(m, home) }),
			ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}})
		keepStopArrows(more)
		if wide {
			ui.Box().Style(s.Grow(1), s.MinHeight(0))
		}
		hint := ui.Text("ugitgo <path>").Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		a.terminalLaunchTooltip(hint)
	})
}

func (a *app) professionalHomeMoreMenu(m *ui.Menu, home *professionalHomeState) {
	m.Item(tr("Workbench")).Tooltip(tr("Find worktrees and branches across your repositories")).
		Disabled(a.openWorkbenchTab == nil).OnClick(handler(func() {
		if a.openWorkbenchTab != nil {
			a.openWorkbenchTab()
		}
	}))
	m.Item(tr("Safety journal")).OnClick(handler(a.openActivityRecovery))
	m.Item(tr("SSH or Docker")).Tooltip(tr("Connect to a remote workspace")).OnClick(handler(a.openRemotePicker))
	m.Item(tr("Git hosting settings")).Tooltip(tr("Create, edit and load named Git hosting settings")).
		OnClick(handler(a.openHostingAccess))
	m.Item(tr("What's new")).Tooltip(tr("Recent features worth a try")).OnClick(handler(a.openWhatsNew))
	m.Item(tr("Pull request inbox")).Tooltip(tr("Open requests from all your repositories")).
		OnClick(handler(a.openRequestInbox))
	m.Item(tr("Keyboard shortcuts")).Tooltip(tr("Open keyboard shortcuts (F1)")).OnClick(handler(a.openKeybindings))
	m.Submenu(tr("Theme"), a.themeMenuItems)
	m.Separator()
	recentLabel := "Hide recent repositories"
	if a.settings.HomeRecentHidden {
		recentLabel = "Show recent repositories"
	}
	m.Item(tr(recentLabel)).Tooltip(tr("Show or hide the recent repository list")).OnClick(handler(func() {
		a.settings.HomeRecentHidden = !a.settings.HomeRecentHidden
		a.saveSettings()
		redraw()
	}))
	m.Item(tr("Repository manager")).Tooltip(tr("Manage recent repositories, clone or create a repository")).
		OnClick(handler(func() { a.openProfessionalManager(home, professionalManagerOpen) }))
	m.Item(tr("Classic home")).Tooltip(tr("Switch to the classic home page")).OnClick(handler(func() {
		a.settings.ClassicLayout = true
		a.changed()
		home.classicHome.Set(true)
		redraw()
	}))
	m.Separator()
	m.Item(tr("ugitgo <path>")).Tooltip(tr("Open a repository or folder from the terminal")).Disabled(true)
}

func (a *app) professionalHomeLink(label, tooltip string, icon *ui.SVG, run func()) ui.Element {
	button := a.professionalHomeLinkButton(tr(label), tr(tooltip), icon)
	button.OnClick(handler(run))
	return button
}

func (a *app) professionalHomeLinkButton(label, tooltip string, icon *ui.SVG) ui.Element {
	button := navButtonBase().Key("professional-home-link-"+label).Label(label).Tooltip(tooltip).
		Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start),
			s.BorderWidth(0), s.Background(s.Transparent), cornerRadius(5), classicBevel(false),
			homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		ui.Text(label).Style(s.FontSize(12), s.SingleLine(true), s.Ellipsis("…"))
	})
	return button
}

func (a *app) professionalHomeDynamicLink(home *professionalHomeState, key string, label func() string, tooltip string, icon *ui.SVG, run func()) {
	_ = home
	button := navButtonBase().Key("professional-home-link-"+key).Tooltip(tr(tooltip)).
		Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start),
			s.BorderWidth(0), s.Background(s.Transparent), cornerRadius(5), classicBevel(false),
			homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(13), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		ui.Text(live(label)).Style(s.FontSize(12), s.SingleLine(true), s.Ellipsis("…"))
	})
	button.OnClick(handler(run))
}

func (a *app) openProfessionalManager(home *professionalHomeState, section int) {
	home.openBrowseSeq++
	if section != professionalManagerClone && a.cloneOpen {
		a.closeCloneForm()
	}
	a.professionalHomeManagerOpen = true
	home.managerOpen.Set(true)
	home.managerSection.Set(section)
	switch section {
	case professionalManagerClone:
		a.ensureProfessionalCloneState()
		a.startProfessionalCloneManager(home)
	case professionalManagerOpen:
		home.openView.Set(professionalOpenRecent)
		home.recentView.Set(professionalRecentRecent)
	case professionalManagerNew:
		home.newTab.Set(professionalNewRepository)
		home.newOpen.Set(true)
	}
	redraw()
}

// openProfessionalCloneURLManager enters the actual Git URL page without
// starting the hosted-account picker. An existing clone draft stays intact.
func (a *app) openProfessionalCloneURLManager(home *professionalHomeState) {
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if a.clonePicker.open {
		a.closeClonePicker()
	}
	newDraft := !a.cloneOpen
	if newDraft {
		a.ensureProfessionalCloneParent()
		a.openCloneForm()
		home.cloneSubmodules.Set(true)
	}
	a.professionalHomeManagerOpen = true
	home.managerSection.Set(professionalManagerClone)
	home.cloneTab.Set(professionalCloneGit)
	home.managerOpen.Set(true)
	if newDraft {
		a.updateProfessionalCloneDestination()
		a.loadProfessionalCloneShortcutPreferences(home)
	}
	if home.cloneURLInput.Valid() {
		home.cloneURLInput.Focus()
	}
	redraw()
}

func (a *app) loadProfessionalCloneShortcutPreferences(home *professionalHomeState) {
	if a.pathUserData == "" {
		return
	}
	sequence, generation, parent, directory := home.clonePrefsSeq, a.cloneGeneration, a.cloneParent, a.pathUserData
	go func() {
		defer a.recoverBackground()
		prefs := loadProfessionalClonePreferences(directory)
		a.update(func() {
			if home.clonePrefsSeq != sequence || a.cloneGeneration != generation || !a.cloneOpen ||
				!home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerClone ||
				home.cloneTab.Peek() != professionalCloneGit || a.cloneParent != parent || a.cloneDestinationManual {
				return
			}
			if prefs.Parent != "" {
				a.cloneParent = prefs.Parent
				a.updateProfessionalCloneDestination()
				redraw()
			}
		})
	}()
}

func (a *app) ensureProfessionalCloneState() {
	a.ensureProfessionalCloneParent()
	if a.cloneModeChoice == "" {
		a.cloneModeChoice = tr(cloneModeLabels[repository.CloneFull])
	}
	a.cloneOpen = true
}

func (a *app) closeProfessionalManager(home *professionalHomeState) {
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if a.clonePicker.open {
		a.closeClonePicker()
	}
	if a.cloneOpen {
		a.closeCloneForm()
	}
	a.professionalHomeManagerOpen = false
	home.managerOpen.Set(false)
	home.openView.Set(professionalOpenRecent)
	home.recentView.Set(professionalRecentRecent)
	home.newOpen.Set(false)
	home.openError.Set("")
	redraw()
}

func (a *app) professionalRepositoryManagerView(home *professionalHomeState) {
	ui.Column().Key("professional-repository-manager").Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		// Native Tab wraps from the status group to Close in tree order.
		// Give layoutKeys the full header and body as rows so its column-first
		// ordering also places Close before the sidebar, not in the right column.
		recordGroup(ui.Row()).Style(s.Width(s.Fill), s.Height(professionalManagerHeaderHeight), s.NoShrink(true),
			s.Padding(0, 20), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text(tr("Repository manager")).Style(s.FontSize(16), s.FontWeight(s.Bold),
				s.TextColor(s.Palette.Accent),
				s.SingleLine(true), s.Grow(1), s.MinWidth(0))
			iconButton("Close repository manager", tr("Close repository manager"), closeIcon, nil, func() {
				a.closeProfessionalManager(home)
			})
		})
		ui.Divider()
		recordGroup(ui.Row()).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, 20, 0, 0),
			s.Align(s.Start)).Children(func() {
			a.professionalManagerSidebar(home)
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MaxWidth(professionalManagerMainMaxWidth),
				s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Padding(12, 0, 0, 20)).Children(func() {
				a.professionalManagerContent(home)
			})
		})
	})
}

func (a *app) professionalManagerSidebar(home *professionalHomeState) {
	ui.Row().Key("professional-manager-sidebar").Style(
		s.Width(292), s.Height(s.Fill), s.NoShrink(true),
		s.Align(s.Start)).Children(func() {
		// Keep each column in its own keyboard group. Otherwise buttons at
		// the same height (Open and Open…) share a single Tab stop.
		recordGroup(ui.Column()).Style(s.Width(140), s.Height(s.Fill), s.Gap(6), s.Padding(13, 20, 0, 20),
			s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.Align(s.Start)).Children(func() {
			a.professionalManagerSidebarButton("Clone", "Clone repository", downloadIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerClone }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerClone) })
			a.professionalManagerSidebarButton("Open", "Open repository", folderOpenIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerOpen }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerOpen) })
			a.professionalManagerSidebarButton("Add", "Create a local Git repository", initRepoIcon,
				func() bool { return home.managerSection.Peek() == professionalManagerNew }, true,
				func() { a.selectProfessionalManagerSection(home, professionalManagerNew) })
		})
		ui.DynamicOn(live(home.managerSection.Get), func(section int) {
			recordGroup(ui.Column()).Style(s.Width(152), s.Height(s.Fill), s.Gap(6), s.Padding(13, 20, 0, 20),
				s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.Align(s.Start)).Children(func() {
				switch section {
				case professionalManagerClone:
					a.professionalManagerSidebarButton("github.com", "Clone from GitHub",
						githubIcon, func() bool { return home.cloneTab.Peek() == professionalCloneGitHub }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneGitHub) })
					a.professionalManagerSidebarButton("Hosted services", "Clone from a Git hosting account",
						githubIcon, func() bool { return home.cloneTab.Peek() == professionalCloneHosted }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneHosted) })
					a.professionalManagerSidebarButton("URL (Git)", "Clone a Git URL",
						gitIcon, func() bool { return home.cloneTab.Peek() == professionalCloneGit }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneGit) })
					a.professionalManagerSidebarButton("URL (SVN)", "SVN cloning is not available",
						remotesIcon, func() bool { return home.cloneTab.Peek() == professionalCloneSVN }, true,
						func() { a.selectProfessionalCloneTab(home, professionalCloneSVN) })
				case professionalManagerOpen:
					a.professionalManagerSidebarButton("Recent", "Show recent repositories", historyIcon,
						func() bool { return home.openView.Peek() == professionalOpenRecent }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenRecent) })
					a.professionalManagerSidebarButton("Open…", "Open a folder or remote address", folderOpenIcon,
						func() bool { return home.openView.Peek() == professionalOpenPath }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenPath) })
					a.professionalManagerSidebarButton("Favorites", "Show pinned repositories", pinIcon,
						func() bool { return home.openView.Peek() == professionalOpenFavorites }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenFavorites) })
					a.professionalManagerSidebarButton("Groups", "Group repositories by type", worktreesIcon,
						func() bool { return home.openView.Peek() == professionalOpenGroups }, true,
						func() { a.selectProfessionalOpenView(home, professionalOpenGroups) })
				case professionalManagerNew:
					a.professionalManagerSidebarButton("Repository", "Create a local Git repository", initRepoIcon,
						func() bool { return home.newTab.Peek() == professionalNewRepository }, true,
						func() { a.selectProfessionalNewTab(home, professionalNewRepository) })
					a.professionalManagerSidebarButton("TMR", "TMR templates are not available in ugitgo yet",
						workspaceOverviewIcon, func() bool { return home.newTab.Peek() == professionalNewTMR }, false,
						nil)
				}
			})
		})
	})
}

func (a *app) professionalManagerSidebarButton(label, tooltip string, icon *ui.SVG, active func() bool, enabled bool, run func()) ui.Element {
	button := navButtonBase().Key("professional-manager-"+label).Label(tr(label)).Tooltip(tr(tooltip)).
		Checked(liveBool(active)).Disabled(!enabled).
		Style(s.Width(s.Fill), s.Height(38),
			s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0),
			cornerRadius(6), classicBevel(false),
			restyled(func(t *ui.Theme) s.Attr {
				if !enabled {
					return s.Of(s.Background(t.Surface.Alpha(0.35)), s.TextColor(t.TextMuted.Alpha(0.55)))
				}
				if active() {
					return s.Of(s.Background(t.Accent), s.TextColor(t.AccentText),
						s.Hover(s.Background(t.Accent.Alpha(0.88))))
				}
				return s.Of(s.Background(t.Surface.Alpha(0.45)), s.TextColor(t.Text),
					s.Hover(s.Background(t.SurfaceHover)))
			}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(14), s.NoShrink(true))
		ui.Text(tr(label)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
			s.Ellipsis("…"), s.MinWidth(0))
	})
	if enabled && run != nil {
		button.OnClick(handler(run))
	}
	return button
}

func (a *app) selectProfessionalManagerSection(home *professionalHomeState, section int) {
	if home.managerSection.Peek() == section {
		return
	}
	home.openBrowseSeq++
	home.clonePrefsSeq++
	if home.managerSection.Peek() == professionalManagerClone && home.cloneTab.Peek() == professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if section != professionalManagerClone && a.cloneOpen {
		a.closeCloneForm()
	}
	home.managerSection.Set(section)
	switch section {
	case professionalManagerClone:
		a.ensureProfessionalCloneState()
		a.startProfessionalCloneManager(home)
	case professionalManagerOpen:
		if home.openView.Peek() == professionalOpenPath {
			home.openView.Set(professionalOpenRecent)
			home.recentView.Set(professionalRecentRecent)
		}
	case professionalManagerNew:
		home.newOpen.Set(true)
	}
	a.syncProfessionalRecent(home)
	redraw()
}

func (a *app) selectProfessionalCloneTab(home *professionalHomeState, tab int) {
	home.clonePrefsSeq++
	if home.cloneTab.Peek() == professionalCloneGitHub && tab != professionalCloneGitHub {
		a.clonePicker.stop()
	}
	if tab != professionalCloneSVN {
		a.ensureProfessionalCloneState()
	}
	home.cloneTab.Set(tab)
	if tab == professionalCloneGitHub {
		a.enterProfessionalGitHubClone(home)
	}
	redraw()
}

func (a *app) selectProfessionalOpenView(home *professionalHomeState, view int) {
	if home.openView.Peek() != view {
		home.openBrowseSeq++
	}
	home.openView.Set(view)
	home.openError.Set("")
	switch view {
	case professionalOpenRecent:
		home.recentView.Set(professionalRecentRecent)
	case professionalOpenFavorites:
		home.recentView.Set(professionalRecentFavorites)
	case professionalOpenGroups:
		home.recentView.Set(professionalRecentGroups)
	}
	a.syncProfessionalRecent(home)
	redraw()
}

func (a *app) selectProfessionalNewTab(home *professionalHomeState, tab int) {
	home.newTab.Set(tab)
	home.newOpen.Set(true)
	home.newError.Set("")
	redraw()
}

func (a *app) professionalManagerContent(home *professionalHomeState) {
	ui.DynamicOn(live(home.managerSection.Get), func(section int) {
		switch section {
		case professionalManagerClone:
			a.professionalManagerCloneView(home)
		case professionalManagerOpen:
			a.professionalManagerOpenView(home)
		case professionalManagerNew:
			a.professionalManagerNewView(home)
		}
	})
}

func (a *app) professionalManagerCloneView(home *professionalHomeState) {
	ui.DynamicOn(live(home.cloneTab.Get), func(tab int) {
		switch tab {
		case professionalCloneGitHub:
			a.professionalGitHubCloneView(home)
		case professionalCloneHosted:
			a.professionalCloneHostedView(home)
		case professionalCloneSVN:
			a.professionalCloneSVNView(home)
		default:
			a.professionalCloneGitView(home)
		}
	})
}

func (a *app) professionalCloneGitView(home *professionalHomeState) {
	a.ensureProfessionalCloneState()
	submit := handler(func() { a.beginCloneWithProfessionalOptions(true, home.cloneSubmodules.Peek()) })
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, 12, 0)).Children(func() {
			ui.Text(tr("Repository URL")).Style(s.Height(18), s.FontSize(12))
			ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center)).Children(func() {
				input := textInput(bind(&a.cloneURL)).Placeholder(tr("https://github.com/…"))
				input.OnChange(handler(func() { a.updateProfessionalCloneDestination(); a.cloneFieldChanged() }))
				input.OnSubmit(safeEvent0(submit))
				input.AutoFocus()
				recordedField(input.Element).Label(tr("Remote repository URL")).Tooltip(tr("https://example.com/owner/repository.git or git@example.com:owner/repository.git")).Style(s.Grow(1), s.MinWidth(0), s.Height(28))
				home.cloneURLInput = input.Element
				iconButton("Choose account", tr("Choose account"), chevronDownIcon, nil, func() {
					if source := home.hostedSource.Peek(); source != "" {
						a.clonePicker.source = source
					}
					a.openClonePicker()
				}).Style(s.Width(28), s.Height(28))
			})
			ui.Box().Style(s.Height(14))
			ui.Text(tr("Local path")).Style(s.Height(18), s.FontSize(12))
			ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center), s.Gap(10)).Children(func() {
				input := textInput(bind(&a.cloneDestination)).Placeholder(tr("Parent folder / repository name"))
				input.OnChange(handler(func() { a.cloneDestinationManual = true; a.cloneFieldChanged() }))
				input.OnSubmit(safeEvent0(submit))
				recordedField(input.Element).Label(tr("Local repository path")).Style(s.Grow(1), s.MinWidth(0), s.Height(28))
				navButton(tr("Choose")).Style(s.Width(60), s.Height(28)).OnClick(handler(a.browseProfessionalCloneParent))
			})
			ui.Box().Style(s.Height(20))
			navPrimaryButton(tr("OK")).Label(tr("Clone and open")).Style(s.Width(120), s.Height(25)).
				Disabled(liveBool(func() bool { return strings.TrimSpace(a.cloneURL) == "" || strings.TrimSpace(a.cloneDestination) == "" })).OnClick(safeEvent0(submit))
			ui.Box().Style(s.Height(8))
			advanced := navButtonBase().Key("professional-clone-advanced").Label(tr("Advanced clone options")).
				Tooltip(tr("Branch, shallow clone, sparse checkout and jj options")).
				Checked(liveBool(func() bool { return home.cloneAdvanced.Get() })).
				Style(s.Height(30), s.Padding(0, 10), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0), cornerRadius(5), homeButtonHover(s.Palette.SurfaceHover))
			advanced.Children(func() { ui.Text(tr("Advanced clone options")).Style(s.FontSize(12)) })
			advanced.OnClick(handler(func() { home.cloneAdvanced.Set(!home.cloneAdvanced.Peek()); redraw() }))
			ui.Show(live(func() bool { return home.cloneAdvanced.Get() }), func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Field(tr("Branch (optional)"), func() {
						input := textInput(bind(&a.cloneBranch)).Placeholder(tr("Default branch"))
						input.OnChange(handler(a.cloneFieldChanged))
						input.OnSubmit(safeEvent0(submit))
						recordedField(input.Element).Label(tr("Branch (optional)")).Style(s.Width(s.Fill))
					}).Error(live(func() string { return a.cloneBranchError }))
					a.cloneSpeedOptions()
					recordedInput(ui.Checkbox(home.cloneSubmodules, tr("Clone submodules"))).Disabled(liveBool(func() bool {
						return a.cloneMode() != repository.CloneFull || strings.TrimSpace(a.cloneSparse) != ""
					}))
				})
			})
			ui.Show(live(func() bool { return a.cloneURLError != "" || a.cloneDestinationError != "" || a.cloneError != "" }), func() {
				ui.Text(live(func() string {
					return strings.Join([]string{a.cloneURLError, a.cloneDestinationError, a.cloneError}, " ")
				})).Style(smallText(1), s.TextColor(s.Palette.Danger)).Selectable()
			})
		})
	})
}

func (a *app) professionalCloneHostedView(home *professionalHomeState) {
	a.ensureProfessionalCloneState()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(12)).Children(func() {
			ui.Text(tr("Hosted services")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			ui.Text(tr("Choose a configured Git hosting account to browse its repositories. ugitgo never invents repositories when an account is not signed in.")).
				Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.For(live(func() []hostingSource { return a.hostingSources() }),
					func(source hostingSource) string { return source.key },
					func(source hostingSource) {
						active := func() bool { return home.hostedSource.Peek() == source.key }
						row := navButtonBase().Label(source.label()).
							Tooltip(tr("Use this Git hosting account")).
							Checked(liveBool(active)).
							Style(s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Gap(8),
								s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(1),
								s.BorderColor(s.Palette.Border), cornerRadius(5), classicBevel(false),
								restyled(func(t *ui.Theme) s.Attr {
									if active() {
										return s.Of(s.Background(t.Accent.Alpha(0.14)),
											s.BorderColor(t.Accent.Alpha(0.55)), s.TextColor(t.Accent))
									}
									return s.Of(s.Background(t.Surface), s.Hover(s.Background(t.SurfaceHover)))
								}))
						row.Children(func() {
							ui.Icon(hostingProviderIcon(hostingProviderName(source.account.Provider))).
								Style(s.FontSize(15), s.NoShrink(true))
							ui.Text(source.label()).Style(s.FontSize(12), s.SingleLine(true))
						})
						row.OnClick(handler(func() {
							home.hostedSource.Set(source.key)
							a.rememberHostingSource(source.key)
							redraw()
						}))
					})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				navPrimaryButton(tr("Choose account")).
					Tooltip(tr("Read repositories from the chosen account")).
					OnClick(handler(func() {
						a.ensureProfessionalCloneState()
						if source := home.hostedSource.Peek(); source != "" {
							a.clonePicker.source = source
						}
						a.openClonePicker()
					}))
				navButton(tr("Manage Git hosting settings")).
					Tooltip(tr("Create, edit and load named Git hosting settings")).
					OnClick(handler(a.openHostingAccess))
			})
			ui.Show(live(func() bool { return strings.TrimSpace(a.cloneURL) != "" }), func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(12), s.Gap(8), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })).Children(func() {
					ui.Text(tr("Selected repository")).Style(s.FontWeight(s.Bold))
					ui.Text(live(func() string { return repository.RedactSecrets(a.cloneURL) })).
						Style(smallText(1), s.SingleLine(true)).Selectable().Tooltip(live(func() string {
						return repository.RedactSecrets(a.cloneURL)
					}))
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						navButton(tr("Use URL (Git)")).OnClick(handler(func() {
							a.updateProfessionalCloneDestination()
							a.selectProfessionalCloneTab(home, professionalCloneGit)
						}))
						navPrimaryButton(tr("Clone and open")).OnClick(handler(func() { a.beginCloneWithProfessionalOptions(true, home.cloneSubmodules.Peek()) }))
					})
				})
			})
			ui.Text(tr("GitHub CLI manages its own credentials. If the system credential store is unavailable, it may save a token in plain text.")).
				Style(smallText(1), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *app) professionalCloneSVNView(home *professionalHomeState) {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(680), s.Gap(12)).Children(func() {
		ui.Text(tr("URL (SVN)")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
		ui.Text(tr("SVN cloning is not available in ugitgo yet. Use URL (Git) for Git repositories.")).
			Style(s.TextColor(s.Palette.TextMuted))
		ui.Field(tr("SVN repository URL"), func() {
			input := textInput(ui.NewSignal("")).Placeholder(tr("Not available in this version"))
			input.Disabled(true)
			recordedField(input.Element).Label(tr("SVN repository URL")).Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			navButton(tr("Open URL (Git)")).OnClick(handler(func() {
				home.cloneTab.Set(professionalCloneGit)
				redraw()
			}))
			navPrimaryButton(tr("Clone and open")).Disabled(true).
				Tooltip(tr("SVN is not supported by the clone backend."))
		})
	})
}

func (a *app) professionalManagerOpenView(home *professionalHomeState) {
	ui.DynamicOn(live(home.openView.Get), func(view int) {
		switch view {
		case professionalOpenPath:
			a.professionalManagerOpenPathView(home)
		case professionalOpenFavorites:
			a.professionalManagerRecentList(home, "Favorite repositories", professionalOpenFavorites)
		case professionalOpenGroups:
			a.professionalManagerRecentList(home, "Repository groups", professionalOpenGroups)
		default:
			a.professionalManagerRecentList(home, "Recent repositories", professionalOpenRecent)
		}
	})
}

func (a *app) professionalManagerRecentList(home *professionalHomeState, title string, view int) {
	services := currentServices()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Text(tr(title)).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent),
				s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			filter := searchField(bind(&a.recentFilter))
			filter.Label(tr("Search recent folders"))
			filter.Placeholder(tr("Filter by name or path"))
			filter.OnSubmit(handler(func() {
				a.syncRecent()
				a.syncProfessionalRecent(home)
				if a.selectedRecent >= 0 && a.selectedRecent < len(a.recentRepositories) {
					a.openRecent(a.recentRepositories[a.selectedRecent].Path)
				}
			}))
			home.managerSearch = recordedInput(filter.Element).Label(tr("Search recent folders")).
				Style(s.Width(240), s.Height(32), s.Padding(0, 8), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), cornerRadius(6), classicBevel(false))
		})
		ui.Show(live(func() bool {
			a.syncRecent()
			a.syncProfessionalRecent(home)
			if view == professionalOpenGroups {
				return len(a.visibleRecent) == 0
			}
			return len(a.professionalRecentOrder(home)) == 0
		}), func() {
			ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(6), s.Padding(24)).Children(func() {
				ui.Icon(searchIcon).Style(s.FontSize(20), s.TextColor(s.Palette.TextMuted))
				ui.Text(live(func() string {
					if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
						return tr("No repositories yet")
					}
					if view == professionalOpenFavorites && !a.professionalRecentHasFavorites() {
						return tr("No favorite repositories yet")
					}
					return tr("No folders match your search")
				})).Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.Text(live(func() string {
					if len(filterRecentMode(a.recentRepositories, "", nil)) == 0 {
						return tr("Open a folder or clone a repository to add one.")
					}
					if view == professionalOpenFavorites && !a.professionalRecentHasFavorites() {
						return tr("Pin a repository from its More actions menu to keep it here.")
					}
					return tr("Try a different name or path.")
				})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			list := ui.ScrollView().Label(tr("Repositories")).KeepScrollbars(true).
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			ui.AfterFrame(safeEvent0(func() { a.homeListRect = list.Bounds() }))
			list.Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
					ui.For(live(func() []professionalRecentItem {
						a.syncRecent()
						a.syncProfessionalRecent(home)
						return a.professionalRecentItems(home)
					}), func(item professionalRecentItem) recentHistoryKey {
						if item.kind == professionalRecentHeader {
							return recentHistoryKey{path: "\x00group:" + item.customGroup + "\x00" + item.header}
						}
						return item.key
					}, func(item professionalRecentItem) {
						if item.kind == professionalRecentHeader {
							a.professionalManagerGroupHeader(home, item)
							return
						}
						a.professionalManagerRecentRow(home, item.key, list, services)
					})
				})
			})
		})
		ui.Text(live(func() string {
			a.syncRecent()
			a.syncProfessionalRecent(home)
			count := len(a.professionalRecentOrder(home))
			label := "%d folders"
			if count == 1 {
				label = "%d folder"
			}
			return trf(label, count)
		})).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
	})
}

func (a *app) professionalManagerGroupHeader(home *professionalHomeState, item professionalRecentItem) {
	collapsed := func() bool {
		if item.customGroup != "" {
			return home.customCollapsed[item.customGroup]
		}
		return home.groupCollapsed.Peek()&(1<<item.group) != 0
	}
	toggle := func() {
		if item.customGroup != "" {
			home.customCollapsed[item.customGroup] = !home.customCollapsed[item.customGroup]
		} else {
			home.groupCollapsed.Set(home.groupCollapsed.Peek() ^ (1 << item.group))
		}
		a.syncProfessionalRecent(home)
		redraw()
	}
	label := item.header
	if item.customGroup == "" {
		label = tr(label)
	}
	button := navButtonBase().Key("professional-group-"+item.customGroup+"-"+item.header).Label(label).
		Checked(liveBool(collapsed)).Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(0), cornerRadius(4), classicBevel(false),
		homeButtonHover(s.Palette.SurfaceHover))
	button.Children(func() {
		ui.DynamicOn(live(collapsed), func(closed bool) {
			if closed {
				ui.Icon(chevronRightIcon).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				return
			}
			ui.Icon(chevronDownIcon).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		pillBadge(strconv.Itoa(item.count))
	})
	button.OnClick(handler(toggle))
}

func (a *app) professionalManagerRecentRow(home *professionalHomeState, key recentHistoryKey, list ui.Element, services uiServices) {
	window := ui.Current()
	repositoryFor := func() recentRepository {
		if i := a.recentIndex(key); i >= 0 {
			return a.recentRepositories[i]
		}
		return recentRepository{Path: key.path, EditorOnly: key.editorOnly}
	}
	selected := func() bool {
		a.syncProfessionalRecent(home)
		return a.selectedRecent >= 0 && a.selectedRecent == a.recentIndex(key)
	}
	row := ui.Row().Focusable().Role(ui.RoleButton).Label(trf("Open %s", key.path)).FocusRing(true).
		AccessSelected(live(selected))
	row.Style(s.Width(s.Fill), s.Height(professionalManagerRowHeight), s.NoShrink(true), s.Align(s.Stretch),
		s.Overflow(s.Clip), s.BorderWidth(0), classicBevel(false),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Background(t.Accent.Alpha(0.16)), s.Hover(s.Background(t.Accent.Alpha(0.22))))
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		}))
	recordedInput(row)
	stopArea(row, list)
	skipStop(row, func() bool { return !selected() })
	var first ui.Element
	own := func() bool { return selected() && row.Focused() }
	a.onKeyShortcut(row, 0, ui.KeyUp, shortcut("home/recent-up", "Up", tr("Choose the repository above")), own,
		func() { a.moveRecentSelectionFrom(home, -1, true) })
	a.onKeyShortcut(row, 0, ui.KeyDown, shortcut("home/recent-down", "Down", tr("Choose the repository below")), own,
		func() { a.moveRecentSelection(home, 1) })
	a.onKeyShortcut(row, 0, ui.KeyRight, shortcut("home/recent-actions", "Right", tr("Move to the repository's actions")), own,
		func() { a.focusStop(first) })
	a.onKeyShortcut(row, 0, ui.KeyLeft, shortcut("home/recent-left", "Left", tr("Move to the left side of the page")), own,
		func() {
			if home.managerSearch.Valid() {
				home.managerSearch.Focus()
				return
			}
			a.moveFromStop(row, -1, 0)
		})
	a.onKeyShortcut(row, 0, ui.KeyEnter, shortcut("home/recent-open", "Enter", tr("Open")), own, func() {
		if !a.recentMulti {
			a.openRecent(key.path)
		}
	})
	ui.Watch(live(selected), func(chosen, _ bool) {
		if chosen {
			a.homeRowStop = row
		}
	})
	ui.Watch(uiRevision().Get, func(_, _ int) {
		if !a.revealRecent || !selected() {
			return
		}
		a.revealRecent = false
		row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		if !window.FocusTakesText() {
			row.Focus()
		}
	})
	selectRow := func() {
		if i := a.recentIndex(key); i >= 0 {
			a.selectedRecent = i
			a.homeRowStop = row
			a.revealRecent = false
		}
	}
	row.OnClick(handler(func() {
		selectRow()
		row.Focus()
	}))
	row.OnPointer(safeEvent(onDoubleClick(func() {
		if a.recentMulti {
			return
		}
		selectRow()
		a.openRecent(key.path)
	})))
	row.PopoverMenu(safeEvent(func(m *ui.Menu) { a.recentRowMenu(m, repositoryFor(), services) }))
	row.Children(func() {
		ui.Box().Style(s.Width(2), s.Height(s.Fill), restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Background(t.Accent)
			}
			return s.Background(s.Transparent)
		}))
		ui.DynamicOn(live(repositoryFor), func(repo recentRepository) {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Padding(0, 10, 0, 12),
				s.Gap(10)).Children(func() {
				ui.Box().Style(s.Width(30), s.Height(30), s.NoShrink(true), cornerRadius(6),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(folderIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
						ui.Text(repo.displayName()).Style(s.FontSize(13), s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
						if repo.Pinned {
							ui.Icon(pinIcon).Style(s.FontSize(11), s.NoShrink(true),
								s.TextColor(s.Palette.Accent)).Label(tr("Pinned")).Tooltip(tr("Pinned to the top"))
						}
					})
					ui.Text(repo.Path).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).Tooltip(repo.Path)
					if identity := professionalRecentIdentityLabel(repo); identity != "" {
						ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
							ui.Text(identity).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted),
								s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
							if repo.Worktree && strings.TrimSpace(repo.RepositoryPath) != "" {
								ui.Text(tr("Main worktree")+" · "+repoName(repo.RepositoryPath)).
									Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted),
										s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
							}
						})
					}
				})
				first = a.professionalCompactRecentActions(home, repo, row, selected, services)
			})
		})
	})
}

func (a *app) professionalManagerOpenPathView(home *professionalHomeState) {
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(620), s.Gap(12), s.Padding(0, 0, 12, 0)).Children(func() {
			ui.Text(tr("Open repository")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			ui.Field(tr("Folder path"), func() {
				input := textInput(bind(&a.path))
				input.Label(tr("Folder path"))
				input.Placeholder(live(func() string {
					if home.openType.Get() == 1 {
						return tr("ssh:// or docker:// remote address")
					}
					if runtime.GOOS == "windows" {
						return tr("Folder, ssh://, docker:// or wsl://, then Enter")
					}
					return tr("Folder, ssh:// or docker://, then Enter")
				}))
				input.AutoFocus()
				input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
				field := recordedField(input.Element).Label(tr("Folder path")).Style(s.Width(s.Fill))
				home.openPathInput = field
				a.pickerPathFocus = field
			})
			ui.Row().Style(s.Align(s.End), s.Gap(8)).Children(func() {
				navButton(tr("Browse folder")).
					Tooltip(tr("Choose a folder for this repository")).
					OnClick(handler(func() { a.browseProfessionalOpen(home) }))
			})
			ui.Row().Style(s.Align(s.End), s.Gap(12), s.Wrap(true)).Children(func() {
				ui.Field(tr("Location"), func() {
					tabs := ui.Tabs(home.openType, tr("Local"), tr("Remote"))
					recordedInput(tabs.Element).Label(tr("Repository location type")).Style(s.Width(200))
				})
				ui.Field(tr("Alias (optional)"), func() {
					input := textInput(home.openAlias).Placeholder(tr("Optional display name"))
					input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
					recordedField(input.Element).Label(tr("Alias (optional)")).Style(s.Width(240))
				})
			})
			ui.Field(tr("Group"), func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					input := textInput(home.openGroup).Placeholder(tr("Optional group"))
					input.OnSubmit(handler(func() { a.submitProfessionalOpen(home) }))
					recordedField(input.Element).Label(tr("Group")).Style(s.Width(240))
					button := navButton(tr("Choose group"))
					button.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
						for _, name := range a.professionalCustomGroups() {
							m.Item(name).OnClick(handler(func() { home.openGroup.Set(name); home.openGroupClear.Set(false) }))
						}
						m.Item(tr("No group")).OnClick(handler(func() { home.openGroup.Set(""); home.openGroupClear.Set(true) }))
					}))
					keepStopArrows(button)
				})
			})
			ui.Show(live(func() bool { return home.openType.Get() == 1 }), func() {
				ui.Text(tr("Alias and group are applied when opening a local repository.")).Style(smallText(1), s.TextColor(s.Palette.TextMuted))
			})
			ui.Show(live(func() bool { return home.openError.Get() != "" }), func() {
				ui.Text(live(home.openError.Get)).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
			ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
				navButton(tr("Cancel")).OnClick(handler(func() { a.closeProfessionalManager(home) }))
				navPrimaryButton(tr("Open repository")).
					Tooltip(tr("Open the local or remote repository")).
					Disabled(liveBool(func() bool { return strings.TrimSpace(a.path) == "" })).
					OnClick(handler(func() { a.submitProfessionalOpen(home) }))
			})
		})
	})
}

func (a *app) submitProfessionalOpen(home *professionalHomeState) {
	path := strings.TrimSpace(a.path)
	if path == "" {
		home.openError.Set(tr("Enter a folder or remote address."))
		redraw()
		return
	}
	_, remote := canonicalRemoteReference(path)
	if home.openType.Peek() == 1 && !remote {
		home.openError.Set(tr("Enter an SSH or Docker address."))
		redraw()
		return
	}
	if home.openType.Peek() == 0 && remote {
		home.openError.Set(tr("Select Remote for an SSH or Docker address."))
		redraw()
		return
	}
	home.openError.Set("")
	if remote {
		a.clearProfessionalPendingOpen()
	} else {
		a.prepareProfessionalPendingOpen(path, home.openAlias.Peek(), home.openGroup.Peek(), home.openGroupClear.Peek() && strings.TrimSpace(home.openGroup.Peek()) == "")
	}
	a.closeProfessionalManager(home)
	claim := a.claimOpen
	if claim != nil {
		a.claimOpen = func(path string) bool {
			claimed := claim(path)
			if claimed {
				a.applyProfessionalPendingOpen(path, true)
			}
			return claimed
		}
		defer func() { a.claimOpen = claim }()
	}
	a.openFromPicker()
}

func (a *app) professionalManagerNewView(home *professionalHomeState) {
	ui.DynamicOn(live(home.newTab.Get), func(tab int) {
		if tab == professionalNewTMR {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(10), s.Padding(24)).Children(func() {
				ui.Text(tr("TMR")).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
				ui.Text(tr("TMR templates are not available in ugitgo yet.")).
					Style(s.TextColor(s.Palette.TextMuted))
				navButton(tr("Repository")).OnClick(handler(func() {
					a.selectProfessionalNewTab(home, professionalNewRepository)
				}))
			})
			return
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(620), s.Gap(10), s.Padding(0, 0, 12, 0)).Children(func() {
				ui.Text(tr("New local repository")).Style(s.FontSize(18), s.FontWeight(s.Bold),
					s.TextColor(s.Palette.Accent))
				ui.Text(tr("Create a Git repository in a local folder. The folder is created if needed.")).
					Style(smallText(1), s.TextColor(s.Palette.TextMuted))
				if !professionalCreationSafeSupported {
					ui.Text(tr("Safe initial file creation is unavailable on this platform; ordinary repository creation remains available.")).Style(smallText(1), s.TextColor(s.Palette.Danger))
				}
				ui.Field(tr("Name"), func() {
					input := textInput(home.newName).Placeholder(tr("Optional display name"))
					recordedField(input.Element).Label(tr("Name")).Style(s.Width(s.Fill))
				})
				a.professionalDisabledField("Description", "Not available in this version",
					"Repository descriptions are not written during local creation yet.")
				ui.Field(tr("Group"), func() {
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						input := textInput(home.newGroup).Placeholder(tr("Optional group"))
						recordedField(input.Element).Label(tr("Group")).Style(s.Width(240))
						button := navButton(tr("Choose group"))
						button.PopoverMenuButton(safeEvent(func(m *ui.Menu) {
							for _, name := range a.professionalCustomGroups() {
								m.Item(name).OnClick(handler(func() { home.newGroup.Set(name) }))
							}
							m.Item(tr("No group")).OnClick(handler(func() { home.newGroup.Set("") }))
						}))
						keepStopArrows(button)
					})
				})
				a.professionalDisabledField("Game engine", "Not available in this version",
					"Game engine presets are not available in ugitgo yet.")
				ui.Checkbox(ui.NewSignal(false), tr("Initialize Git LFS")).
					Disabled(true).Tooltip(tr("Git LFS setup during repository creation is not available yet."))
				ui.Field(tr("Git Ignore"), func() {
					choice := bindFunc(func() string {
						if home.newIgnore.Get() == "" {
							return tr("None")
						}
						return home.newIgnore.Get()
					}, func(value string) {
						if value == tr("None") {
							value = ""
						}
						home.newIgnore.Set(value)
					})
					recordedButton(selectField(choice, []string{tr("None"), "Go", "Node", "Python", "macOS"})).Label(tr("Git Ignore")).Style(s.Width(240))
				})
				a.professionalDisabledField("License", "None",
					"License files are not written during local creation yet.")
				ui.Field(tr("Local repository path"), func() {
					input := textInput(bindFunc(home.newPath.Get, func(value string) {
						home.newPath.Set(value)
						home.newError.Set("")
					}))
					input.Placeholder(tr("~/Projects/new-repository"))
					input.OnSubmit(handler(func() { a.startProfessionalNewRepository(home) }))
					recordedField(input.Element).Label(tr("Local repository path")).Style(s.Width(s.Fill))
				}).Error(live(home.newError.Get))
				recordedInput(ui.Checkbox(home.newReadme, tr("Initialize README")))
				recordedInput(ui.Checkbox(home.newInit, tr("Initialize in selected path")).
					Tooltip(tr("When unchecked, open the folder without initializing Git.")))
				ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
					navButton(tr("Cancel")).OnClick(handler(func() { a.closeProfessionalManager(home) }))
					navPrimaryButton(tr("Create repository")).
						Tooltip(tr("Create and open the local repository")).
						OnClick(handler(func() { a.startProfessionalNewRepository(home) }))
				})
			})
		})
	})
}

func (a *app) professionalDisabledField(label, value, tooltip string) {
	ui.Field(tr(label), func() {
		input := textInput(ui.NewSignal(tr(value))).Disabled(true)
		recordedField(input).Label(tr(label)).Tooltip(tr(tooltip)).Style(s.Width(s.Fill))
	})
}

// browseProfessionalOpen fills the form; confirming it remains the only open action.
func (a *app) browseProfessionalOpen(home *professionalHomeState) {
	generation := a.generation
	home.openBrowseSeq++
	sequence, originalPath, originalType := home.openBrowseSeq, a.path, home.openType.Peek()
	defaultPath := originalPath
	if _, remote := canonicalRemoteReference(defaultPath); remote {
		defaultPath = ""
	}
	options := mygo.OpenDialogOptions{Parent: a.window, Title: tr("Open Git Repository"), DefaultPath: defaultPath, ButtonLabel: tr("Open"), Directory: true}
	go func() {
		defer a.recoverBackground()
		paths, err := chooseRepositoryFolder(options)
		a.update(func() {
			if generation != a.generation || sequence != home.openBrowseSeq || a.path != originalPath || home.openType.Peek() != originalType ||
				!home.managerOpen.Peek() || home.managerSection.Peek() != professionalManagerOpen || home.openView.Peek() != professionalOpenPath {
				return
			}
			if err != nil {
				home.openError.Set(safeError(err))
				return
			}
			if len(paths) > 0 {
				a.path = paths[0]
			}
		})
	}()
}
