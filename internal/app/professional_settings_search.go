package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type professionalSettingsSearchOption struct {
	option    settingsSearchOption
	category  int
	pageTitle string
}

func professionalSettingsSearchOptions() []professionalSettingsSearchOption {
	options := make([]professionalSettingsSearchOption, 0, len(settingsSearchCatalog)+5)
	for _, option := range settingsSearchCatalog {
		category := settingsTabCategoryForPage(option.page)
		page := option.page
		pageTitle := settingsPageTitle(option.page)
		switch option.label {
		case "Enable keyboard shortcuts":
			category = settingsTabCategoryKeyboard
			page = professionalSettingsPageKeyboard
			pageTitle = "Keyboard shortcuts"
		case "Language", "Conflict and hunk buttons", "Show the line ending in the Editor",
			"Review commits and files before pushing", "Editor command", "Presets", "Add editor",
			"Whitespace", "Show whitespace markers", "Git LFS", "Containers", "Safety journal":
			category = settingsTabCategoryAdvanced
		}
		option.page = page
		options = append(options, professionalSettingsSearchOption{
			option:    option,
			category:  category,
			pageTitle: pageTitle,
		})
	}
	options = append(options,
		professionalSettingsSearchOption{
			option:   settingsSearchOption{page: professionalSettingsPageFileTools, label: "Diff and merge tools", hint: "File extension"},
			category: settingsTabCategoryTools, pageTitle: "Tools",
		},
		professionalSettingsSearchOption{
			option:   settingsSearchOption{page: professionalSettingsPageCommitTemplates, label: "Use commit templates", hint: "Initialize a new empty commit message from the applicable template."},
			category: settingsTabCategoryCommitTemplates, pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option:   settingsSearchOption{page: professionalSettingsPageCommitTemplates, label: "Personal template", hint: "Repository templates take precedence over the personal template."},
			category: settingsTabCategoryCommitTemplates, pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option:   settingsSearchOption{page: professionalSettingsPageCommitTemplates, label: "Repository template", hint: "Repository templates take precedence over the personal template."},
			category: settingsTabCategoryCommitTemplates, pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option: settingsSearchOption{
				page:  professionalSettingsPageAccount,
				label: "Git hosting settings",
				hint:  "Add a Git host",
			},
			category:  settingsTabCategoryAccount,
			pageTitle: "Account",
		},
		professionalSettingsSearchOption{
			option: settingsSearchOption{
				page:  professionalSettingsPageCommitTemplates,
				label: "Commit format check",
				hint:  "Check summaries against this repository's own pattern",
			},
			category:  settingsTabCategoryCommitTemplates,
			pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option: settingsSearchOption{
				page:  professionalSettingsPageCommitTemplates,
				label: "Commit message format",
				hint:  "Warn when a summary does not match this repository's pattern. It never blocks a commit.",
			},
			category:  settingsTabCategoryCommitTemplates,
			pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option: settingsSearchOption{
				page:  professionalSettingsPageCommitTemplates,
				label: "Language of commit types",
				hint:  "The language the type is written in. Release tools and commit checks often read only the English ones.",
			},
			category:  settingsTabCategoryCommitTemplates,
			pageTitle: "Commit templates",
		},
		professionalSettingsSearchOption{
			option: settingsSearchOption{
				page:  professionalSettingsPageKeyboard,
				label: "Keyboard shortcuts",
				hint:  "Every action has a key. Type below to find the one you want.",
			},
			category:  settingsTabCategoryKeyboard,
			pageTitle: "Keyboard shortcuts",
		},
	)
	return options
}

func professionalSettingsSearchKeywords(label string) string {
	keywords := settingsSearchKeywords[label]
	switch label {
	case "Diff and merge tools":
		keywords += " external diff merge suffix extension executable arguments " + tr("Diff tools") + " " + tr("Merge tools")
	case "Git hosting settings":
		keywords += " account accounts host hosting token keychain github gitlab bitbucket gitea gerrit provider"
	case "Commit format check", "Commit message format":
		keywords += " commit pattern regex conventional"
	case "Language of commit types":
		keywords += " commit language type"
	case "Keyboard shortcuts":
		keywords += " keybindings keys keybind hotkeys shortcut shortcuts record customize"
	}
	return strings.ToLower(keywords)
}

