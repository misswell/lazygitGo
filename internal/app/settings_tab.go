package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/FleetingEcho/lazygitGo/internal/workspace"
)

const (
	settingsTabCategoryAccount = iota
	settingsTabCategoryGit
	settingsTabCategorySSH
	settingsTabCategoryAppearance
	settingsTabCategoryTools
	settingsTabCategoryCommitTemplates
	settingsTabCategoryKeyboard
	settingsTabCategoryAdvanced
	settingsTabCategoryCount
)

const (
	settingsTabRailWidth         float32 = 190
	settingsTabOptionWidth       float32 = 150
	settingsTabOptionHeight      float32 = 37
	settingsTabOptionGap         float32 = 7
	settingsTabOptionStep        float32 = settingsTabOptionHeight + settingsTabOptionGap
	settingsTabContentGap        float32 = 21
	settingsTabContentTopPadding float32 = 20
	settingsTabContentMaxWidth   float32 = 960
)

var settingsTabCategoryLabels = [...]string{
	"Account",
	"Git",
	"SSH",
	"Appearance",
	"Tools",
	"Commit message format",
	"Keyboard shortcuts",
	"Advanced options",
}

type settingsTabSubpage struct {
	page  int
	label string
}

var settingsTabGitPages = []settingsTabSubpage{
	{settingsPageIdentities, "Git identities"},
	{settingsPageHooks, "Hooks"},
	{settingsPageBehavior, "Behavior"},
}

var settingsTabAppearancePages = []settingsTabSubpage{
	{settingsPageAppearance, "Appearance"},
	{settingsPageLayout, "Layout & density"},
	{settingsPageTypography, "Text & fonts"},
}

var settingsTabToolPages = []settingsTabSubpage{
	{settingsPageWorkspace, "Workspace"},
	{settingsPageEditor, "Editor"},
	{settingsPageLSP, "LSP"},
	{settingsPageCommands, "Commands"},
	{settingsPageCache, "Storage & cache"},
	{settingsPageUpdates, "Updates"},
}

var settingsTabAdvancedPages = []settingsTabSubpage{
	{settingsPageAppearance, "Appearance"},
	{settingsPageLayout, "Layout & density"},
	{settingsPageTypography, "Text & fonts"},
	{settingsPageWorkspace, "Workspace"},
	{settingsPageBehavior, "Behavior"},
	{settingsPageEditor, "Editor"},
	{settingsPageLSP, "LSP"},
	{settingsPageHooks, "Hooks"},
	{settingsPageIdentities, "Git identities"},
	{settingsPageSSHProfiles, "SSH profiles"},
	{settingsPageCommands, "Commands"},
	{settingsPageCache, "Storage & cache"},
	{settingsPageUpdates, "Updates"},
}

// settingsTabState marks the shell's single Settings tab and records the tab
// to return to when the user closes it or presses Escape.
type settingsTabState struct {
	returnTab        *tab
	contextOrigin    *tab
	category         int
	pages            [settingsTabCategoryCount]int
	searchQuery      string
	keybindingFilter string
}

func newSettingsTabState() *settingsTabState {
	state := &settingsTabState{category: settingsTabCategoryAccount}
	for index := range state.pages {
		state.pages[index] = -1
	}
	state.pages[settingsTabCategoryGit] = settingsPageIdentities
	state.pages[settingsTabCategorySSH] = settingsPageSSHProfiles
	state.pages[settingsTabCategoryAppearance] = settingsPageAppearance
	state.pages[settingsTabCategoryTools] = settingsPageWorkspace
	state.pages[settingsTabCategoryAdvanced] = settingsPageEditor
	return state
}

func (state *settingsTabState) clone() *settingsTabState {
	if state == nil {
		return nil
	}
	copy := *state
	copy.returnTab = nil
	copy.contextOrigin = nil
	return &copy
}

func (t *tab) isSettings() bool {
	return t != nil && t.app != nil && t.app.settingsTab != nil
}

