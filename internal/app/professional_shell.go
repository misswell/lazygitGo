package app

import (
	"strconv"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	professionalRailWidth          float32 = 49
	professionalAuxWidthDefault    float32 = 246
	professionalHeaderHeight       float32 = 56
	professionalHeaderWideMinWidth float32 = 1080
	professionalHeaderTinyMaxWidth float32 = 760
	professionalNavButtonHeight    float32 = 46
	professionalNavButtonMinWidth  float32 = 90
	professionalNavButtonMaxWidth  float32 = 98
	professionalStatusBarHeight    float32 = 23
	professionalRailButtonSize     float32 = 40
	professionalRailButtonGap      float32 = 8
)

const (
	professionalHeaderWide = iota
	professionalHeaderCompact
	professionalHeaderNarrow
)

type professionalAuxPanel int

const (
	professionalAuxNone professionalAuxPanel = iota
	professionalAuxBranches
	professionalAuxTags
	professionalAuxSubmodules
)

func (p professionalAuxPanel) section() (int, bool) {
	switch p {
	case professionalAuxBranches:
		return sectionBranches, true
	case professionalAuxTags:
		return sectionTags, true
	case professionalAuxSubmodules:
		return sectionSubmodules, true
	}
	return 0, false
}

type professionalShellState struct {
	auxPanel professionalAuxPanel
	auxWidth float32
}

// professionalShellActive keeps plain-folder editor and jj workspaces on the
// established shell. Normal Git repositories get the one-row repository header
// and activity rail, including when rendered by ui.NewTester(a.view, ...).
func (a *app) professionalShellActive() bool {
	if a.settings.ClassicLayout {
		return false
	}
	return a.state == stateReady && !a.editorOnlyWorkspace() && !a.jjMode()
}

func professionalHeaderDensityForWidth(width float32) int {
	switch {
	case width > 0 && width < professionalHeaderTinyMaxWidth:
		return professionalHeaderNarrow
	case width > 0 && width < professionalHeaderWideMinWidth:
		return professionalHeaderCompact
	default:
		return professionalHeaderWide
	}
}

func (a *app) professionalHeaderDensity() int {
	return professionalHeaderDensityForWidth(ui.Current().Size().Get().Width)
}

func professionalChangesNavigationLabel() string {
	if currentLanguage == defaultLanguage {
		return "Changes"
	}
	return "Changes navigation"
}

// professionalShellView is the real window path: one repository header over a
// narrow activity rail, an optional auxiliary list, the active page and the
// existing status bar. Terminal docking still wraps the whole workspace.
func (a *app) professionalShellView() {
	a.professionalHeaderView("toolbar")
	ui.Show(live(func() bool {
		return a.workspaceTab == sectionChanges && hasConflictedFiles(a.snapshot.Files)
	}), a.professionalMergeStatus)
	a.mainAreaOf(a.professionalShellWorkspaceView)
}

func (a *app) professionalShellWorkspaceView() {
	if a.syncProfessionalWorkspaceIdentity() {
		a.professional.auxPanel = professionalAuxNone
	}
	if a.workspaceTab == sectionCode && a.professionalWorkspace.active {
		a.applyProfessionalWorkspaceTreeDefault()
	}
	ui.Watch(live(func() bool {
		return a.workspaceTab == sectionCode && a.professionalWorkspace.active && !a.professionalWorkspace.treeDefaultApplied
	}), func(entering, _ bool) {
		if !entering {
			return
		}
		a.applyProfessionalWorkspaceTreeDefault()
		if a.professionalWorkspace.treeOpen {
			a.ensureProfessionalWorkspaceTreeDir("")
			a.rebuildProfessionalWorkspaceTreeRows()
		}
		redraw()
	})
	if a.professionalWorkspace.treeOpen {
		a.ensureProfessionalWorkspaceTreeDir("")
		a.rebuildProfessionalWorkspaceTreeRows()
	}
	ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
		a.professionalRailView()
		ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(live(func() int {
				if a.professionalWorkspace.treeOpen {
					return -2
				}
				return a.professionalAuxSectionForView()
			}), func(section int) {
				if section == -2 {
					ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
						a.professionalWorkspaceTreePane()
						ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(a.professionalContentView)
					})
					return
				}
				if section >= 0 {
					collapsiblePaneSplitSidebar(&a.professional.auxWidth, &a.workspacePaneCollapsed[section],
						"Expand list pane", func() { a.professionalAuxPanelView(section) }, a.professionalContentView)
					return
				}
				ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
					Children(a.professionalContentView)
			})
		})
	})
}

func (a *app) professionalContentView() {
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Align(s.Stretch)).Children(func() {
		a.contentView()
	})
}

func (a *app) professionalAuxPanelView(section int) {
	switch section {
	case sectionBranches:
		a.professionalAuxBranchesPane()
	case sectionTags:
		a.tagListPane()
	case sectionSubmodules:
		a.submoduleListPane()
	}
}

func (a *app) leaveProfessionalAuxForPage(tab int) {
	section, ok := a.professional.auxPanel.section()
	if !ok || section != tab {
		return
	}
	a.professional.auxPanel = professionalAuxNone
	a.workspacePaneCollapsed[tab] = false
}

func (a *app) professionalAuxSectionForView() int {
	section, ok := a.professional.auxPanel.section()
	if !ok || section == a.workspaceTab || !a.sectionVisible(section) {
		return -1
	}
	return section
}

func (a *app) professionalAuxShown() bool {
	return a.professionalAuxSectionForView() >= 0
}

