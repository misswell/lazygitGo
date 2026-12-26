package app

import (
	"runtime"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func professionalMacShortcutsTest(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" || ui.Cmd == ui.Ctrl {
		t.Skip("macOS-only shortcuts")
	}
}

func TestProfessionalMacBranchShortcutsAskBeforeMutation(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, calls := menuTestAppWithCalls(t)
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyN)
	h.refresh()
	if !h.app.showBranchForm || h.app.newBranchBase != "main" {
		t.Fatalf("new branch form: open=%v base=%q", h.app.showBranchForm, h.app.newBranchBase)
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.showBranchForm {
		t.Fatal("Escape did not cancel branch creation")
	}

	for _, test := range []struct {
		key     ui.Key
		confirm string
	}{{ui.KeyM, "Merge"}, {ui.KeyE, "Rebase"}} {
		h.tester.Key(ui.Cmd|ui.Shift, test.key)
		h.refresh()
		if h.app.confirm == nil || !h.app.confirm.disabled {
			t.Fatalf("%s should first ask for an explicit branch", test.confirm)
		}
		if err := h.tester.Click("Branch"); err != nil {
			t.Fatalf("open branch picker: %v", err)
		}
		h.refresh()
		h.tester.Key(0, ui.KeyDown)
		h.tester.Key(0, ui.KeyEnter)
		h.refresh()
		if h.app.confirm == nil || !h.app.confirm.disabled {
			t.Fatalf("%s must disable choosing the current branch", test.confirm)
		}
		if err := h.tester.Click("Branch"); err != nil {
			t.Fatal(err)
		}
		h.refresh()
		h.tester.Key(0, ui.KeyDown)
		h.tester.Key(0, ui.KeyEnter)
		h.refresh()
		if h.app.confirm == nil || h.app.confirm.disabled {
			t.Fatalf("%s did not accept a different branch", test.confirm)
		}
		if err := h.tester.Click("Continue"); err != nil {
			t.Fatalf("continue to %s confirmation: %v", test.confirm, err)
		}
		h.refresh()
		if h.app.confirm == nil || h.app.confirm.confirmLabel != tr(test.confirm) {
			t.Fatalf("missing %s confirmation: %+v", test.confirm, h.app.confirm)
		}
		for _, call := range calls.all() {
			if strings.HasPrefix(call, "merge:") || strings.HasPrefix(call, "rebase:") || strings.HasPrefix(call, "checkout:") {
				t.Fatalf("shortcut mutated the repository: %q", call)
			}
		}
		h.tester.Key(0, ui.KeyEscape)
		h.refresh()
	}
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyH)
	h.refresh()
	if h.app.branchManager == nil || h.app.professionalAuxSectionForView() == sectionBranches {
		t.Fatal("branch management must open independently of the drawer")
	}
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Manage branches"); !ok {
		t.Fatal("branch manager dialog missing")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.branchManager != nil || h.app.workspaceTab != sectionChanges {
		t.Fatal("Escape did not return to Changes")
	}
}