func settingsTabPageForCategory(category int) int {
	switch category {
	case settingsTabCategoryGit:
		return settingsPageIdentities
	case settingsTabCategorySSH:
		return settingsPageSSHProfiles
	case settingsTabCategoryAppearance:
		return settingsPageAppearance
	case settingsTabCategoryTools:
		return settingsPageWorkspace
	case settingsTabCategoryAdvanced:
		return settingsPageEditor
	}
	return -1
}

func settingsTabCategoryForPage(page int) int {
	switch page {
	case settingsPageIdentities, settingsPageHooks, settingsPageBehavior:
		return settingsTabCategoryGit
	case settingsPageSSHProfiles:
		return settingsTabCategorySSH
	case settingsPageAppearance, settingsPageLayout, settingsPageTypography:
		return settingsTabCategoryAppearance
	case settingsPageWorkspace, settingsPageEditor, settingsPageCodeEditor, settingsPageLSP,
		settingsPageCommands, settingsPageCache, settingsPageUpdates:
		return settingsTabCategoryTools
	}
	return settingsTabCategoryAdvanced
}

func settingsTabCategoryHasPage(category, page int) bool {
	switch category {
	case settingsTabCategoryGit:
		return page == settingsPageIdentities || page == settingsPageHooks || page == settingsPageBehavior
	case settingsTabCategorySSH:
		return page == settingsPageSSHProfiles
	case settingsTabCategoryAppearance:
		return page == settingsPageAppearance || page == settingsPageLayout || page == settingsPageTypography
	case settingsTabCategoryTools:
		return page == settingsPageWorkspace || page == settingsPageEditor || page == settingsPageCodeEditor ||
			page == settingsPageLSP || page == settingsPageCommands || page == settingsPageCache ||
			page == settingsPageUpdates
	case settingsTabCategoryAdvanced:
		return page >= settingsPageAppearance && page <= settingsPageIdentities
	}
	return false
}

func (a *app) syncSettingsTabCategoryForPage(page int) bool {
	if a == nil || a.settingsTab == nil || page < 0 {
		return false
	}
	category := a.settingsTab.category
	if settingsTabCategoryHasPage(category, page) {
		a.settingsTab.pages[category] = page
		return false
	}
	category = settingsTabCategoryForPage(page)
	if a.settingsTab.category == category {
		return false
	}
	a.settingsTab.category = category
	if settingsTabCategoryHasPage(category, page) {
		a.settingsTab.pages[category] = page
	}
	return true
}

func (s *shell) settingsTab() *tab {
	for _, t := range s.tabs {
		if t.isSettings() {
			return t
		}
	}
	return nil
}

// showSettingsTab shows the one Settings page: the tab that already holds it,
// or a new one. A new page remembers category and page choices across close.
func (s *shell) showSettingsTab(source *app, page int) {
	t := s.settingsTab()
	if t == nil {
		t = s.newTab("")
		state := newSettingsTabState()
		if s.settingsTabMemory != nil {
			state.category = s.settingsTabMemory.category
			state.pages = s.settingsTabMemory.pages
			state.searchQuery = s.settingsTabMemory.searchQuery
			state.keybindingFilter = s.settingsTabMemory.keybindingFilter
		}
		t.app.settingsTab = state
		t.app.settingsUI.page = state.pages[state.category]
		if t.app.settingsUI.page < 0 {
			t.app.settingsUI.page = settingsTabPageForCategory(state.category)
		}
		t.app.settingsUI.searchQuery = state.searchQuery
		t.app.keybindingFilter = state.keybindingFilter
		t.app.prepareSettingsTabUI()
		s.tabs = append(s.tabs, t)
	}
	if page >= 0 {
		t.app.selectSettingsTabPage(page)
	}
	s.activate(s.indexOf(t))
	if sourceTab := s.tabOf(source); sourceTab != nil && !sourceTab.isSettings() {
		s.bindSettingsTabSource(t, sourceTab)
	}
}