func (a *app) toggleProfessionalAux(panel professionalAuxPanel) {
	section, ok := panel.section()
	if !ok || !a.sectionVisible(section) {
		return
	}
	a.professionalWorkspace.treeOpen = false
	a.professionalWorkspace.treeDefaultApplied = true
	if a.workspaceTab == section {
		a.professional.auxPanel = professionalAuxNone
		a.workspacePaneCollapsed[section] = !a.workspacePaneCollapsed[section]
		return
	}
	if a.professional.auxPanel == panel {
		a.professional.auxPanel = professionalAuxNone
		return
	}
	a.professional.auxPanel = panel
	if a.professional.auxWidth <= 0 {
		a.professional.auxWidth = professionalAuxWidthDefault
	}
	a.workspacePaneCollapsed[section] = false
}

func (a *app) professionalRailSelected(panel professionalAuxPanel) bool {
	section, ok := panel.section()
	return ok && (a.professional.auxPanel == panel || a.workspaceTab == section)
}

func (a *app) openProfessionalPage(section int) {
	a.openNavSection(section)
}

func (a *app) professionalRailView() {
	ui.Column().Style(s.Width(professionalRailWidth), s.Height(s.Fill), s.NoShrink(true),
		s.Align(s.Center), s.Gap(professionalRailButtonGap), s.Padding(14, 0, 8, 0),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Background(t.Background), s.BorderWidth(0, 1, 0, 0), s.BorderColor(t.Border))
		})).Children(func() {
		if a.sectionVisible(sectionCode) {
			a.professionalRailButton("Directory tree", "Toggle directory tree", folderIcon,
				func() bool { return a.professionalWorkspace.treeOpen }, nil, a.toggleParityDirectory)
		}
		if a.sectionVisible(sectionBranches) {
			label := a.sectionLabel(sectionBranches)
			a.professionalRailButton(label, label, branchesIcon,
				func() bool { return a.professionalRailSelected(professionalAuxBranches) }, nil,
				func() { a.toggleProfessionalAux(professionalAuxBranches) })
		}
		if a.sectionVisible(sectionTags) {
			label := a.sectionLabel(sectionTags)
			a.professionalRailButton(label, label, tagsIcon,
				func() bool { return a.professionalRailSelected(professionalAuxTags) }, nil,
				func() { a.toggleProfessionalAux(professionalAuxTags) })
		}
		if a.sectionVisible(sectionSubmodules) {
			label := a.sectionLabel(sectionSubmodules)
			a.professionalRailButton(label, label, submodulesIcon,
				func() bool { return a.professionalRailSelected(professionalAuxSubmodules) }, nil,
				func() { a.toggleProfessionalAux(professionalAuxSubmodules) })
		}
		searchDisabled := func() bool { return a.showFileSearch == nil && a.showCommandPalette == nil }
		a.professionalRailButton("Search files", "Search files", searchIcon, nil, searchDisabled, func() {
			if a.showFileSearch != nil {
				a.showFileSearch()
			} else if a.showCommandPalette != nil {
				a.showCommandPalette()
			}
		})
		a.professionalRailButton("Navigation configuration", "Navigation configuration", layoutIcon,
			func() bool {
				return a.settingsUI.open && a.settingsUI.page == settingsPageWorkspace
			}, nil, func() { a.openSettingsSection(settingsPageWorkspace) })
		ui.Box().Style(s.Grow(1), s.MinHeight(0))
		a.professionalRailButton("Settings", "Settings", settingsIcon,
			func() bool { return a.settingsUI.open }, nil, a.openSettings)
	})
}

func (a *app) professionalRailButton(label, tooltip string, icon *ui.SVG,
	selected, disabled func() bool, run func()) ui.Element {
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).OnClick(handler(run))
	if disabled != nil {
		button.Disabled(liveBool(disabled))
	}
	isSelected := func() bool {
		trackUI()
		return selected != nil && selected()
	}
	button.Style(s.Width(professionalRailButtonSize), s.Height(professionalRailButtonSize), s.Padding(0), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			radius := min(chromeRadius(t.Radius), 6)
			if isSelected() {
				return s.Of(s.Radius(radius), s.Background(t.Accent.Alpha(0.16)), s.BorderWidth(1),
					s.BorderColor(t.Accent.Alpha(0.4)), s.TextColor(t.Accent), s.Hover(s.Background(t.Accent.Alpha(0.24))))
			}
			return s.Of(s.Radius(radius), s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(17), s.Dynamic(func() s.Attr {
			if isSelected() {
				return s.TextColor(s.Palette.Accent)
			}
			return s.TextColor(s.Palette.TextMuted)
		}))
	})
	return button
}

func (a *app) professionalRailMenuButton(label, tooltip string, icon *ui.SVG, build func(*ui.Menu)) ui.Element {
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip))
	button.Style(s.Width(professionalRailButtonSize), s.Height(professionalRailButtonSize), s.Padding(0), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 6)), s.Background(s.Transparent), s.BorderWidth(1),
				s.BorderColor(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.PopoverMenuButton(safeEvent(build))
	keepStopArrows(button)
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(17), s.TextColor(s.Palette.TextMuted))
	})
	return button
}

type professionalHeaderMetrics struct {
	density     int
	repoWidth   float32
	navWidth    float32
	branchWidth float32
	compact     bool
	narrow      bool
}

