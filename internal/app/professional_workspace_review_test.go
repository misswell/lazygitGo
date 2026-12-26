package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalWorkspaceTreeDragKeepsGridAndWidth(t *testing.T) {
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"file.txt": "x"}, true, 1024)
	state := &h.app.professionalWorkspace
	h.waitFor(t, "initial tree", func() bool { return len(state.tree.rows) == 2 })
	tree := func() ui.Rect {
		info, ok := h.tester.AccessByRole(ui.RoleRegion, tr("Directory tree"))
		if !ok || info.Offscreen {
			t.Fatal("directory tree is not visible")
		}
		return info.Bounds
	}
	before := tree()
	from := ui.Point{X: before.X + before.W, Y: before.Y + before.H/2}
	h.tester.Drag(from, ui.Point{X: from.X + 80, Y: from.Y})
	h.refresh()
	after := tree()
	if after.W != before.W+80 || state.treeWidth != after.W {
		t.Fatalf("tree drag: before=%+v after=%+v stored=%v", before, after, state.treeWidth)
	}
	h.tester.Resize(600, 660)
	h.refresh()
	if tree().W >= after.W || state.treeWidth != tree().W || state.treePreferredWidth != after.W {
		t.Fatal("narrow window must temporarily clamp the rendered drawer width")
	}
	for _, label := range []string{"Grid view", "List view", "Editor"} {
		if !testControlFullyVisible(h.tester, label) {
			t.Fatalf("tree crowds out %s", label)
		}
	}
	h.tester.Resize(1280, 800)
	h.refresh()
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	clickProfessionalButton(t, h.tester, "Directory tree")
	h.refresh()
	clickProfessionalButton(t, h.tester, "Directory tree")
	h.refresh()
	if tree().W != after.W || h.app.workspaceTab != sectionHistory {
		t.Fatal("reopening on History lost the page or the dragged width")
	}
}

func TestProfessionalWorkspaceTreeRefreshReadsExpandedLevels(t *testing.T) {
	h, root := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
		"docs/old.txt": "old", "a.txt": "a",
	}, true, 1024)
	tree := &h.app.professionalWorkspace.tree
	h.waitFor(t, "root directory", func() bool { return len(tree.rows) == 3 })
	if tree.rows[1].Entry.Path != "docs" {
		t.Fatal("directory tree did not put folders before files")
	}
	clickProfessionalButton(t, h.tester, "Open or close")
	h.waitFor(t, "expanded docs", func() bool { return len(tree.children["docs"]) == 1 })
	tree.selected = 2
	if tree.rows[tree.selected].Entry.Path != "docs/old.txt" {
		t.Fatal("expected the nested file in the expanded directory")
	}
	writeCodeTestFile(t, root, "new.txt", "new")
	writeCodeTestFile(t, root, "docs/added.txt", "new")
	region, ok := h.tester.AccessByRole(ui.RoleRegion, tr("Directory tree"))
	if !ok {
		t.Fatal("missing tree")
	}
	clicked := false
	for _, item := range h.tester.AccessAll() {
		if item.Role == ui.RoleButton && item.Name == tr("Refresh") && !item.Offscreen &&
			item.Bounds.X >= region.Bounds.X && item.Bounds.X+item.Bounds.W <= region.Bounds.X+region.Bounds.W &&
			item.Bounds.Y >= region.Bounds.Y && item.Bounds.Y < region.Bounds.Y+34 {
			h.tester.ClickAt(ui.Point{X: item.Bounds.X + item.Bounds.W/2, Y: item.Bounds.Y + item.Bounds.H/2})
			clicked = true
			break
		}
	}
	if !clicked {
		t.Fatal("no refresh action inside the directory tree header")
	}
	h.refresh()
	h.waitFor(t, "root and expanded files after refresh", func() bool {
		return professionalWorkspaceEntryIndex(tree.children[""], "new.txt") >= 0 &&
			professionalWorkspaceEntryIndex(tree.children["docs"], "added.txt") >= 0
	})
	if !tree.expanded["docs"] || tree.rows[tree.selected].Entry.Path != "docs/old.txt" {
		t.Fatal("refresh changed the expanded folder or selected file")
	}
}

func TestProfessionalWorkspaceGridFollowsSelectionAcrossWidths(t *testing.T) {
	files := map[string]string{}
	for i := range 150 {
		files[fmt.Sprintf("item-%03d.txt", i)] = "x"
	}
	h, _ := professionalWorkspaceTestApp(t, files)
	s := &h.app.professionalWorkspace
	h.app.selectProfessionalWorkspaceEntry(110, 0)
	h.refresh()
	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	check := func(width, height float32) {
		t.Helper()
		if s.selected != 110 || s.gridColumns <= 0 || s.gridRow != 110/s.gridColumns || s.list.Label != nil {
			t.Fatalf("grid at %vx%v: selected=%d row=%d columns=%d", width, height, s.selected, s.gridRow, s.gridColumns)
		}
		first, end := s.list.Visible()
		if s.gridRow < first || s.gridRow >= end {
			t.Fatalf("grid at %vx%v: item-110.txt in row %d, visible [%d,%d), columns=%d", width, height, s.gridRow, first, end, s.gridColumns)
		}
		card := professionalButtonBounds(t, h.tester, "item-110.txt")
		if card.W != professionalWorkspaceGridCardWidth || card.H != professionalWorkspaceGridCardHeight {
			t.Fatalf("grid at %vx%v: item-110.txt is clipped: %+v", width, height, card)
		}
	}
	check(1280, 800)
	for _, size := range []ui.Size{{Width: 1280, Height: 660}, {Width: 1280, Height: 420}, {Width: 600, Height: 660}, {Width: 1024, Height: 660}} {
		h.tester.Resize(size.Width, size.Height)
		h.refresh()
		check(size.Width, size.Height)
	}
	clickProfessionalButton(t, h.tester, "List view")
	h.refresh()
	first, last := s.list.Visible()
	if s.selected != 110 || first > 110 || last <= 110 || !h.tester.HasText("item-110.txt") {
		t.Fatalf("return to list: selection=%d visible=%d..%d", s.selected, first, last)
	}
}

func TestProfessionalMacDirectoryRefreshKeepsPageAndRespectsTextFocus(t *testing.T) {
	professionalMacShortcutsTest(t)
	h, root := professionalWorkspaceTestAppWithDefaults(t, map[string]string{"a.txt": "a"}, true, 1024)
	tree := &h.app.professionalWorkspace.tree
	h.waitFor(t, "initial tree", func() bool { return len(tree.rows) == 2 })
	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Path")
	if !ok || field.Offscreen {
		t.Fatal("path field missing")
	}
	h.tester.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	h.refresh()
	if !h.app.textFocused() {
		t.Fatal("path field is not focused")
	}
	before := tree.tokens[""]
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyT)
	h.refresh()
	if tree.tokens[""] != before {
		t.Fatal("directory shortcut intercepted text input")
	}
	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	writeCodeTestFile(t, root, "created.txt", "created")
	h.tester.Key(ui.Cmd|ui.Shift, ui.KeyT)
	h.refresh()
	h.waitFor(t, "directory refresh from History", func() bool {
		return professionalWorkspaceEntryIndex(tree.children[""], "created.txt") >= 0
	})
	if h.app.workspaceTab != sectionHistory || tree.tokens[""] != before+1 {
		t.Fatal("shortcut changed the page or issued duplicate reads")
	}
}
