package app

import (
	"strings"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func branchManagerHarness(t *testing.T) (*harness, *callRecorder) {
	t.Helper()
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches = append(a.snapshot.Branches,
		repository.Branch{Name: "topic/old"}, repository.Branch{Name: "topic/unknown"},
		repository.Branch{Name: "busy"})
	a.snapshot.Worktrees = append(a.snapshot.Worktrees, repository.Worktree{Branch: "busy", Path: "/work/other"})
	a.snapshot.Remotes[0].Branches = append(a.snapshot.Remotes[0].Branches,
		repository.RemoteBranch{Name: "HEAD"}, repository.RemoteBranch{Name: "topic/old"})
	a.snapshotSeq++
	a.branchTipsSeq = a.snapshotSeq
	now := time.Now()
	old := now.Add(-time.Hour * 24 * (branchStaleDays + 1)).Unix()
	a.branchTips = map[string]repository.BranchTip{
		"main":             {Unix: now.Unix(), Author: "Ada", Subject: "Current tip"},
		"feature":          {Unix: now.Unix(), Author: "Grace", Subject: "Feature tip"},
		"topic/old":        {Unix: old, Author: "Lin", Subject: "Earlier work"},
		"origin/main":      {Unix: now.Unix(), Author: "Ada"},
		"origin/topic/old": {Unix: old, Author: "Lin", Subject: "Remote tip"},
	}
	a.openProfessionalBranchManager()
	h.refresh()
	if a.branchManager == nil || !a.modalOpen() || !h.tester.Focused("Search branches") {
		t.Fatalf("branch manager did not open with search focus: %q", h.texts())
	}
	return h, calls
}

func TestProfessionalBranchManagerTableAndFilteredBatch(t *testing.T) {
	h, calls := branchManagerHarness(t)
	a := h.app
	for _, label := range []string{"All (5)", "Active (2)", "Inactive (1)", "Unknown date (2)", "origin/main", "Feature tip", "Grace"} {
		if !h.tester.HasText(label) {
			t.Fatalf("missing %q in branch manager: %q", label, h.texts())
		}
	}
	for _, name := range []string{"main", "busy"} {
		check, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Select branch "+name)
		if !ok || !check.Disabled || check.Checked {
			t.Fatalf("unsafe selection for %q: %+v", name, check)
		}
	}
	a.toggleBranchForBatch("feature")
	h.refresh()
	for _, label := range []string{"Select all", "Inactive (1)"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	if !h.tester.HasText("1 selected") || h.tester.HasText("Feature tip") {
		t.Fatalf("hidden selections counted: %q", h.texts())
	}
	if err := h.tester.Click("Delete branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if a.confirm == nil || !a.confirm.destructive || a.confirm.title != "Delete Branches" ||
		strings.Split(a.confirm.detail, "\n\n")[0] != "topic/old" {
		t.Fatalf("wrong local batch: %+v", a.confirm)
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if a.confirm != nil || !a.branchSelectionMode || !a.branchSelection["feature"] || len(a.branchSelection) != 1 {
		t.Fatal("cancel changed the independent drawer selection")
	}
	for _, call := range calls.all() {
		if strings.HasPrefix(call, "delete-branch:") || strings.HasPrefix(call, "checkout:") {
			t.Fatalf("panel mutated a branch before confirmation: %s", call)
		}
	}
}

func TestProfessionalBranchManagerRemoteSearchAndConfirmation(t *testing.T) {
	h, calls := branchManagerHarness(t)
	a := h.app
	for _, label := range []string{"Select branch feature", "Remote branches"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	if len(a.branchManager.checked) != 0 || !h.tester.HasText("All (3)") || h.tester.HasText("origin/HEAD") {
		t.Fatalf("remote scope leaked local selections or HEAD: %q", h.texts())
	}
	if info, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Select branch origin/main"); !ok || !info.Disabled {
		t.Fatal("current branch's upstream is selectable for deletion")
	}
	if err := h.tester.Click("Search branches"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("remote TIP")
	h.refresh()
	_, stillShown := h.tester.AccessByRole(ui.RoleCheckBox, "Select branch origin/main")
	if !h.tester.HasText("All (1)") || !h.tester.HasText("origin/topic/old") || stillShown {
		t.Fatalf("keyword search missed remote tip: %q", h.texts())
	}
	for _, label := range []string{"Select branch origin/topic/old", "Delete remote branches"} {
		if err := h.tester.Click(label); err != nil {
			t.Fatal(err)
		}
		h.refresh()
	}
	if a.confirm == nil || a.confirm.title != "Delete Remote Branches" || !a.confirm.destructive ||
		strings.Split(a.confirm.detail, "\n\n")[0] != "origin/topic/old" || calls.has("delete-remote-branch:origin:topic/old") {
		t.Fatalf("remote confirmation targets: %+v", a.confirm)
	}
}

func TestProfessionalMacBranchManagerWorkspaceShortcut(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"a.txt": "a"}, true, 1024)
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyH)
	h.refresh()
	if h.app.branchManager == nil || h.app.workspaceTab != sectionCode || !h.app.professionalWorkspace.active {
		t.Fatal("directory browser did not open branch management in place")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if h.app.branchManager != nil || !h.app.professionalWorkspace.active {
		t.Fatal("closing management did not restore the directory browser")
	}
	h.app.professionalWorkspace.active = false
	if h.app.professionalWorkspaceManagerKey() {
		t.Fatal("branch manager claimed the editor's Replace shortcut")
	}
}

func TestProfessionalBranchManagerRowActionsAndStaleTargets(t *testing.T) {
	h, _ := branchManagerHarness(t)
	if err := h.tester.Click("Branch actions for main"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if !drawnMenuItemAccess(t, h.tester, "Delete branch").Disabled {
		t.Fatal("current branch deletion enabled")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	m := h.app.branchManager
	if m == nil {
		t.Fatal("closing the action menu dismissed the panel")
	}
	m.checked["topic/old"] = true
	h.app.snapshotSeq++
	m.deleteChecked(h.app)
	if h.app.confirm != nil {
		t.Fatal("stale selection reached the confirmation")
	}
	h.refresh()
	if len(m.checked) != 0 {
		t.Fatal("refresh left old branch selections in the panel")
	}
}