// professionalHeaderMetricsForWidth follows the measured UGit toolbar: 300px
// for the repository block and 90-98px for the three page buttons at the
// reference width, shrinking the repository block first and folding the
// secondary actions into More once the window is compact.
func professionalHeaderMetricsForWidth(width float32) professionalHeaderMetrics {
	density := professionalHeaderDensityForWidth(width)
	switch density {
	case professionalHeaderNarrow:
		return professionalHeaderMetrics{density: density, repoWidth: 30, navWidth: 30, branchWidth: 30, compact: true, narrow: true}
	case professionalHeaderCompact:
		return professionalHeaderMetrics{density: density, repoWidth: min(float32(300), max(float32(120), width-500)), navWidth: 40, branchWidth: 30, compact: true, narrow: true}
	}
	switch {
	case width >= 1600:
		return professionalHeaderMetrics{density: density, repoWidth: 300, navWidth: 94, branchWidth: 170}
	case width >= 1280:
		return professionalHeaderMetrics{density: density, repoWidth: 230, navWidth: 94, branchWidth: 140}
	default:
		return professionalHeaderMetrics{density: density, repoWidth: 170, navWidth: 82, branchWidth: 110}
	}
}

func (a *app) professionalHeaderView(keyboardID string) {
	header := ui.Row().Style(s.Width(s.Fill), s.Height(func() float32 {
		if a.professionalHeaderDensity() != professionalHeaderWide {
			return 41
		}
		return professionalHeaderHeight
	}), s.NoShrink(true),
		s.Align(s.Center), s.Gap(4), s.Padding(0, 8, 0, 4),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Background(t.Surface), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Border))
		})).Focusable()
	a.keyboardPane(keyboardID, header).Label(tr("Repository header"))
	header.Children(func() {
		ui.DynamicOn(func() professionalHeaderMetrics {
			trackUI()
			return professionalHeaderMetricsForWidth(ui.Current().Size().Get().Width)
		}, func(m professionalHeaderMetrics) {
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.DynamicOn(func() headerCheckout {
					trackUI()
					h, _ := a.headerCheckout()
					return h
				}, func(h headerCheckout) {
					a.professionalRepositoryButton(h, m)
					if a.sectionVisible(sectionCode) {
						a.professionalNavButton("Workspace", workspaceIcon, m, nil,
							func() bool { return a.workspaceTab == sectionCode },
							func() { a.openParityWorkspace() })
					}
					if a.sectionVisible(sectionChanges) {
						a.professionalNavButton(professionalChangesNavigationLabel(), changesIcon, m,
							func() int { return len(a.snapshot.Files) },
							func() bool { return a.workspaceTab == sectionChanges },
							func() { a.openProfessionalPage(sectionChanges) })
					}
					if a.sectionVisible(sectionHistory) || a.sectionVisible(sectionGraph) {
						a.professionalNavButton("History", historyIcon, m, nil,
							func() bool { return isCommitSection(a.workspaceTab) },
							func() { a.openProfessionalPage(sectionHistory) })
					}
					a.professionalBranchButton(h, m)
				})
				a.professionalFetchButton(m)
				a.professionalPullButton(m)
				a.professionalPushButton(m)
				ui.Box().Style(s.Grow(1), s.MinWidth(0))
				if m.density == professionalHeaderCompact {
					a.professionalRightMoreButton()
				} else {
					a.professionalRightActions()
				}
			})
		})
	})
}

func (a *app) professionalNavButton(label string, icon *ui.SVG, m professionalHeaderMetrics, badge func() int,
	selected func() bool, run func()) ui.Element {
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(label)).OnClick(handler(run))
	isSelected := func() bool {
		trackUI()
		return selected != nil && selected()
	}
	showText := !m.compact && !m.narrow
	height := professionalNavButtonHeight
	if m.compact {
		height = 28
	}
	button.Style(s.Width(m.navWidth), s.Height(height), s.NoShrink(true), s.Gap(6),
		s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			radius := min(chromeRadius(t.Radius), 4)
			if isSelected() {
				return s.Of(s.Radius(radius), s.Background(t.Accent), s.BorderWidth(0), s.TextColor(t.AccentText),
					s.Hover(s.Background(t.AccentHover)))
			}
			return s.Of(s.Radius(radius), s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(t.Text),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(16), s.Dynamic(func() s.Attr {
			if isSelected() {
				return s.TextColor(s.Palette.AccentText)
			}
			return s.TextColor(s.Palette.TextMuted)
		}))
		if showText {
			ui.Text(tr(label)).Style(s.SingleLine(true), s.FontSize(13), s.Dynamic(func() s.Attr {
				if isSelected() {
					return s.TextColor(s.Palette.AccentText)
				}
				return s.TextColor(s.Palette.Text)
			}))
		}
		if badge != nil && showText {
			ui.Show(liveBool(func() bool { return badge() > 0 }), func() {
				ui.Row().Style(s.MinWidth(18), s.Height(18), s.Padding(0, 5), cornerRadius(9), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
						if isSelected() {
							return s.Background(s.Palette.AccentText.Alpha(0.22))
						}
						return s.Background(s.Palette.Accent.Alpha(0.2))
					})).Children(func() {
					ui.Text(live(func() string { return strconv.Itoa(badge()) })).Style(s.FontSize(11), s.FontWeight(s.Bold),
						s.Dynamic(func() s.Attr {
							if isSelected() {
								return s.TextColor(s.Palette.AccentText)
							}
							return s.TextColor(s.Palette.Accent)
						}))
				})
			})
		}
	})
	return button
}