// openSettingsPage opens Settings and applies configure to the page that owns
// its UI: the classic overlay's page or the shell's Settings tab.
func (s *shell) openSettingsPage(source *app, page int, configure func(*app)) {
	if source == nil {
		return
	}
	if source.settingsTab != nil || source.settings.ClassicLayout || source.openSettingsTab == nil {
		source.openSettingsSection(page)
		if configure != nil {
			configure(source)
		}
		return
	}
	s.request(func() {
		s.showSettingsTab(source, page)
		if configure == nil {
			return
		}
		if t := s.settingsTab(); t != nil && t.app != nil {
			configure(t.app)
		}
	})
}

// bindSettingsTabSource gives the Settings page the repository context of the
// tab it was entered from. Home and utility pages clear that context instead
// of reusing a previous repository.
func (s *shell) bindSettingsTabSource(t *tab, source *tab) {
	if t == nil || !t.isSettings() {
		return
	}
	state := t.app.settingsTab
	state.returnTab = source
	state.contextOrigin = nil
	t.app.session = nil
	t.app.location = workspace.Location{}
	t.app.snapshot = repository.Snapshot{}
	t.app.path = ""
	t.app.state = stateEmpty
	if source == nil || source.isSettings() || source.isUtility() || !source.repository() {
		return
	}
	sourceApp := source.app
	if sourceApp == nil {
		return
	}
	state.contextOrigin = source
	t.app.session = sourceApp.session
	t.app.snapshot = sourceApp.snapshot
	t.app.location = sourceApp.location
	t.app.path = sourceApp.path
	t.app.state = stateEmpty
}

func (s *shell) forgetSettingsSource(removed *tab) {
	if removed == nil {
		return
	}
	for _, t := range s.tabs {
		if !t.isSettings() {
			continue
		}
		state := t.app.settingsTab
		if state.returnTab == removed {
			state.returnTab = nil
		}
		if state.contextOrigin == removed {
			s.clearSettingsContext(t.app)
		}
	}
}

func (s *shell) forgetSettingsSources(removed []*tab) {
	for _, t := range removed {
		s.forgetSettingsSource(t)
	}
}

func (s *shell) clearSettingsContext(a *app) {
	if a == nil || a.settingsTab == nil {
		return
	}
	a.settingsTab.contextOrigin = nil
	a.session = nil
	a.snapshot = repository.Snapshot{}
	a.location = workspace.Location{}
	a.path = ""
	a.state = stateEmpty
}

func (s *shell) rememberSettingsTab(t *tab) {
	if t == nil || !t.isSettings() {
		return
	}
	t.app.syncSettingsTabCategoryForPage(t.app.settingsUI.page)
	memory := t.app.settingsTab.clone()
	memory.searchQuery = t.app.settingsUI.searchQuery
	memory.keybindingFilter = t.app.keybindingFilter
	if t.app.settingsUI.page >= 0 {
		category := t.app.settingsTab.category
		switch category {
		case settingsTabCategoryGit, settingsTabCategoryAppearance, settingsTabCategoryTools, settingsTabCategoryAdvanced:
			memory.pages[category] = t.app.settingsUI.page
		}
	}
	s.settingsTabMemory = memory
}

// shutdownSettingsTabApp retires the Settings page without closing the
// repository session it borrowed as read context.
func (s *shell) shutdownSettingsTabApp(a *app) {
	if a == nil {
		return
	}
	a.stopEditorShortcutRecording()
	a.stopKeyRecording()
	a.cacheRepositories.close()
	a.closeSSHProfileForm()
	a.closeCustomLanguageServerForm()
	a.settingsUI.closeCustomCommandForm()
	a.settingsUI.modifiedOpen = false
	a.settingsUI.themeEditorOpen = false
	a.settingsUI.open = false
	a.stopOverview()
	a.stopWorkbench()
	a.repositoryWork.Cancel()
	a.generation++
	a.stopRepositoryWatch()
	a.session = nil
	a.snapshot = repository.Snapshot{}
	a.location = workspace.Location{}
	a.path = ""
	a.state = stateEmpty
	a.settingsTab = nil
}