func (a *app) professionalSettingsSearchMatches(query string) []professionalSettingsSearchOption {
	words := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(words) == 0 {
		return nil
	}
	options := professionalSettingsSearchOptions()
	matches := make([]professionalSettingsSearchOption, 0, len(options))
	jj := a.jjMode()
	for _, option := range options {
		if jj && jjHidesSetting(option.option) {
			continue
		}
		category := professionalSettingsCategoryTitle(option.category)
		haystack := strings.ToLower(strings.Join([]string{
			option.option.label, option.option.hint, option.pageTitle,
			settingsTabCategoryLabels[option.category], professionalSettingsSearchKeywords(option.option.label),
			tr(option.option.label), tr(option.option.hint), tr(option.pageTitle), category,
		}, " "))
		matched := true
		for _, word := range words {
			if !strings.Contains(haystack, word) {
				matched = false
				break
			}
		}
		if matched {
			matches = append(matches, option)
		}
	}
	return matches
}

func professionalSettingsPageGlyph(option professionalSettingsSearchOption) *ui.SVG {
	switch option.option.page {
	case professionalSettingsPageAccount, professionalSettingsPageFileTools:
		return settingsIcon
	case professionalSettingsPageCommitTemplates:
		return commitIcon
	case professionalSettingsPageKeyboard:
		return keyboardIcon
	default:
		return settingsPageGlyph(option.option.page)
	}
}

func (a *app) professionalSettingsSearchResults() {
	ui.DynamicOn(live(func() string { return strings.TrimSpace(a.settingsUI.searchQuery) }), func(query string) {
		matches := a.professionalSettingsSearchMatches(query)
		if len(matches) == 0 {
			listSearchEmpty(tr("No settings match your search"))
			return
		}
		rounded := themed(func(t *ui.Theme) s.Attr { return s.Radius(t.Radius) })
		muted := s.TextColor(s.Palette.TextMuted)
		ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(2, 8, 8, 2), s.NoShrink(true)).Children(func() {
			for _, match := range matches {
				match := match
				pageTitle := tr(match.pageTitle)
				categoryTitle := professionalSettingsCategoryTitle(match.category)
				button := navButtonBase().Label(tr(match.option.label) + " — " + pageTitle).
					OnClick(handler(func() { a.chooseProfessionalSettingsSearchResult(match) }))
				button.Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(12), s.Padding(10, 12),
					s.NoShrink(true), rounded, s.Hover(s.Background(s.Palette.SurfaceHover)))
				if match.option.hint != "" {
					button.Tooltip(tr(match.option.hint))
				}
				button.Children(func() {
					ui.Box().Style(s.Width(30), s.Height(30), s.Align(s.Center), s.Justify(s.Center),
						rounded, s.Background(s.Palette.Accent.Alpha(0.1))).Children(func() {
						ui.Icon(professionalSettingsPageGlyph(match)).Style(s.FontSize(15), s.TextColor(s.Palette.Accent))
					})
					ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(tr(match.option.label)).Style(s.FontWeight(s.Bold), s.SingleLine(true))
						if match.option.hint != "" {
							ui.Text(tr(match.option.hint)).Style(muted, smallText(1), s.SingleLine(true), s.Ellipsis("…"))
						}
					})
					ui.Column().Style(s.NoShrink(true), s.Align(s.End), s.Gap(1)).Children(func() {
						ui.Text(categoryTitle).Style(s.TextColor(s.Palette.Accent), smallText(2), s.SingleLine(true))
						ui.Text(pageTitle).Style(muted, smallText(1), s.SingleLine(true))
					})
					ui.Icon(chevronRightIcon).Style(s.FontSize(14), muted)
				})
			}
		})
	})
}

func (a *app) chooseProfessionalSettingsSearchResult(option professionalSettingsSearchOption) {
	a.stopEditorShortcutRecording()
	a.stopKeyRecording()
	if a.settingsTab != nil {
		a.settingsTab.category = option.category
	}
	a.selectSettingsTabPage(option.option.page)
	if option.option.page == settingsPageTypography {
		switch {
		case strings.HasPrefix(option.option.label, "Buffer"):
			a.typographyTabSignal().Set(typographyTabCode)
		case strings.HasPrefix(option.option.label, "Diff"):
			a.typographyTabSignal().Set(typographyTabDiff)
		default:
			a.typographyTabSignal().Set(typographyTabInterface)
		}
	}
	a.settingsUI.revealShortcuts = false
	seekSetting(option.option.label)
}