func (a *app) professionalRepositoryButton(h headerCheckout, m professionalHeaderMetrics) {
	name := repoName(h.root)
	if name == "" {
		name = tr("Repository")
	}
	tip := tr("Repository actions") + "\n" + h.root
	if h.sshTarget != "" {
		tip += "\n" + h.sshTarget
	}
	button := ui.ButtonBase().Label(tr("Repository actions")).Tooltip(tip)
	height := professionalNavButtonHeight
	if m.compact {
		height = 28
	}
	button.Style(s.Width(m.repoWidth), s.Height(height), s.Gap(5), s.NoShrink(true),
		s.Align(s.Center), s.MinWidth(0), s.Padding(0, 6),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.PopoverMenuButton(safeEvent(a.professionalRepositoryMenu))
	keepStopArrows(button)
	button.Children(func() {
		if m.narrow && m.repoWidth < 80 {
			ui.Icon(folderOpenIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Accent), s.NoShrink(true))
			return
		}
		if m.compact {
			ui.Icon(folderOpenIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Accent), s.NoShrink(true))
			ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.Grow(1),
				s.MaxWidth(max(m.repoWidth-44, 24))).Tooltip(h.root)
			ui.Icon(chevronDownIcon).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			return
		}
		ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(0), s.Align(s.Start)).Children(func() {
			ui.Text(tr("Repository")).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Icon(folderOpenIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Accent), s.NoShrink(true))
				ui.Text(name).Style(s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0), s.Grow(1),
					s.MaxWidth(max(m.repoWidth-56, 40))).Tooltip(h.root)
				if h.ssh != "" {
					pillBadge(h.ssh).Style(s.SingleLine(true), s.MaxWidth(70), s.MinWidth(0),
						s.TextColor(s.Palette.Accent))
				}
				ui.Icon(chevronDownIcon).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			})
		})
	})
}

func (a *app) professionalBranchButton(h headerCheckout, m professionalHeaderMetrics) {
	name := h.branch
	if name == "" {
		name = tr("Branches")
	}
	tip := tr("Switch branch") + " · " + name
	if h.ahead != "" {
		tip += " · ↑" + h.ahead
	}
	if h.behind != "" {
		tip += " · ↓" + h.behind
	}
	button := ui.ButtonBase().Label(tr("Switch branch")).Tooltip(tip)
	height := professionalNavButtonHeight
	if m.compact {
		height = 28
	}
	button.Style(s.Width(m.branchWidth), s.Height(height), s.Gap(5), s.NoShrink(true),
		s.Align(s.Center), s.MinWidth(0), s.Padding(0, 6),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.HasPopup(ui.PopupDialog).
		Expanded(liveBool(func() bool { return a.professionalBranchSwitch.open })).
		OnClick(handler(a.openProfessionalBranchSwitch))
	keepStopArrows(button)
	button.Children(func() {
		ui.Icon(branchIcon).Style(s.FontSize(14), s.TextColor(s.Palette.Accent), s.NoShrink(true))
		if !m.narrow {
			ui.Text(name).Style(s.SingleLine(true), s.MinWidth(0), s.Grow(1),
				s.MaxWidth(max(m.branchWidth-50, 24)))
			ui.Icon(chevronDownIcon).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
	a.professionalBranchSwitchAnchor(button)
}

func (a *app) professionalRightActions() {
	a.professionalRightActionButton("Show in file manager", "Show in file manager", folderOpenIcon,
		func() bool { return a.snapshot.Root == "" || a.location.IsRemote() },
		func() { revealCodeItemInFolder(a.snapshot.Root) })
	ui.Show(liveBool(func() bool { return a.statusActionVisible("terminal") }), func() {
		a.professionalRightActionButton("Terminal", "Toggle terminal", terminalIcon, nil, a.toggleTerminalPanel)
	})
	a.professionalRightActionButton("Open branch comparison", "Compare refs", compareIcon, nil, a.openCompare)
	a.professionalRightMoreButton()
}

func (a *app) professionalRightActionButton(label, tooltip string, icon *ui.SVG, disabled func() bool, run func()) ui.Element {
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).OnClick(handler(run))
	if disabled != nil {
		button.Disabled(liveBool(disabled))
	}
	button.Style(s.Width(28), s.Height(28), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent), s.BorderWidth(0),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(15), s.Dynamic(func() s.Attr {
			if disabled != nil && disabled() {
				return s.TextColor(s.Palette.TextMuted)
			}
			return s.TextColor(s.Palette.Text)
		}))
	})
	return button
}

func (a *app) professionalRightMoreButton() ui.Element {
	button := ui.ButtonBase().Label(tr("More actions")).Tooltip(tr("More actions"))
	button.PopoverMenuButton(safeEvent(a.professionalHeaderMenu))
	keepStopArrows(button)
	button.Style(s.Width(28), s.Height(28), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent), s.BorderWidth(0),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(moreIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Text))
	})
	return button
}

// professionalToolbarButton is the shared flat face of the toolbar's remote
// actions. The caller sets the width and children, and keeps the accessible
// name even when the narrow window shows the glyph alone.
func professionalToolbarButton(label, tooltip string, height float32) ui.Element {
	if professionalHeaderDensityForWidth(ui.Untrack(ui.Current().Size().Get).Width) != professionalHeaderWide {
		height = 28
	}
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip))
	button.Style(s.Height(height), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Gap(5), s.Padding(0, 6),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	return button
}

func professionalActionWidth(m professionalHeaderMetrics, narrow, compact, wide float32) float32 {
	switch {
	case m.narrow:
		return narrow
	case m.compact:
		return compact
	default:
		return wide
	}
}

