package app

import (
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchDrawerFoldersAndFullRefActions(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.session = branchMenuSession{fakeSession: h.app.session.(fakeSession)}
	h.app.snapshot.Branches = []repository.Branch{
		{Name: "main", Head: true},
		{Name: "feature/demo"},
		{Name: "other/demo"},
	}
	h.app.snapshotSeq++
	h.app.professionalBranchSwitch.doubleClickSwitch = true
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.refresh()
	if _, ok := h.tester.Find("feature/"); !ok {
		t.Fatalf("single-branch prefix not shown: %q", h.texts())
	}
	if _, ok := h.tester.AccessByRole(ui.RoleImage, "Current branch"); !ok {
		t.Fatal("current branch check mark missing")
	}
	if err := h.tester.Click("feature/"); err != nil {
		t.Fatalf("collapse prefix: %v", err)
	}
	h.refresh()
	for row := range h.app.branchLists().locals {
		if branch, ok := h.app.branchAt(row); ok && branch.Name == "feature/demo" {
			t.Fatal("collapsed branch is still in the visible list")
		}
	}
	if err := h.tester.Click("feature/"); err != nil {
		t.Fatalf("expand prefix: %v", err)
	}
	h.refresh()
	h.rightClick(t, "feature/demo")
	h.chooseMenuItem(t, "Rename")
	if !h.app.showRenameForm || h.app.renameBranch != "feature/demo" {
		t.Fatalf("rename selected %q, want feature/demo", h.app.renameBranch)
	}
	h.clickAndSettle(t, "New branch name")
	h.tester.Key(ui.Cmd, ui.KeyA)
	h.tester.Type("feature/renamed")
	h.refresh()
	h.clickButton(t, "Rename")
	h.waitForCall(t, calls, "rename-branch:feature/demo:feature/renamed")
}

func TestProfessionalBranchDrawerNestedLocalAndRemoteRefs(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/a/b"}}
	h.app.snapshot.Remotes = []repository.Remote{{Name: "origin", Branches: []repository.RemoteBranch{{Name: "feature/a/b", RemoteName: "origin"}}}}
	h.app.snapshotSeq++
	h.app.professionalBranchSwitch.doubleClickSwitch = true
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	for _, label := range []string{"feature/", "feature/a/", "feature/a/b", "origin/", "origin/feature/", "origin/feature/a/", "origin/feature/a/b"} {
		if _, ok := h.tester.Find(label); !ok {
			t.Fatalf("nested branch drawer is missing %q: %q", label, h.texts())
		}
	}
	if err := h.tester.Click("feature/a/"); err != nil {
		t.Fatalf("collapse nested local prefix: %v", err)
	}
	h.refresh()
	for row := range h.app.branchLists().locals {
		if branch, ok := h.app.branchAt(row); ok && branch.Name == "feature/a/b" {
			t.Fatal("nested local child remained visible after collapse")
		}
	}
	if err := h.tester.Click("feature/a/"); err != nil {
		t.Fatalf("expand nested local prefix: %v", err)
	}
	h.refresh()
	if err := h.tester.Click("origin/feature/a/"); err != nil {
		t.Fatalf("collapse nested remote prefix: %v", err)
	}
	h.refresh()
	for _, item := range h.app.professionalRemoteBranchRows() {
		if !item.folder && item.ref == "origin/feature/a/b" {
			t.Fatal("nested remote child remained visible after collapse")
		}
	}
	if err := h.tester.Click("origin/feature/a/"); err != nil {
		t.Fatalf("expand nested remote prefix: %v", err)
	}
	h.refresh()
	h.rightClick(t, "origin/feature/a/b")
	h.chooseMenuItem(t, "Delete remote branch")
	if h.app.confirm == nil || !strings.Contains(h.app.confirm.message, "origin/feature/a/b") {
		t.Fatalf("delete confirmation targeted the wrong remote ref: %+v", h.app.confirm)
	}
}

func TestProfessionalBranchDrawerSearchAndIndependentSwitchDialog(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	h.app.snapshotSeq++
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.refresh()
	h.clickAndSettle(t, "Search branches")
	h.tester.Type("feature")
	h.refresh()
	if _, ok := h.tester.Find("feature/demo"); !ok {
		t.Fatalf("local search lost the full branch: %q", h.texts())
	}
	if _, ok := h.tester.Find("origin/feature/menus"); !ok {
		t.Fatalf("remote search lost the matching ref: %q", h.texts())
	}
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	if !h.app.professionalBranchSwitch.open {
		t.Fatal("Cmd+B did not open the independent branch switch dialog")
	}
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Switch branch"); !ok {
		t.Fatal("branch switch dialog missing")
	}
}