func (s *shell) closeSettingsTabConfirmed(t *tab) {
	if t == nil || !t.isSettings() || s.indexOf(t) < 0 {
		return
	}
	returnTab := t.app.settingsTab.returnTab
	wasActive := s.activeTab() == t
	activeBefore := s.activeTab()
	if wasActive {
		s.pullSettings()
	}
	s.rememberSettingsTab(t)
	i := s.indexOf(t)
	s.shutdownSettingsTabApp(t.app)
	s.tabs = append(s.tabs[:i], s.tabs[i+1:]...)
	if wasActive {
		next := returnTab
		if next == nil || s.indexOf(next) < 0 {
			next = nil
		}
		if next == nil {
			for _, candidate := range s.tabs {
				if candidate.isHome() {
					next = candidate
					break
				}
			}
		}
		if next == nil && len(s.tabs) > 0 {
			next = s.tabs[min(i, len(s.tabs)-1)]
		}
		if next != nil {
			s.reindex(next)
			s.refreshForegroundTab()
		} else {
			home := s.newTab("")
			s.tabs = []*tab{home}
			s.active = 0
			s.pushSettings(home.app)
			s.refreshTitle()
		}
		s.invalidate()
		return
	}
	if activeBefore != nil {
		s.reindex(activeBefore)
	}
	s.invalidate()
}

// settingsTabChildOpen reports whether a child dialog or shortcut recorder
// owns Escape ahead of the Settings tab itself.
func (a *app) settingsTabChildOpen() bool {
	if a == nil {
		return false
	}
	return a.confirm != nil || a.keybindingsOpen || a.docsOpen || a.whatsNewOpen ||
		a.commandLogOpen || a.commandPromptOpen || a.patchPreviewOpen || a.stackSync.open ||
		a.performance.open || a.customPatch.open || a.courier.open ||
		a.ssh.workspaceOpen || a.ssh.hostKeyPrompt != nil || a.state == stateCloning ||
		a.diffFullscreen || a.branchFullscreen || a.lineSelectMode || a.crash != "" ||
		a.formOpen(true) || a.hookDialogOpen() || a.cacheRepositories.open ||
		a.hostingAccess.open || a.issueTrackerEdit.open || a.hostingToolPaths.open ||
		a.gitLFSPathDialog.open || a.jjPathDialog.open || a.sudo.open ||
		a.settingsUI.modifiedOpen || a.settingsUI.customCommandFormOpen ||
		a.settingsUI.customEditorFormOpen || a.settingsUI.themeEditorOpen ||
		a.lsp.customForm.Open || a.ssh.profileFormOpen || a.showCommitPattern ||
		a.identity.open || !a.keyEdit.idle()
}

// settingsTabView is the professional Settings page. It stays a normal shell
// tab over stateEmpty, with its repository context carried separately so it
// never becomes a picker, a repository, or a restore target.
func (a *app) settingsTabView(_ s.Attr) {
	if a.settingsTab == nil {
		return
	}
	ui.Watch(func() int {
		trackUI()
		return a.settingsUI.page
	}, func(page, _ int) {
		if a.syncSettingsTabCategoryForPage(page) {
			a.changed()
		}
	})
	root := ui.Column().Key("settings-tab").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
		s.Background(s.Palette.Background))
	a.overlaySettingsTabShortcuts(root)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Align(s.Start),
			s.Padding(settingsTabContentTopPadding, 0, 0, 0), s.Gap(settingsTabContentGap)).Children(func() {
			a.settingsTabRailView()
			a.settingsTabContentView()
		})
	})
}