func (a *app) professionalFetchButton(m professionalHeaderMetrics) {
	ui.Show(liveBool(func() bool { return a.headerActionVisible("fetch") && a.canFetchAndTag() }), func() {
		ui.DynamicOn(live(func() [2]bool {
			missing := a.canMutateGitWorkspace() && !a.repositoryDetailsLoading && len(a.snapshot.Remotes) == 0
			return [2]bool{missing, a.fetchFailure() != ""}
		}), func(state [2]bool) {
			missing, failed := state[0], state[1]
			noRemote := func() bool { return a.actionBusy || len(a.snapshot.Remotes) == 0 }
			width := professionalActionWidth(m, 30, 70, 106)
			build := func(tooltip string, disabled func() bool, run func()) ui.Element {
				button := professionalToolbarButton("Fetch", tooltip, professionalNavButtonHeight)
				button.Style(s.Width(width))
				if disabled != nil {
					button.Disabled(liveBool(disabled))
				}
				button.OnClick(handler(run))
				button.Children(func() {
					ui.Icon(fetchIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Text), s.NoShrink(true))
					if m.narrow {
						return
					}
					if m.compact {
						ui.Text(tr("Fetch")).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(s.Palette.Text))
						return
					}
					ui.Column().Style(s.MinWidth(0), s.Gap(0), s.Align(s.Start)).Children(func() {
						ui.Text(tr("Fetch")).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(s.Palette.Text))
						ui.Text(live(func() string {
							switch {
							case missing:
								return tr("No remote")
							case failed:
								return tr("Failed")
							case a.fetching != nil:
								return tr("Fetching…")
							case a.lastFetched.IsZero():
								return tr("Not fetched")
							}
							return relativeTime(a.lastFetched)
						})).Style(s.FontSize(10), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
					})
				})
				return button
			}
			if missing {
				button := professionalToolbarButton("Check for updates", "No remote", professionalNavButtonHeight)
				button.Style(s.Width(professionalActionWidth(m, 30, 88, 134)), s.BorderWidth(0))
				button.Disabled(true)
				button.Children(func() {
					ui.Icon(fetchIcon).Style(s.FontSize(15), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					if m.narrow {
						return
					}
					ui.Text(tr("Check for updates")).Style(s.FontSize(12), s.SingleLine(true),
						s.TextColor(s.Palette.TextMuted))
				})
				return
			}
			switch {
			case failed:
				button := build("Fetch from the remotes", noRemote, a.beginFetch)
				button.Tooltip(live(func() string {
					return trf("Fetch failed: %s\nClick to try again.", fetchErrorSummary(a.fetchFailure()))
				}))
				button.Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Background(s.Palette.Danger.Alpha(0.35)), s.BorderWidth(1), s.BorderColor(s.Palette.Danger))
				}))
			default:
				button := build("Fetch from the remotes", noRemote, a.beginFetch)
				button.Tooltip(live(func() string { return noRemoteTip(a, tr("Fetch from the remotes")) }))
			}
		})
	})
}

func (a *app) professionalPullButton(m professionalHeaderMetrics) {
	ui.Show(liveBool(func() bool { return a.headerActionVisible("pull") && a.canSyncCurrentBranch() }), func() {
		ui.DynamicOn(liveBool(func() bool { return len(a.snapshot.Remotes) == 0 }), func(missingRemote bool) {
			label, tooltip := "Pull", "Pull from the upstream branch"
			if missingRemote {
				label, tooltip = "Update", "No remote"
			}
			noRemote := func() bool { return a.actionBusy || missingRemote || len(a.snapshot.Remotes) == 0 }
			ui.Show(liveBool(a.pullChecking), func() {
				button := professionalToolbarButton(label, "Checking the remote…", professionalNavButtonHeight)
				button.Style(s.Width(professionalActionWidth(m, 30, 70, 82)))
				button.Disabled(true)
				button.Children(func() { ui.Spinner().Label(tr("Checking the remote…")) })
			}, func() {
				if !m.compact && !m.narrow {
					ui.Row().Style(s.Height(professionalNavButtonHeight), s.Align(s.Center), s.NoShrink(true), s.Gap(0)).Children(func() {
						main := professionalToolbarButton(label, tooltip, professionalNavButtonHeight)
						mainWidth := float32(58)
						if missingRemote {
							mainWidth = 72
						}
						main.Style(s.Width(mainWidth))
						main.Disabled(liveBool(noRemote))
						main.OnClick(handler(a.confirmPull))
						main.Tooltip(live(func() string { return noRemoteTip(a, tr(tooltip)) }))
						main.Children(func() {
							ink := s.Palette.Text
							if missingRemote {
								ink = s.Palette.TextMuted
							}
							ui.Icon(pullIcon).Style(s.FontSize(15), s.TextColor(ink), s.NoShrink(true))
							ui.Text(tr(label)).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(ink))
						})
						options := ui.ButtonBase().Label(tr("Pull options")).Tooltip(tr("Pull options"))
						options.Style(s.Width(24), s.Height(professionalNavButtonHeight), s.Padding(0), s.NoShrink(true),
							s.Align(s.Center), s.Justify(s.Center),
							themed(func(t *ui.Theme) s.Attr {
								return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
									s.Hover(s.Background(t.SurfaceHover)))
							}))
						options.Disabled(liveBool(noRemote))
						options.PopoverMenuButton(safeEvent(func(menu *ui.Menu) {
							disabled := a.actionBusy || len(a.snapshot.Remotes) == 0
							menu.Item(tr(label)).Disabled(disabled).OnClick(handler(a.confirmPull))
							menu.Item(tr("Pull with merge")).Disabled(disabled).OnClick(handler(func() {
								a.confirmPullStrategy(repository.PullMerge)
							}))
							menu.Item(tr("Pull with rebase")).Disabled(disabled).OnClick(handler(func() {
								a.confirmPullStrategy(repository.PullRebase)
							}))
						}))
						keepStopArrows(options)
						options.Children(func() {
							ui.Icon(chevronDownIcon).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						})
					})
					return
				}
				button := professionalToolbarButton(label, tooltip, professionalNavButtonHeight)
				button.Style(s.Width(professionalActionWidth(m, 30, 70, 82)))
				button.Disabled(liveBool(noRemote))
				button.OnClick(handler(a.confirmPull))
				button.Tooltip(live(func() string { return noRemoteTip(a, tr(tooltip)) }))
				button.Children(func() {
					ink := s.Palette.Text
					if missingRemote {
						ink = s.Palette.TextMuted
					}
					ui.Icon(pullIcon).Style(s.FontSize(15), s.TextColor(ink), s.NoShrink(true))
					if m.narrow {
						return
					}
					ui.Text(tr(label)).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(ink))
				})
			})
		})
	})
}