func TestProfessionalBranchDrawerKeyboardFolderCannotTargetPreviousBranch(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	h.app.snapshotSeq++
	h.app.professionalBranchSwitch.doubleClickSwitch = true
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "main")
	h.tester.Key(0, ui.KeyDown)
	h.refresh()
	if folder, ok := h.app.branchFolderAt(h.app.selectedBranchRow); !ok || folder.name != "feature" {
		t.Fatalf("keyboard did not select feature folder: row %d", h.app.selectedBranchRow)
	}
	if h.app.selectedBranch != -1 {
		t.Fatalf("folder kept a branch selected: %d", h.app.selectedBranch)
	}
	h.tester.Key(0, ui.KeyD)
	h.refresh()
	if h.app.confirm != nil {
		t.Fatal("deleting a folder targeted a previously selected branch")
	}
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	for row := range h.app.branchLists().locals {
		if branch, ok := h.app.branchAt(row); ok && branch.Name == "feature/demo" {
			t.Fatal("Enter did not collapse the selected prefix")
		}
	}
}

func TestProfessionalBranchDrawerHonorsDoubleClickPreference(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	h.app.snapshotSeq++
	h.app.session = fakeSession{snapshot: h.app.snapshot, calls: calls}
	h.app.professionalBranchSwitch.doubleClickSwitch = true
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/demo")
	h.refresh()
	if calls.has("checkout:feature/demo") {
		t.Fatal("single click switched while double-click preference was enabled")
	}
	doubleClickAt(t, h.tester, "feature/demo")
	h.waitForCall(t, calls, "checkout:feature/demo")
	if count := parityBranchSwitchCallCount(calls, "checkout:feature/demo"); count != 1 {
		t.Fatalf("checkout invoked %d times", count)
	}
}

func TestProfessionalBranchDrawerSingleClickSwitchesOnce(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	h.app.snapshotSeq++
	h.app.session = fakeSession{snapshot: h.app.snapshot, calls: calls}
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/demo")
	h.waitForCall(t, calls, "checkout:feature/demo")
	if count := parityBranchSwitchCallCount(calls, "checkout:feature/demo"); count != 1 {
		t.Fatalf("single click invoked checkout %d times", count)
	}
}

func TestProfessionalBranchDrawerUsesPopoverDoubleClickPreference(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	h.app.snapshot.Branches = []repository.Branch{{Name: "main", Head: true}, {Name: "feature/demo"}}
	h.app.snapshotSeq++
	h.app.session = fakeSession{snapshot: h.app.snapshot, calls: calls}
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	parityBranchSwitchClick(t, h.tester, ui.RoleCheckBox, "Double-click to switch branches")
	h.refresh()
	if !h.app.professionalBranchSwitch.doubleClickSwitch {
		t.Fatal("preference checkbox did not enable double-click switching")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Branches")
	h.settle(t)
	parityBranchSwitchClick(t, h.tester, ui.RoleListItem, "feature/demo")
	h.refresh()
	if calls.has("checkout:feature/demo") {
		t.Fatal("the first click ignored the double-click preference")
	}
	doubleClickAt(t, h.tester, "feature/demo")
	h.waitForCall(t, calls, "checkout:feature/demo")
	if count := parityBranchSwitchCallCount(calls, "checkout:feature/demo"); count != 1 {
		t.Fatalf("double click invoked checkout %d times", count)
	}
}