func (a *app) overlaySettingsTabShortcuts(root ui.Element) {
	closeTab := func() {
		if !a.settingsTabChildOpen() {
			a.closeSettings()
		}
	}
	root.OverlayShortcut(0, ui.KeyEscape, handler(func() {
		if a.keyEdit.idle() {
			closeTab()
		}
	}))
	root.OverlayShortcut(ui.Cmd, ui.KeyW, handler(closeTab))
	root.OverlayShortcut(ui.Ctrl, ui.KeyW, handler(closeTab))
}

func (a *app) settingsTabRailView() {
	ui.Column().Key("settings-tab-rail").Style(s.Width(settingsTabRailWidth), s.Height(s.Fill), s.NoShrink(true),
		s.Padding(0, 20, 0, 20), s.Gap(settingsTabOptionGap), s.Align(s.Start)).Children(func() {
		for category := 0; category < settingsTabCategoryCount; category++ {
			a.settingsTabCategoryButton(category)
		}
	})
}

func (a *app) settingsTabCategoryButton(category int) {
	label := settingsTabCategoryLabels[category]
	selected := func() bool {
		trackUI()
		return a.settingsTab != nil && a.settingsTab.category == category
	}
	button := navButtonBase().Key("settings-tab-category-" + label).
		Label(tr(label)).Checked(liveBool(selected))
	button.Style(s.Width(settingsTabOptionWidth), s.Height(settingsTabOptionHeight), s.NoShrink(true),
		s.Padding(0, 16), s.Align(s.Center), s.Justify(s.Start),
		restyled(func(t *ui.Theme) s.Attr {
			if selected() {
				return s.Of(s.Radius(chromeRadius(t.Radius+2)), s.Background(onColor(t)), s.BorderColor(s.Transparent),
					s.TextColor(t.AccentText), s.Hover(s.Background(onHover(t))))
			}
			return s.Of(s.Radius(chromeRadius(t.Radius+2)), s.Background(s.Transparent), s.BorderColor(s.Transparent),
				s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)))
		}))
	button.OnClick(handler(func() { a.selectSettingsTabCategory(category) }))
	button.Children(func() {
		ui.Text(tr(label)).Style(s.Grow(1), s.SingleLine(true))
	})
}

func (a *app) selectSettingsTabCategory(category int) {
	if a.settingsTab == nil || category < 0 || category >= settingsTabCategoryCount {
		return
	}
	a.stopEditorShortcutRecording()
	a.stopKeyRecording()
	a.settingsUI.revealShortcuts = false
	seekSetting("")
	a.settingsUI.searchQuery = ""
	a.settingsTab.category = category
	page := a.settingsTab.pages[category]
	if page < 0 {
		page = settingsTabPageForCategory(category)
	}
	a.settingsUI.page = page
	if page >= 0 {
		if page == settingsPageHooks {
			a.hooksRun.git.loaded = false
			a.refreshGitHooks()
		}
	}
}

func (a *app) selectSettingsTabPage(page int) {
	if a.settingsTab == nil {
		return
	}
	if page != a.settingsUI.page {
		a.stopEditorShortcutRecording()
	}
	a.settingsUI.revealShortcuts = false
	seekSetting("")
	a.settingsUI.searchQuery = ""
	a.settingsUI.page = page
	category := a.settingsTab.category
	if category < 0 || category >= settingsTabCategoryCount || !settingsTabCategoryHasPage(category, page) {
		category = settingsTabCategoryForPage(page)
		a.settingsTab.category = category
	}
	a.settingsTab.pages[category] = page
	if page == settingsPageHooks {
		a.hooksRun.git.loaded = false
		a.refreshGitHooks()
	}
}