func (a *app) professionalPushButton(m professionalHeaderMetrics) {
	ui.Show(liveBool(func() bool { return a.headerActionVisible("push") && a.canSyncCurrentBranch() }), func() {
		ui.DynamicOn(liveBool(func() bool { return len(a.snapshot.Remotes) == 0 }), func(noRemote bool) {
			label, tooltip := "Push", "Push to the remote"
			width := professionalActionWidth(m, 30, 70, 78)
			disabled := func() bool { return a.actionBusy || len(a.snapshot.Remotes) == 0 && !a.pushNeedsRemote() }
			run := a.confirmPush
			if noRemote {
				label, tooltip = "Publish repository", "Add a remote to push this repository and share it."
				width = professionalActionWidth(m, 30, 134, 140)
				disabled = func() bool { return a.actionBusy }
				run = a.openAddRemote
			}
			button := professionalToolbarButton(label, tooltip, professionalNavButtonHeight)
			button.Style(s.Width(width))
			button.Disabled(liveBool(disabled))
			button.OnClick(handler(run))
			if !noRemote {
				button.Tooltip(live(func() string {
					if a.pushNeedsRemote() {
						return tr("Add a remote to push this repository and share it.")
					}
					return noRemoteTip(a, tr("Push to the remote"))
				}))
			}
			button.Children(func() {
				ui.Icon(pushIcon).Style(s.FontSize(15), s.TextColor(s.Palette.Text), s.NoShrink(true))
				if m.narrow {
					return
				}
				ui.Text(tr(label)).Style(s.FontSize(12), s.SingleLine(true), s.TextColor(s.Palette.Text))
			})
		})
	})
}

func (a *app) professionalCanOpenEditor() bool {
	return a.snapshot.Root != "" &&
		(!a.location.IsRemote() || effectiveEditorCommand(a.settings.EditorCommand) == builtInEditorCommand)
}

func (a *app) professionalRepositoryMenu(m *ui.Menu) {
	h, _ := a.headerCheckout()
	if name := repoName(h.root); name != "" {
		m.Item(name).Checked(true).Disabled(true)
	}
	m.Separator()
	if a.openHomeTab != nil {
		m.Item(tr("Open folder")).OnClick(handler(a.openHomeTab))
	}
	shown := 0
	for _, recent := range a.recentRepositories {
		if shown >= 8 {
			break
		}
		if recent.Path == "" || recent.Path == h.root {
			continue
		}
		path := recent.Path
		label := recent.displayName()
		if label == "" {
			label = repoName(path)
		}
		m.Item(label).OnClick(handler(func() { a.openRecent(path) }))
		shown++
	}
}

func (a *app) professionalBranchMenu(m *ui.Menu) {
	h, _ := a.headerCheckout()
	if h.branch != "" {
		m.Item(h.branch).Checked(true).Disabled(true)
	}
	for _, branch := range a.snapshot.Branches {
		if branch.Head || branch.Name == "" {
			continue
		}
		branch := branch
		disabled := a.actionBusy || !a.canMutateGitWorkspace() || a.professionalBranchCheckedOutElsewhere(branch.Name)
		m.Item(branchDisplay(branch)).Disabled(disabled).OnClick(handler(func() {
			a.checkoutBranch(branch.Name)
		}))
	}
	m.Separator()
	m.Item(tr("Create branch")).Disabled(a.actionBusy || !a.canMutateGitWorkspace()).OnClick(handler(func() {
		a.openBranchForm("")
	}))
	m.Item(tr("Manage branches")).OnClick(handler(func() {
		a.toggleProfessionalAux(professionalAuxBranches)
	}))
}

func (a *app) professionalBranchCheckedOutElsewhere(name string) bool {
	if name == "" || name == a.snapshot.Branch {
		return false
	}
	worktree, ok := a.branchWorktree(name)
	return ok && !worktree.Missing
}

func (a *app) professionalMoreMenu(m *ui.Menu) {
	for _, section := range a.visibleSections() {
		section := section
		selected := a.workspaceTab == section
		if isCommitSection(section) {
			selected = isCommitSection(a.workspaceTab)
		}
		m.Item(tr(a.sectionLabel(section))).Checked(selected).OnClick(handler(func() {
			a.openProfessionalPage(section)
		}))
	}
	m.Separator()
	a.professionalAdvancedMenu(m)
}

