package app

import "strings"

// commitTemplateDraftSource is transient and belongs to one app, never shared
// settings. initialized prevents a cleared draft from being repopulated.
type commitTemplateSavedDraft struct {
	summary, body, head string
	initialized         bool
}

type commitTemplateDraftSource struct {
	saved       map[string]commitTemplateSavedDraft
	repository  string
	head        string
	summary     string
	body        string
	pristine    bool
	initialized bool
}

// discardUntouchedCommitTemplate never removes text after an edit, even if the
// user subsequently typed the original template again.
func (a *app) discardUntouchedCommitTemplate() bool {
	source := &a.templateDraft
	if !source.pristine {
		return false
	}
	source.pristine = false
	if a.commitSummary != source.summary || a.commitBody != source.body {
		return false
	}
	a.commitSummary, a.commitBody = "", ""
	return true
}

// syncCommitTemplateDraft runs as the normal Git commit box is created or
// refreshed. It never starts a repository operation or changes Git config.
func (a *app) syncCommitTemplateDraft() bool {
	source := &a.templateDraft
	root := a.snapshot.Root
	if root == "" {
		root = a.path
	}
	root = hostingBindingKey(root)
	changed := false
	if source.repository != root {
		saved := source.saved
		if source.repository != "" {
			if !a.discardUntouchedCommitTemplate() {
				if saved == nil {
					saved = make(map[string]commitTemplateSavedDraft)
				}
				saved[source.repository] = commitTemplateSavedDraft{
					summary: a.commitSummary, body: a.commitBody,
					head: source.head, initialized: source.initialized,
				}
			}
			a.commitSummary, a.commitBody = "", ""
			changed = true
		}
		*source = commitTemplateDraftSource{repository: root, saved: saved}
		if prior, ok := saved[root]; ok && root != "" {
			a.commitSummary, a.commitBody = prior.summary, prior.body
			source.head, source.initialized = prior.head, prior.initialized
			changed = true
		}
	}
	if !a.settings.CommitTemplatesEnabled && a.discardUntouchedCommitTemplate() {
		changed = true
		source.initialized = false
	}
	if (a.professionalAmend || a.commitAmend) && a.discardUntouchedCommitTemplate() {
		changed = true
		source.initialized = false
	}
	if source.pristine && (a.commitSummary != source.summary || a.commitBody != source.body) {
		source.pristine = false
	}
	if a.session == nil || root == "" || a.jjMode() || a.snapshot.Operation != "" || a.snapshot.OperationState != nil || hasConflictedFiles(a.snapshot.Files) || a.professionalAmend || a.commitAmend || a.showCommitForm {
		return changed
	}
	if source.initialized && source.head == a.snapshot.HeadHash {
		return changed
	}
	if a.commitSummary != "" || a.commitBody != "" {
		source.head, source.initialized = a.snapshot.HeadHash, true
		return changed
	}
	template := a.settings.effectiveCommitTemplate(root)
	if strings.TrimSpace(template) == "" {
		return changed
	}
	source.head, source.initialized = a.snapshot.HeadHash, true
	a.commitSummary, a.commitBody = professionalCommitDraftFields(template)
	source.summary, source.body, source.pristine = a.commitSummary, a.commitBody, true
	return true
}
