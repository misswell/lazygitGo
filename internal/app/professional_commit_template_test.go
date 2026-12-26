package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func templateCommitApp() *app {
	a := newApp(fakeOpener{})
	a.snapshot = professionalCommitSnapshot()
	a.session = fakeSession{snapshot: a.snapshot}
	a.settings.CommitTemplatesEnabled = true
	a.settings.PersonalCommitTemplate = "personal\n\nbody"
	a.settings.RepositoryCommitTemplates = map[string]string{hostingBindingKey(a.snapshot.Root): "repository\n\ndetail"}
	return a
}

func TestCommitTemplateInteractionAndMerge(t *testing.T) {
	a := templateCommitApp()
	tt := ui.NewTester(a.professionalCommitBox, 520, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()
	if a.commitSummary != "repository" || a.commitBody != "\ndetail" {
		t.Fatalf("initial template = %q / %q", a.commitSummary, a.commitBody)
	}
	a.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, IncomingSHA: "side", MergeMessage: "Merge side\n"}
	a.seedMergeMessage()
	if a.commitSummary != "Merge side" {
		t.Fatalf("merge did not replace untouched template: %q", a.commitSummary)
	}
}

func TestCommitTemplateEditedThenRestoredSurvivesMerge(t *testing.T) {
	a := templateCommitApp()
	tt := ui.NewTester(a.professionalCommitBox, 520, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Focus("Commit message"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("edited")
	tt.Frame()
	if a.commitSummary != "edited" || a.commitBody != "" || a.templateDraft.pristine {
		t.Fatalf("edit did not replace the template: summary=%q body=%q pristine=%v", a.commitSummary, a.commitBody, a.templateDraft.pristine)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("repository\n\ndetail")
	tt.Frame()
	if a.commitSummary != "repository" || a.commitBody != "\ndetail" || a.templateDraft.pristine {
		t.Fatalf("restored input lost edit provenance: summary=%q body=%q pristine=%v", a.commitSummary, a.commitBody, a.templateDraft.pristine)
	}
	a.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, IncomingSHA: "side", MergeMessage: "Merge side\n"}
	a.seedMergeMessage()
	if a.commitSummary != "repository" || a.commitBody != "\ndetail" {
		t.Fatalf("edited message lost: %q / %q", a.commitSummary, a.commitBody)
	}
}

func TestCommitTemplateAmendAndRepositorySwitch(t *testing.T) {
	a := templateCommitApp()
	tt := ui.NewTester(a.professionalCommitBox, 520, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("Amend commit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.commitSummary != "" || !a.professionalAmend {
		t.Fatal("untouched template remains in an amend draft")
	}
	if err := tt.Click("Amend commit"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.commitSummary != "repository" {
		t.Fatal("normal draft did not restore its repository template")
	}
	a.snapshot.Root = "/work/other"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "personal" {
		t.Fatalf("repository template leaked across roots: %q", a.commitSummary)
	}
}

func TestCommitTemplatePreservesManualDraftAndOperation(t *testing.T) {
	a := templateCommitApp()
	a.commitSummary = "manually entered"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "manually entered" {
		t.Fatal("manual draft was overwritten")
	}
	a.commitSummary = ""
	a.syncCommitTemplateDraft()
	if a.commitSummary != "" {
		t.Fatal("cleared manual draft was repopulated")
	}
	a = templateCommitApp()
	a.snapshot.Operation = "rebase"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "" {
		t.Fatal("template was applied during an operation")
	}
	a.snapshot.Operation = ""
	a.commitAmend = true
	a.syncCommitTemplateDraft()
	if a.commitSummary != "" {
		t.Fatal("template was applied to amend")
	}
}

type templateJJSession struct{ fakeSession }

func (templateJJSession) JJ() bool { return true }

func TestCommitTemplateDoesNotInitializeJJOrConflict(t *testing.T) {
	a := templateCommitApp()
	a.session = templateJJSession{fakeSession{snapshot: a.snapshot}}
	a.syncCommitTemplateDraft()
	if a.commitSummary != "" {
		t.Fatal("template was applied to jj")
	}
	a = templateCommitApp()
	a.snapshot.Files = append(a.snapshot.Files, repository.File{Path: "conflict", HasMergeConflicts: true})
	a.syncCommitTemplateDraft()
	if a.commitSummary != "" {
		t.Fatal("template was applied during a conflict")
	}
}

func TestCommitTemplateDirectAmendAndNoHooksDoNotUseTemplate(t *testing.T) {
	for _, begin := range []struct {
		name string
		run  func(*app)
	}{
		{"direct amend", (*app).beginAmendLastCommit},
		{"without hooks", (*app).beginCommitWithoutHooks},
	} {
		t.Run(begin.name, func(t *testing.T) {
			a := templateCommitApp()
			a.syncCommitTemplateDraft()
			begin.run(a)
			if a.commitSummary != "" || a.commitBody != "" || a.actionBusy {
				t.Fatal("unmodified template was used for a nonstandard commit")
			}
		})
	}
	a := templateCommitApp()
	a.syncCommitTemplateDraft()
	a.openCommitForm(true)
	if a.commitSummary != "" || !a.commitAmend {
		t.Fatal("amend form started with a new commit template")
	}
}

func TestCommitTemplateFormEditRestoredBeforeMerge(t *testing.T) {
	a := templateCommitApp()
	a.workspaceTab = sectionChanges
	a.syncCommitTemplateDraft()
	a.openCommitForm(false)
	tt := ui.NewTester(a.commitFormModal, 900, 640)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("Summary"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("edited")
	tt.Frame()
	if a.commitSummary != "edited" || a.commitBody != "\ndetail" || a.templateDraft.pristine {
		t.Fatalf("form edit did not replace the summary: summary=%q body=%q pristine=%v", a.commitSummary, a.commitBody, a.templateDraft.pristine)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("repository")
	tt.Frame()
	if a.commitSummary != "repository" || a.commitBody != "\ndetail" || a.templateDraft.pristine {
		t.Fatalf("form restoration lost edit provenance: summary=%q body=%q pristine=%v", a.commitSummary, a.commitBody, a.templateDraft.pristine)
	}
	a.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, IncomingSHA: "side", MergeMessage: "Merge side\n"}
	a.seedMergeMessage()
	if a.commitSummary != "repository" || a.commitBody != "\ndetail" {
		t.Fatalf("form edit was changed during merge: summary=%q body=%q", a.commitSummary, a.commitBody)
	}
}

func TestCommitTemplateKeepsManualDraftsPerRepository(t *testing.T) {
	a := templateCommitApp()
	a.syncCommitTemplateDraft()
	a.templateDraft.pristine = false
	a.commitSummary, a.commitBody = "my first draft", "first body"
	a.snapshot.Root = "/work/other"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "personal" {
		t.Fatalf("second repository draft = %q", a.commitSummary)
	}
	a.templateDraft.pristine = false
	a.commitSummary = "my second draft"
	a.snapshot.Root = "/work/project"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "my first draft" || a.commitBody != "first body" {
		t.Fatal("first repository draft was not restored")
	}
	a.snapshot.Root = "/work/other"
	a.syncCommitTemplateDraft()
	if a.commitSummary != "my second draft" {
		t.Fatal("second repository draft was not restored")
	}
}

func TestCommitTemplateOrdinaryCommitUsesNormalSession(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.settings.CommitTemplatesEnabled = true
	h.app.settings.PersonalCommitTemplate = "template summary\n\nbody"
	h.app.syncCommitTemplateDraft()
	if h.app.commitSummary != "template summary" {
		t.Fatalf("template summary = %q", h.app.commitSummary)
	}
	h.app.beginCommit()
	h.waitFor(t, "ordinary commit using template", func() bool { return calls.has("commit:template summary") && !h.app.actionBusy })
	if calls.has("commit-no-hooks:template summary") {
		t.Fatal("template bypassed the ordinary commit path")
	}
}

func TestCommitTemplateActualInputSurvivesMerge(t *testing.T) {
	a := templateCommitApp()
	tt := ui.NewTester(a.professionalCommitBox, 520, professionalCommitBoxMaxHeight)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Focus("Commit message"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("my own summary\n\nmy own details")
	tt.Frame()
	if a.commitSummary != "my own summary" || a.commitBody != "\nmy own details" || a.templateDraft.pristine {
		t.Fatalf("typed draft was not stored: summary=%q body=%q pristine=%v", a.commitSummary, a.commitBody, a.templateDraft.pristine)
	}
	a.snapshot.OperationState = &repository.OperationState{Type: repository.OperationTypeMerge, IncomingSHA: "side", MergeMessage: "Merge side\n"}
	a.seedMergeMessage()
	if a.commitSummary != "my own summary" || a.commitBody != "\nmy own details" {
		t.Fatalf("merge overwrote typed draft: summary=%q body=%q", a.commitSummary, a.commitBody)
	}
}