func (a *app) professionalHeaderMenu(m *ui.Menu) {
	added := 0
	add := func(label string, disabled bool, run func()) {
		m.Item(tr(label)).Disabled(disabled).OnClick(handler(run))
		added++
	}
	if a.professionalHeaderDensity() != professionalHeaderWide {
		add("Show in file manager", a.snapshot.Root == "" || a.location.IsRemote(), func() { revealCodeItemInFolder(a.snapshot.Root) })
		if a.statusActionVisible("terminal") {
			add("Terminal", false, a.toggleTerminalPanel)
		}
		add("Open branch comparison", false, a.openCompare)
		if a.headerActionVisible("pull") && a.canSyncCurrentBranch() {
			disabled := a.actionBusy || len(a.snapshot.Remotes) == 0
			add("Pull with merge", disabled, func() { a.confirmPullStrategy(repository.PullMerge) })
			add("Pull with rebase", disabled, func() { a.confirmPullStrategy(repository.PullRebase) })
		}
	}
	if a.headerActionVisible("palette") && a.showCommandPalette != nil {
		add("Command Palette", false, a.showCommandPalette)
	}
	if a.headerActionVisible("refresh") {
		add("Refresh", a.actionBusy, a.beginRefresh)
	}
	if a.headerActionVisible("editor") && a.professionalCanOpenEditor() {
		root := a.snapshot.Root
		add("Open in editor", false, func() { a.launchEditor(root, 0) })
	}
	if a.headerActionVisible("theme") {
		m.Submenu(tr("Theme"), a.themeMenuItems)
		added++
	}
	if added > 0 {
		m.Separator()
	}
	a.professionalMoreMenu(m)
	m.Separator()
	add("Settings", false, a.openSettings)
}

func (a *app) professionalAdvancedMenu(m *ui.Menu) {
	if a.statusActionVisible("activity") {
		m.Item(tr("Activity & recovery")).OnClick(handler(a.openActivityRecovery))
	}
	if a.statusActionVisible("pull-requests") {
		m.Item(tr("Git hosting settings")).OnClick(handler(a.openHostingAccess))
	}
	if a.statusActionVisible("command-log") {
		m.Item(tr("Command log")).OnClick(handler(a.openCommandLog))
	}
	if a.statusActionVisible("keyboard-shortcuts") {
		m.Item(tr("Keyboard shortcuts")).OnClick(handler(a.openKeybindings))
	}
	if a.statusActionVisible("docs") {
		m.Item(tr("Documentation")).OnClick(handler(a.openDocs))
	}
}

// professionalStatusBackground is the 23px bottom strip: the same dark frame
// as the title bar in the UGit palette, and the theme's surface in light and
// custom themes so the bar stays readable.
func professionalStatusBackground(t *ui.Theme) s.Color {
	page := t.Resolve(s.Palette.Background)
	if t.Dark {
		return page.Mix(s.RGB(0, 0, 0), 0.42)
	}
	return t.Resolve(s.Palette.Surface)
}

// professionalConnectionLabel is the real workspace connection: a remote
// session names its SSH profile, a local repository names its first remote.
func (a *app) professionalConnectionLabel() string {
	if a.state != stateReady {
		return tr("No workspace is active")
	}
	if a.location.IsRemote() {
		label := tr("Connected") + " · " + tr("SSH")
		if a.location.ProfileID != "" {
			label += " · " + a.location.ProfileID
		}
		return label
	}
	if len(a.snapshot.Remotes) > 0 {
		return tr("Connected") + " · " + tr("Local") + " · " + a.snapshot.Remotes[0].Name
	}
	return tr("Connected") + " · " + tr("Local")
}

func (a *app) professionalStatusIcon(label, tooltip string, icon *ui.SVG, disabled func() bool, run func()) ui.Element {
	button := ui.ButtonBase().Label(tr(label)).Tooltip(tr(tooltip)).OnClick(handler(run))
	if disabled != nil {
		button.Disabled(liveBool(disabled))
	}
	button.Style(s.Width(22), s.Height(22), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		restyled(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(icon).Style(s.FontSize(14), s.TextColor(s.Palette.Text))
	})
	return button
}

func (a *app) professionalStatusTerminalButton() ui.Element {
	button := ui.ButtonBase().Label(tr("Toggle terminal")).Tooltip(tr("Terminal") + " (Ctrl+`)").
		OnClick(handler(a.toggleTerminalPanel))
	button.Style(s.Width(22), s.Height(22), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		restyled(func(t *ui.Theme) s.Attr {
			if a.terminalVisible() {
				return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(t.Accent.Alpha(0.2)),
					s.BorderWidth(1), s.BorderColor(t.Accent.Alpha(0.4)), s.Hover(s.Background(t.Accent.Alpha(0.28))))
			}
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(terminalIcon).Style(s.FontSize(14), s.Dynamic(func() s.Attr {
			if a.terminalVisible() {
				return s.TextColor(s.Palette.Accent)
			}
			return s.TextColor(s.Palette.Text)
		}))
	})
	return button
}

func (a *app) professionalStatusLogButton() ui.Element {
	button := ui.ButtonBase().Label(tr("Command log")).Tooltip(tr("Every Git command and its output (Ctrl+L)")).
		OnClick(handler(a.openCommandLog))
	button.Style(s.Height(22), s.Padding(0, 6), s.Gap(5), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		restyled(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.Children(func() {
		ui.Icon(logIcon).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
		ui.Text(tr("Command log")).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.Text))
	})
	return button
}