func TestProfessionalMacShortcutsRespectFocusAndOverrides(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, _ := menuTestAppWithCalls(t)
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("focus file list: %v", err)
	}
	h.refresh()
	var collectedMerge func()
	h.app.registerProfessionalMacParityKeys(func(mods ui.Modifiers, key ui.Key, _ shortcutDefinition, run func()) {
		if mods == ui.Cmd|ui.Shift && key == ui.KeyM {
			collectedMerge = run
		}
	})
	if collectedMerge == nil {
		t.Fatal("merge shortcut was unavailable before focusing the search")
	}
	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Search files")
	if !ok || field.Bounds.W <= 0 || field.Bounds.H <= 0 {
		t.Fatalf("changes search text field is unavailable: %+v, found=%v", field, ok)
	}
	h.tester.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	h.refresh()
	if !h.app.sectionSearch[sectionChanges].Focused() || !h.app.textFocused() {
		t.Fatal("changes search text field did not receive text focus")
	}
	h.tester.Type("one")
	h.refresh()
	if h.app.fileSearch != "one" {
		t.Fatalf("changes search did not receive text: %q", h.app.fileSearch)
	}
	// A binding collected before the focus change must also stand aside.
	collectedMerge()
	h.refresh()
	if h.app.confirm != nil || !h.app.textFocused() {
		t.Fatal("a previously collected shortcut intercepted text focus")
	}
	originalReveal := revealCodeItemInFolder
	t.Cleanup(func() { revealCodeItemInFolder = originalReveal })
	revealed := false
	revealCodeItemInFolder = func(string) { revealed = true }
	for _, key := range []ui.Key{ui.KeyN, ui.KeyM, ui.KeyE, ui.KeyH, ui.KeyF} {
		h.tester.Key(ui.Cmd|ui.Shift, key)
		h.refresh()
		if h.app.confirm != nil || h.app.showBranchForm || h.app.branchManager != nil || h.app.professionalAuxSectionForView() == sectionBranches || revealed {
			t.Fatalf("shortcut %v intercepted text focus", key)
		}
		if !h.app.textFocused() || h.app.fileSearch != "one" {
			t.Fatalf("shortcut %v changed text focus or content: %q", key, h.app.fileSearch)
		}
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if err := h.tester.Click("one.txt"); err != nil {
		t.Fatalf("leave text focus: %v", err)
	}
	h.refresh()
	if h.app.textFocused() {
		t.Fatal("file selection did not leave the search field")
	}
	h.app.settings.KeyBindings = map[string][]string{"git/Branches/Create a branch": {"Alt+N"}}
	h.refresh()
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyN)
	h.refresh()
	if h.app.showBranchForm {
		t.Fatal("alias bypassed the user's reassigned branch key")
	}
	h.app.settings.ClassicLayout = true
	h.refresh()
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyM)
	h.refresh()
	if h.app.confirm != nil {
		t.Fatal("professional merge alias changed classic layout")
	}
}

func TestProfessionalMacDiffAndFinderShortcuts(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, _ := menuTestAppWithCalls(t)
	h.settle(t)
	patch := "--- a/one.txt\n+++ b/one.txt\n@@ -1,2 +1,2 @@\n-old\n+new\n context\n@@ -20,2 +20,2 @@\n-old2\n+new2\n context2\n"
	state, err := buildDiffState(editor.DiffUnified, false, repository.File{Path: "one.txt"}, repository.Diff{Patch: patch}, repository.DiffOptions{ContextLines: 3})
	if err != nil {
		t.Fatal(err)
	}
	h.app.diffState = state
	h.app.diffLoading = false
	state.GoToHunk(0)
	h.refresh()
	h.tester.Key(ui.Cmd, ui.Key4)
	h.refresh()
	if got, _ := state.CurrentHunk(); got != 1 {
		t.Fatalf("next hunk = %d", got)
	}
	h.tester.Key(ui.Cmd, ui.Key3)
	h.refresh()
	if got, _ := state.CurrentHunk(); got != 0 {
		t.Fatalf("previous hunk = %d", got)
	}
	original := revealCodeItemInFolder
	defer func() { revealCodeItemInFolder = original }()
	revealed := ""
	revealCodeItemInFolder = func(path string) { revealed = path }
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyF)
	h.refresh()
	if !strings.HasPrefix(revealed, "/work/project") {
		t.Fatalf("Finder target = %q", revealed)
	}
}

func TestProfessionalMacBranchShortcutsRequireRepositoryAndBranch(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, _ := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = nil
	h.refresh()
	for _, key := range []ui.Key{ui.KeyN, ui.KeyM, ui.KeyE, ui.KeyH} {
		h.tester.Key(ui.Cmd|ui.Shift, key)
		h.refresh()
		if h.app.showBranchForm || h.app.confirm != nil || h.app.branchManager != nil || h.app.professionalAuxSectionForView() == sectionBranches {
			t.Fatalf("branch shortcut %v ran without a branch", key)
		}
	}
}

func TestProfessionalMacBranchChooserWorksInNarrowWindow(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, _ := menuTestAppWithCalls(t)
	h.tester.Resize(720, 600)
	h.refresh()
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyE)
	h.refresh()
	if h.app.confirm == nil || !h.app.confirm.disabled {
		t.Fatal("narrow rebase chooser did not require a target")
	}
	if _, ok := h.tester.Find("Branch"); !ok {
		t.Fatalf("branch selector missing in narrow window: %q", h.texts())
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.confirm != nil {
		t.Fatal("Escape did not cancel the chooser")
	}
}
