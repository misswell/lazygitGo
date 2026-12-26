package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalCompactWorkspaceTreeAndGrid(t *testing.T) {
	h, root := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
		"alpha/inside.txt": "inside\n",
		"selected.txt":     "original\n",
	}, true, 1024)
	h.refresh()
	h.waitFor(t, "the initial tree", func() bool {
		return h.app.professionalWorkspace.treeOpen && !h.app.professionalWorkspace.tree.loading[""] && len(h.app.professionalWorkspace.tree.rows) >= 3
	})
	header, ok := h.tester.Find("Repository header")
	if !ok {
		t.Fatal("repository header missing")
	}
	repo := professionalButtonBounds(t, h.tester, "Repository actions")
	workspace := professionalButtonBounds(t, h.tester, "Workspace")
	grid := professionalButtonBounds(t, h.tester, "Grid view")
	list := professionalButtonBounds(t, h.tester, "List view")
	if header.H != 41 || repo.W != 164 || workspace.W != 94 || workspace.H != 28 {
		t.Fatalf("compact header=%+v repo=%+v workspace=%+v", header, repo, workspace)
	}
	if grid.W != 40 || list.W != 40 || grid.H != 30 || list.H != 30 || list.X <= grid.X {
		t.Fatalf("path view controls grid=%+v list=%+v", grid, list)
	}
	if h.app.professionalWorkspace.treeWidth != 200 || h.app.professionalWorkspace.viewMode != professionalWorkspaceGridView {
		t.Fatalf("initial workspace state: %+v", h.app.professionalWorkspace)
	}
	if h.app.professionalWorkspace.selected != -1 || h.app.professionalWorkspace.gridRow != -1 {
		t.Fatal("a new grid should not select an entry")
	}
	if _, ok := h.tester.Find("Locked by"); ok {
		t.Fatal("grid view should not show the list header")
	}
	card := professionalButtonBounds(t, h.tester, "selected.txt")
	if card.W != 100 {
		t.Fatalf("grid card width = %v", card.W)
	}
	treeToggle := professionalButtonBounds(t, h.tester, "Hide directory tree")
	tree, ok := h.tester.AccessByRole(ui.RoleRegion, tr("Directory tree"))
	if !ok || tree.Offscreen || tree.Bounds.X < 48.5 || tree.Bounds.X > 49.5 || tree.Bounds.W < 199.5 || tree.Bounds.W > 200.5 {
		t.Fatalf("directory tree must begin after the rail and span 200px: found=%v bounds=%+v", ok, tree.Bounds)
	}
	// The path bar begins 20px after the tree's outer edge; its first
	// control follows the bar's 1px border and 8px horizontal padding.
	wantToggleX := tree.Bounds.X + tree.Bounds.W + 20 + 1 + 8
	if treeToggle.X < wantToggleX-0.5 || treeToggle.X > wantToggleX+0.5 {
		t.Fatalf("path control x=%v, want %v after tree edge, content margin, border and padding", treeToggle.X, wantToggleX)
	}
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen || !isCommitSection(h.app.workspaceTab) {
		t.Fatal("tree should remain open on History")
	}
	if err := h.tester.Click("selected.txt"); err != nil {
		t.Fatalf("select tree file: %v", err)
	}
	h.waitFor(t, "tree file selection", func() bool {
		s := &h.app.professionalWorkspace
		return h.app.workspaceTab == sectionCode && s.active && s.selected >= 0 && s.selected < len(s.ordered) && s.ordered[s.selected].Path == "selected.txt"
	})
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	clickProfessionalButton(t, h.tester, "Open or close")
	h.waitFor(t, "nested tree file", func() bool {
		return len(h.app.professionalWorkspace.tree.children["alpha"]) > 0
	})
	if err := h.tester.Click("inside.txt"); err != nil {
		t.Fatalf("select nested tree file: %v", err)
	}
	h.waitFor(t, "nested workspace selection", func() bool {
		s := &h.app.professionalWorkspace
		return h.app.workspaceTab == sectionCode && s.path == "alpha" && s.loaded && s.selected >= 0 && s.selected < len(s.ordered) && s.ordered[s.selected].Path == "alpha/inside.txt"
	})
	clickProfessionalButton(t, h.tester, "List view")
	h.refresh()
	if s := &h.app.professionalWorkspace; s.viewMode != professionalWorkspaceListView || s.selected < 0 || s.selected >= len(s.ordered) || s.ordered[s.selected].Path != "alpha/inside.txt" {
		t.Fatal("switching to list lost the selected file")
	}
	clickProfessionalButton(t, h.tester, "Changes")
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen || h.app.workspaceTab != sectionChanges {
		t.Fatal("tree should remain open on Changes")
	}
	clickProfessionalButton(t, h.tester, "Branches")
	h.refresh()
	if h.app.professionalWorkspace.treeOpen || h.app.professional.auxPanel != professionalAuxBranches {
		t.Fatal("branch drawer did not replace tree")
	}
	clickProfessionalButton(t, h.tester, "Directory tree")
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen || h.app.professional.auxPanel != professionalAuxNone || h.app.workspaceTab != sectionChanges {
		t.Fatal("tree did not replace branch drawer while preserving page")
	}
	data, err := os.ReadFile(filepath.Join(root, "selected.txt"))
	if err != nil || string(data) != "original\n" {
		t.Fatalf("workspace navigation changed the file: %q, %v", data, err)
	}
}

func TestProfessionalWideWorkspaceKeepsTreeChoiceAcrossPages(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"file.txt": "x"}, true)
	if h.app.professionalWorkspace.treeOpen {
		t.Fatal("wide workspace opened the tree by default")
	}
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	if h.app.professionalWorkspace.treeOpen {
		t.Fatal("History opened the tree")
	}
	clickProfessionalButton(t, h.tester, "Directory tree")
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen {
		t.Fatal("tree did not open on History")
	}
	h.tester.Resize(720, 660)
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen {
		t.Fatal("resizing discarded the user's tree choice")
	}
	clickProfessionalButton(t, h.tester, "Changes")
	h.refresh()
	if !h.app.professionalWorkspace.treeOpen {
		t.Fatal("changing pages discarded the user's tree choice")
	}
}
