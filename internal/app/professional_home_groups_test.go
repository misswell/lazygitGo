package app

import (
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalOpenPersistsGroupAndAliasAfterSuccess(t *testing.T) {
	root, store := t.TempDir(), t.TempDir()
	opener := &recordedOpener{snapshot: repository.Snapshot{Root: root, Branch: "main"}}
	a := newApp(opener)
	a.state, a.pathUserData = stateEmpty, store
	updates := newUpdates()
	a.update = updates.update
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	for _, label := range []string{"Open repository", "Open…"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		redraw()
		tt.Frame()
	}
	for _, field := range []struct{ label, value string }{{"Folder path", root}, {"Alias (optional)", "Client"}, {"Group", "Projects"}} {
		if err := tt.Click(field.label); err != nil {
			t.Fatal(err)
		}
		tt.Type(field.value)
	}
	if err := tt.Click("Open repository"); err != nil {
		t.Fatal(err)
	}
	waitForProfessionalPickerOpen(t, a, tt, updates)
	restored := loadRecentRepositories(store)
	if len(restored) != 1 || restored[0].Group != "Projects" || restored[0].Name != "Client" {
		t.Fatalf("persisted recent records = %+v", restored)
	}
	if got := rememberRecent(restored, root, timeNow()); len(got) != 1 || got[0].Group != "Projects" {
		t.Fatalf("reopen lost group: %+v", got)
	}
}

func TestProfessionalGroupCollapseAndSelection(t *testing.T) {
	first := filepath.Join(t.TempDir(), "one")
	second := filepath.Join(t.TempDir(), "two")
	a, tt, _ := recentTester(t, recentRepository{Path: first, Group: "Projects", Pinned: true}, recentRepository{Path: second})
	for _, label := range []string{"Open repository", "Groups"} {
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		redraw()
		tt.Frame()
	}
	if !tt.HasText("Projects") || !tt.HasText("Repositories") {
		t.Fatalf("missing custom or original groups: %q", tt.Texts())
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if tt.HasText(first) || !tt.HasText(second) {
		t.Fatalf("collapse changed wrong group: %q", tt.Texts())
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Open " + first); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if a.state != stateEmpty {
		t.Fatalf("single click opened the repository: %v", a.state)
	}
}

func TestProfessionalPendingGroupDoesNotChangeFailedOrCanceledOpen(t *testing.T) {
	root := t.TempDir()
	a := newApp(&recordedOpener{})
	a.pathUserData = t.TempDir()
	a.recentRepositories = []recentRepository{{Path: root, Name: "Old", Group: "Original", Pinned: true}}
	a.prepareProfessionalPendingOpen(root, "New", "Other", false)
	a.state = stateError
	a.applyPendingRecent()
	a.generation++
	a.rememberOpened(root)
	if got := a.recentRepositories[0]; got.Name != "Old" || got.Group != "Original" || !got.Pinned {
		t.Fatalf("failed open changed metadata: %+v", got)
	}
	a.prepareProfessionalPendingOpen(root, "New", "Other", false)
	a.generation += 2 // cancellation invalidates the open generation
	a.rememberOpened(root)
	if got := a.recentRepositories[0]; got.Name != "Old" || got.Group != "Original" {
		t.Fatalf("canceled open changed metadata: %+v", got)
	}
}
