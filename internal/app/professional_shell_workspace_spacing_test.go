package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalNavigationTextInk(t *testing.T, tt *ui.Tester, button ui.Rect, theme *ui.Theme, selected bool, label string) {
	t.Helper()
	color := theme.Text
	if selected {
		color = theme.AccentText
	}
	// The icon occupies the left side; sample the central label area, away
	// from the icon and the changes-count badge.
	textArea := ui.Rect{X: button.X + 34, Y: button.Y + 5, W: button.W - 58, H: button.H - 10}
	if !areaHasColor(tt, textArea, color) {
		t.Fatalf("navigation %q has no visible label ink in %+v", label, textArea)
	}
}

func TestProfessionalWorkspaceSpacingAcrossWidths(t *testing.T) {
	before := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = before })
	h, _ := professionalWorkspaceTestAppWithDefaults(t, map[string]string{
		"docs/guide.md": "guide\n", "main.go": "package main\n",
	}, true, 1024)
	h.refresh()

	header, ok := h.tester.Find("Repository header")
	if !ok || header.H != 41 {
		t.Fatalf("compact header: %+v", header)
	}
	repo := professionalButtonBounds(t, h.tester, "Repository actions")
	if repo.W != 164 {
		t.Fatalf("compact repository column width = %v", repo.W)
	}
	previousRight := repo.X + repo.W
	theme := themeForSettings(h.app.settings, false)
	for _, label := range []string{"Workspace", "Changes", "History"} {
		button := professionalButtonBounds(t, h.tester, label)
		if button.W != 94 || button.H != 28 || button.X < previousRight {
			t.Fatalf("compact navigation %q: button=%+v", label, button)
		}
		professionalNavigationTextInk(t, h.tester, button, theme, label == "Workspace", label)
		previousRight = button.X + button.W
	}
	if !testControlFullyVisible(h.tester, "Switch branch") {
		t.Fatal("branch switch is clipped")
	}
	if !testControlFullyVisible(h.tester, "Copy repository path") {
		t.Fatal("status path is clipped")
	}
	path := professionalButtonBounds(t, h.tester, "Copy repository path")
	if path.W > 230 {
		t.Fatalf("status path takes too much room: %+v", path)
	}
	if err := h.tester.Click("Copy repository path"); err != nil {
		t.Fatal(err)
	}
	if got := h.tester.Clipboard(); got != h.app.snapshot.Root {
		t.Fatalf("copied path = %q", got)
	}
	for _, label := range []string{"Appearance", "Storage & cache"} {
		if !testControlFullyVisible(h.tester, label) {
			t.Fatalf("status action %q is clipped", label)
		}
	}

	field, ok := h.tester.AccessByRole(ui.RoleTextField, "Path")
	if !ok {
		t.Fatal("path input missing")
	}
	h.tester.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	h.tester.Type("docs")
	h.refresh()
	h.tester.Resize(600, 660)
	h.refresh()
	field, ok = h.tester.AccessByRole(ui.RoleTextField, "Path")
	if !ok || field.Value != "docs" || field.Offscreen || field.Bounds.X < 0 || field.Bounds.X+field.Bounds.W > 600 {
		t.Fatalf("narrow path input lost its draft or is clipped: %+v", field)
	}
	if !h.app.professionalWorkspace.treeOpen {
		t.Fatal("resizing closed the directory tree")
	}
	tree := professionalButtonBounds(t, h.tester, "Hide directory tree")
	editor := professionalButtonBounds(t, h.tester, "Editor")
	grid := professionalButtonBounds(t, h.tester, "Grid view")
	list := professionalButtonBounds(t, h.tester, "List view")
	if editor.Y <= tree.Y || grid.Y != editor.Y || list.Y != editor.Y || grid.X-editor.X-editor.W < 6 || list.X-grid.X-grid.W < 6 || list.X+list.W > 600 {
		t.Fatalf("narrow workspace controls crowd or overlap: tree=%+v editor=%+v grid=%+v list=%+v", tree, editor, grid, list)
	}
	clickProfessionalButton(t, h.tester, "List view")
	h.refresh()
	if h.app.professionalWorkspace.viewMode != professionalWorkspaceListView {
		t.Fatal("list button did not switch views")
	}
	clickProfessionalButton(t, h.tester, "Grid view")
	h.refresh()
	if h.app.professionalWorkspace.viewMode != professionalWorkspaceGridView {
		t.Fatal("grid button did not restore the grid")
	}
	for _, label := range []string{"Appearance", "Storage & cache"} {
		if !testControlFullyVisible(h.tester, label) {
			t.Fatalf("narrow status action %q is clipped", label)
		}
	}
}

func TestProfessionalCompactChineseNavigationShowsText(t *testing.T) {
	before := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = before })
	_, tt, updates, _, project := parityReviewFixture(t, false, 1024, 660)
	clickProfessionalButton(t, tt, tr("Workspace"))
	updates.pump(t, tt, "workspace", func() bool {
		return project.app.workspaceTab == sectionCode && project.app.professionalWorkspace.loaded
	})
	theme := themeForSettings(project.app.settings, true)
	for _, label := range []string{"Workspace", "Changes navigation", "History"} {
		button := professionalButtonBounds(t, tt, tr(label))
		if button.W != 94 {
			t.Fatalf("Chinese navigation %q: button=%+v", label, button)
		}
		professionalNavigationTextInk(t, tt, button, theme, label == "Workspace", label)
	}
}