func (a *app) settingsTabContentView() {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MaxWidth(settingsTabContentMaxWidth), s.MinWidth(0),
		s.MinHeight(0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			a.settingsTabSearchInput()
			ui.Spacer()
			iconButton("Reset to defaults", "Restore every setting", revertIcon,
				a.languageServerLifecycleBusy, a.confirmResetSettingsToDefaults).
				Style(s.Width(settingsControlHeight), s.Height(settingsControlHeight))
			navPrimaryButton(tr("Done")).OnClick(handler(a.closeSettings))
			iconButton("Close settings", "Escape", closeIcon, nil, a.closeSettings).
				Style(s.Width(settingsControlHeight), s.Height(settingsControlHeight))
		})
		ui.Divider()
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 0, 16, 0), s.Gap(12)).Children(func() {
				ui.DynamicOn(live(func() bool { return strings.TrimSpace(a.settingsUI.searchQuery) != "" }), func(searching bool) {
					if searching {
						a.settingsTabSearchResults()
						return
					}
					ui.DynamicOn(live(func() int { return a.settingsTab.category }), func(category int) {
						a.settingsTabCategoryPage(category)
					})
				})
			})
		})
	})
}

// settingsTabSearchInput keeps the search field at the start of the content
// column while leaving the classic settings overlay header unchanged.
func (a *app) settingsTabSearchInput() {
	ui.Row().Style(s.Width(400), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
		field := searchField(bind(&a.settingsUI.searchQuery)).Placeholder(tr("Find an option by name or description"))
		a.settingsUI.searchInput = recordedField(field.Element).Label(tr("Search settings")).Style(s.Grow(1), s.MinWidth(0), s.Height(settingsControlHeight))
		chip := compactTextButton(navButton(tr("Modified"))).Label(tr("Modified settings")).
			Tooltip(tr("List the settings that differ from the defaults")).
			OnClick(handler(func() { a.settingsUI.modifiedOpen = true }))
		chip.Style(s.NoShrink(true), s.Height(settingsControlHeight), s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	})
}

func (a *app) settingsTabCategoryPage(category int) {
	switch category {
	case settingsTabCategoryAccount:
		a.settingsTabAccountPage()
	case settingsTabCategoryGit:
		a.settingsTabLinkedPage(settingsTabGitPages)
	case settingsTabCategorySSH:
		a.settingsTabSSHPage()
	case settingsTabCategoryAppearance:
		a.settingsTabLinkedPage(settingsTabAppearancePages)
	case settingsTabCategoryTools:
		a.settingsTabLinkedPage(settingsTabToolPages)
	case settingsTabCategoryCommitTemplates:
		a.settingsTabCommitTemplatesPage()
	case settingsTabCategoryKeyboard:
		a.settingsTabKeyboardPage()
	case settingsTabCategoryAdvanced:
		a.settingsTabLinkedPage(settingsTabAdvancedPages)
	default:
		a.settingsTabAccountPage()
	}
}

func (a *app) settingsTabSearchResults() {
	ui.DynamicOn(live(func() string { return strings.TrimSpace(a.settingsUI.searchQuery) }), func(query string) {
		matches := settingsSearchMatchesChanged(query, a.jjMode(), nil)
		if len(matches) == 0 {
			listSearchEmpty(tr("No settings match your search"))
			return
		}
		settingsOptionList(matches, func(option settingsSearchOption) {
			if a.settingsTab != nil {
				category := settingsTabCategoryForPage(option.page)
				a.settingsTab.category = category
				if category == settingsTabCategoryGit || category == settingsTabCategoryAppearance ||
					category == settingsTabCategoryTools || category == settingsTabCategoryAdvanced {
					a.settingsTab.pages[category] = option.page
				}
			}
			a.chooseSettingsSearchResult(option)
		})
	})
}

func (a *app) settingsTabLinkedPage(items []settingsTabSubpage) {
	ui.DynamicOn(live(func() int { return a.settingsUI.page }), func(page int) {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Padding(0, 0, 8, 0)).Children(func() {
				for _, item := range items {
					page := item.page
					button := settingsOptionButton(tr(item.label), func() bool {
						trackUI()
						return a.settingsUI.page == page
					})
					button.Style(s.Height(32), s.Padding(0, 12), s.NoShrink(true))
					button.OnClick(handler(func() { a.selectSettingsTabPage(page) }))
				}
			})
			ui.Divider()
			a.settingsPage(page)
		})
	})
}

