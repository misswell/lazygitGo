package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// effectiveCommitTemplate resolves only this repository's override. An empty
// override is absent and falls back to the personal template.
func (settings appSettings) effectiveCommitTemplate(repository string) string {
	if !settings.CommitTemplatesEnabled {
		return ""
	}
	if repository != "" {
		if text := settings.RepositoryCommitTemplates[hostingBindingKey(repository)]; strings.TrimSpace(text) != "" {
			return text
		}
	}
	return settings.PersonalCommitTemplate
}

func (a *app) professionalCommitTemplateSettings() {
	settingsGroup(commitIcon, "Commit templates", "Repository templates take precedence over the personal template.")
	settingsSwitch("Use commit templates", "Initialize a new empty commit message from the applicable template.",
		bindFunc(func() bool { return a.settings.CommitTemplatesEnabled }, func(enabled bool) {
			a.settings.CommitTemplatesEnabled = enabled
			a.settingsChanged()
		}))
	a.professionalCommitTemplateEditor("Personal template", "", a.settings.PersonalCommitTemplate)
	ui.DynamicOn(live(func() string { return a.remoteWebRepositoryKey() }), func(root string) {
		if root == "" {
			settingsNote(tr("Open a Git repository to edit its template."), 1)
			return
		}
		a.professionalCommitTemplateEditor("Repository template", root, a.settings.RepositoryCommitTemplates[hostingBindingKey(root)])
	})
	ui.Divider()
}

func (a *app) professionalCommitTemplateEditor(label, root, initial string) {
	draft := ui.NewSignal(initial)
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(tr(label)).Style(s.FontWeight(s.Bold))
		field := textArea(draft)
		recordedField(field.Element).Label(tr(label)).Style(s.Width(s.Fill), s.MinHeight(100), s.MaxHeight(180))
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			navButton(tr("Save")).Label(tr("Save") + " · " + tr(label)).OnClick(handler(func() {
				value := draft.Peek()
				if root == "" {
					a.settings.PersonalCommitTemplate = value
				} else {
					copied := make(map[string]string, len(a.settings.RepositoryCommitTemplates)+1)
					for key, text := range a.settings.RepositoryCommitTemplates {
						copied[key] = text
					}
					key := hostingBindingKey(root)
					if strings.TrimSpace(value) == "" {
						delete(copied, key)
					} else {
						copied[key] = value
					}
					a.settings.RepositoryCommitTemplates = copied
				}
				initial = value
				a.settingsChanged()
			}))
			navButton(tr("Cancel")).Label(tr("Cancel") + " · " + tr(label)).OnClick(handler(func() { draft.Set(initial) }))
		})
	})
}