func (a *app) professionalStatusThemeButton() ui.Element {
	window := ui.Current()
	button := ui.ButtonBase().Label(tr("Appearance")).
		Tooltip(live(func() string { return trf("Choose a theme (currently %s)", a.settings.Theme) }))
	button.Style(s.Width(22), s.Height(22), s.Padding(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		restyled(func(t *ui.Theme) s.Attr {
			return s.Of(s.Radius(min(chromeRadius(t.Radius), 4)), s.Background(s.Transparent),
				s.Hover(s.Background(t.SurfaceHover)))
		}))
	button.PopoverMenuButton(safeEvent(a.themeMenuItems))
	keepStopArrows(button)
	button.Children(func() {
		ui.DynamicOn(func() bool { return window.Theme().Dark }, func(dark bool) {
			icon := sunIcon
			if dark {
				icon = moonIcon
			}
			ui.Icon(icon).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
		})
	})
	return button
}

// professionalStatusBar is the 23px status strip under the parity workspace:
// connection and version on the left, the real workspace path and running
// work in the middle, and the theme, storage, event log and account entries
// beside the existing status actions on the right.
func (a *app) professionalStatusBar() {
	bar := ui.Row().Style(s.Width(s.Fill), s.Height(professionalStatusBarHeight), s.NoShrink(true),
		s.Align(s.Center), s.Gap(6), s.Padding(0, 8),
		themed(func(t *ui.Theme) s.Attr {
			return s.Of(s.Background(professionalStatusBackground(t)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(t.Border))
		})).Role(ui.RoleGroup).Label(tr("Status bar")).PopoverMenu(safeEvent(a.statusBarMenu))
	bar.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(5)).Children(func() {
			dot := s.Palette.TextMuted
			if a.state == stateReady {
				dot = s.Palette.Success
			}
			ui.Box().Style(s.Width(6), s.Height(6), cornerRadius(3), s.Background(dot))
			ui.Text(live(func() string { return a.professionalConnectionLabel() })).
				Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
			ui.Text(currentAppVersion()).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
		})
		a.repositoryPathView()
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Show(liveBool(a.working), func() {
				ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Spinner().Style(s.TextColor(s.Palette.Warning)).Label(tr("Working"))
					ui.Text(tr("Working…")).Style(s.FontSize(11), s.SingleLine(true), s.TextColor(s.Palette.Warning))
				})
			})
			ui.DynamicOn(func() string { trackUI(); return a.actionError }, func(message string) {
				if message == "" {
					return
				}
				line := statusErrorLine(message)
				button := ui.ButtonBase().Label(tr("Command log") + ": " + line).
					OnClick(handler(func() { a.openFailedCommand(a.actionFailure) }))
				button.Style(s.Height(20), s.Padding(0, 4), s.MinWidth(0), s.Shrink(1), s.Align(s.Center),
					restyled(func(t *ui.Theme) s.Attr {
						return s.Of(cornerRadius(3), s.Background(s.Transparent), s.Hover(s.Background(t.SurfaceHover)))
					}))
				richTooltip(button, richTip{Title: tr("Command log"), Body: shorten(message, 400)})
				button.Children(func() {
					ui.Text(line).Style(s.FontSize(11), s.TextColor(s.Palette.Danger), s.SingleLine(true), s.MinWidth(0),
						s.Shrink(1), s.MaxWidth(520))
				})
			})
		})
		buttons := ui.Row().Style(s.NoShrink(true), s.Justify(s.End), s.Align(s.Center), s.Gap(2)).Focusable()
		a.keyboardPane("status", buttons).Children(func() {
			shown := func(when func() bool, button func()) { ui.Show(liveBool(when), button) }
			action := func(id string) func() bool {
				return func() bool { return a.statusActionVisible(id) }
			}
			repositoryAction := func(id string) func() bool {
				return func() bool {
					return a.state == stateReady && !a.editorOnlyWorkspace() && a.statusActionVisible(id)
				}
			}
			a.resourceUsageView()
			shown(func() bool { return a.statusActionVisible("problems") && a.codeProblemsShown() }, a.codeProblemsButton)
			shown(func() bool {
				return a.statusActionVisible("language-servers") && a.workspaceTab == sectionCode && a.activeCodeDocument() != nil
			}, a.codeLanguageServersButton)
			shown(a.codeLanguageModeShown, a.codeLanguageModeButton)
			shown(func() bool { return a.state == stateReady && a.statusActionVisible("terminal") },
				func() { a.professionalStatusTerminalButton() })
			shown(repositoryAction("activity"), func() {
				a.professionalStatusIcon("Activity & recovery", "Review repository operations and safely restore supported actions",
					softResetIcon, nil, a.openActivityRecovery)
			})
			shown(repositoryAction("pull-requests"), func() {
				a.professionalStatusIcon("Git hosting settings", "Create, edit and load named Git hosting settings",
					gitIcon, nil, a.openHostingAccess)
			})
			shown(action("keyboard-shortcuts"), func() {
				a.professionalStatusIcon("Keyboard shortcuts", "Keyboard shortcuts (F1)", keyboardIcon, nil, a.openKeybindings)
			})
			shown(action("docs"), func() {
				a.professionalStatusIcon("Documentation", "Documentation: features and how to use them", compassIcon, nil, a.openDocs)
			})
			shown(repositoryAction("command-log"), func() { a.professionalStatusLogButton() })
			a.professionalStatusThemeButton()
			a.professionalStatusIcon("Storage & cache", "Open storage and cache settings", diskIcon, nil, func() {
				a.openSettingsSection(settingsPageCache)
			})
		})
	})
}
