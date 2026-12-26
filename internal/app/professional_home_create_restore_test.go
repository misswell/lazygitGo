package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProfessionalRestoreCancelDiscardsPendingLoadAndSelection(t *testing.T) {
	recent, saved := t.TempDir(), t.TempDir()
	a, tt, updates := recentTester(t, recentRepository{Path: recent})
	a.pathUserData = t.TempDir()
	data, err := json.Marshal([]savedTab{{Path: saved}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.pathUserData, "open-tabs.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	a.openTab = func(string, openPolicy) { t.Error("canceled selection reopened a repository") }
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		redraw()
		tt.Frame()
		finishFrames(tt)
	}
	click("Restore")
	click(recent)
	if !tt.Checked(recent) {
		t.Fatal("recent repository was not selected")
	}
	click("Cancel")
	// Reopen without a saved session, then deliver the first dialog's read.
	a.pathUserData = ""
	click("Restore")
	updates.waitForUpdate(t)
	redraw()
	tt.Frame()
	finishFrames(tt)
	if tt.Checked(recent) || tt.HasText(saved) || !tt.HasText("No saved open repositories") {
		t.Fatal("reopened dialog retained a canceled selection or stale saved locations")
	}
	click("Cancel")
}

func TestProfessionalNewRepositoryCancelDoesNotCreateFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not-created")
	_, tt, _ := recentTester(t)
	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(dir)
	if err := tt.Click("Initialize README"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatalf("cancel created the repository: %v", err)
	}
}

func TestProfessionalRestoreCancelDoesNotOpenOrChangeRepositories(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	a, tt, _ := recentTester(t, recentRepository{Path: root})
	opened := 0
	a.openTab = func(string, openPolicy) { opened++ }
	if err := tt.Click("Restore"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if !tt.HasText("Restore repositories") {
		t.Fatalf("repository restore dialog missing: %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if opened != 0 || a.state != stateEmpty {
		t.Fatalf("cancel opened or changed repository: %d %v", opened, a.state)
	}
}

func TestProfessionalRestoreOpensOnlySelectedLocations(t *testing.T) {
	one := filepath.Join(t.TempDir(), "one")
	two := filepath.Join(t.TempDir(), "two")
	a, tt, _ := recentTester(t, recentRepository{Path: one}, recentRepository{Path: two})
	var opened []string
	a.openTab = func(path string, _ openPolicy) { opened = append(opened, path) }
	if err := tt.Click("Restore"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click(one); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	if err := tt.Click("Restore selected repositories"); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 || opened[0] != one {
		t.Fatalf("opened %v, want only %q", opened, one)
	}
}