func (a *app) settingsTabAccountPage() {
	settingsSection(func() {
		settingsGroup(settingsIcon, "Account", "Git hosting settings", func() {
			iconTextButton("Add Git host", "Add a Git host", plusIcon, false, a.openHostingAccess)
		})
		ui.DynamicOn(live(func() string {
			var key strings.Builder
			for _, account := range a.settings.HostingAccounts {
				fmt.Fprint(&key, account.ID, "\x00", account.Name, "\x00", account.Provider, "\x00",
					account.URL, "\x00", account.Project, "\x00")
			}
			return key.String()
		}), func(string) {
			accounts := a.settings.HostingAccounts
			if len(accounts) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(7), s.Padding(24), s.Align(s.Center),
					s.Background(s.Palette.Surface.Alpha(0.55)), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.BorderStyle(s.Dashed), themed(func(t *ui.Theme) s.Attr {
						return s.Radius(chromeRadius(t.Radius + 5))
					})).Children(func() {
					ui.Icon(settingsIcon).Style(s.FontSize(24), s.TextColor(s.Palette.Accent))
					ui.Text(tr("No Git hosts yet")).Style(s.FontWeight(s.Bold))
					ui.Text(tr("Add a GitHub or GitLab host and keep its token in the system keychain.")).
						Style(s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
				})
				return
			}
			providers := []string{
				hostingProviderGitHub, hostingProviderGitLab, hostingProviderBitbucket,
				hostingProviderGitea, hostingProviderGerrit,
			}
			for _, provider := range providers {
				var found []hostingAccount
				for _, account := range accounts {
					if strings.EqualFold(account.Provider, provider) {
						found = append(found, account)
					}
				}
				if len(found) == 0 {
					continue
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Icon(hostingProviderIcon(hostingProviderName(provider))).
							Style(s.FontSize(16), s.TextColor(s.Palette.Accent), s.NoShrink(true))
						ui.Text(hostingProviderName(provider)).Style(s.FontWeight(s.Bold))
					})
					for _, account := range found {
						account := account
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10), s.Padding(11, 12),
							settingsCard(0.55, 3)).Children(func() {
							settingsBadge(hostingProviderIcon(hostingProviderName(account.Provider)), 34, 17, 2, 0.12)
							ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
								summary := hostingProviderName(account.Provider) + " · " + hostingHostname(account.URL)
								if project := strings.TrimSpace(account.Project); project != "" {
									summary += " · " + project
								}
								ui.Text(account.Name).Style(s.FontWeight(s.Bold), s.SingleLine(true))
								ui.Text(summary).Tooltip(summary).
									Style(s.TextColor(s.Palette.TextMuted), smallText(2), s.SingleLine(true), s.MinWidth(0))
							})
							navButton(tr("Git hosting settings")).
								Label(tr("Git hosting settings") + " · " + account.Name).
								OnClick(handler(a.openHostingAccess))
						})
					}
				})
			}
		})
	})
}

func (a *app) settingsTabSSHPage() {
	a.settingsTabLinkedPage([]settingsTabSubpage{{settingsPageSSHProfiles, "SSH profiles"}})
}

