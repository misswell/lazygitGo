package app

import (
	"os"
	"path/filepath"
	"testing"
)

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