func (a *app) settingsTabCommitTemplatesPage() {
	settingsSection(func() {
		settingsGroup(commitIcon, "Commit message format",
			"Warn when a summary does not match this repository's pattern. It never blocks a commit.")
		ui.DynamicOn(live(func() string { return a.remoteWebRepositoryKey() }), func(repositoryKey string) {
			if repositoryKey == "" {
				settingsNote(tr("Open a Git repository to begin"), 1)
			} else {
				settingRow("Repository", "", func() {
					ui.Text(repositoryKey).Tooltip(repositoryKey).
						Style(s.TextColor(s.Palette.TextMuted), smallText(1), s.SingleLine(true), s.Ellipsis("…"))
				})
				settingsSwitch("Commit format check",
					"Warn when a summary does not match this repository's pattern. It never blocks a commit.",
					bindFunc(
						func() bool { return strings.TrimSpace(a.commitPattern()) != "" },
						func(on bool) {
							if a.remoteWebRepositoryKey() == "" {
								return
							}
							if on {
								a.setCommitPattern(conventionalCommitPattern)
							} else {
								a.setCommitPattern("")
							}
						}))
				settingRow("Pattern", "Warn when a summary does not match this repository's pattern. It never blocks a commit.", func() {
					ui.Text(live(func() string {
						if pattern := strings.TrimSpace(a.commitPattern()); pattern != "" {
							return pattern
						}
						return tr("Not set")
					})).Style(s.TextColor(s.Palette.TextMuted), smallText(1), s.SingleLine(true), s.Ellipsis("…"),
						s.Grow(1), s.MinWidth(0))
					iconTextButton("Commit format check", "Check summaries against this repository's own pattern",
						filterIcon, false, a.openCommitPattern)
				})
			}
		})
		ui.Divider()
		settingRow("Language of commit types", "The language the type is written in. Release tools and commit checks often read only the English ones.", func() {
			labels := make([]string, 0, len(i18n.Choices))
			for _, choice := range i18n.Choices {
				labels = append(labels, choice.Name)
			}
			choice := bindFunc(func() string {
				current := a.commitTypeLanguage()
				for _, item := range i18n.Choices {
					if item.Code == current {
						return item.Name
					}
				}
				return ""
			}, func(name string) {
				for _, item := range i18n.Choices {
					if item.Name == name {
						a.settings.CommitTypeLanguage = item.Code
						a.settingsChanged()
						return
					}
				}
			})
			recordedInput(selectField(choice, labels)).Label(tr("Language of commit types")).
				Style(s.Width(220), s.Height(settingsControlHeight))
		})
	})
}

func (a *app) settingsTabKeyboardPage() {
	settingsSection(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Icon(keyboardIcon).Style(s.FontSize(20), s.TextColor(s.Palette.Accent))
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(tr("Keyboard shortcuts")).Style(s.FontSize(17), s.FontWeight(s.Bold))
				settingsNote(tr("Every action has a key. Type below to find the one you want."), 1)
			})
			a.keyEditToggle()
		})
		a.keybindingsFilterField()
		ui.Divider()
		ui.ScrollView().Style(s.Height(460), s.MaxHeight(s.Percent(62)), s.MinHeight(180), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(2, 6, 8, 2)).Children(a.keybindingsBody)
		})
		ui.Divider()
		a.hotkeysSwitch()
		ui.Show(live(func() bool { return a.keyEdit.editing }),
			func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					navButton("").Style(s.Gap(6)).Label(tr("Restore all defaults")).
						Tooltip(tr("Remove every customized key and use the defaults again")).
						Disabled(live(func() bool { return len(a.settings.KeyBindings) == 0 })).
						OnClick(handler(a.restoreCommandKeys)).Children(func() {
						ui.Icon(revertIcon).Style(s.FontSize(14))
						ui.Text(tr("Restore defaults"))
					})
				})
			})
	})
}

// prepareSettingsTabUI initializes the same transient controls as the modal
// Settings page while the tab keeps its own rendering path.
func (a *app) prepareSettingsTabUI() {
	a.settingsUI.open = true
	a.loadGoLanguageServerDraft()
	a.settingsUI.conflictActionStyleChoice = conflictActionStyleChoice(a.settings.ConflictActionStyle)
	a.settingsUI.hunkWordingChoice = hunkWordingChoice(a.settings.HunkButtonWording)
	a.settingsUI.autoFetchChoice = a.settings.AutoFetchInterval
	if backgroundFetchCustomInterval(a.settingsUI.autoFetchChoice) {
		a.settingsUI.autoFetchChoice = backgroundFetchCustomChoice
	}
}
