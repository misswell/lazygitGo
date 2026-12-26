//go:build unix

package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func professionalSafeTestDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProfessionalInitialFilesConflictHasNoSideEffects(t *testing.T) {
	dir := professionalSafeTestDir(t)
	original := []byte("keep me\n")
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), original, 0600); err != nil {
		t.Fatal(err)
	}
	files, err := professionalInitialFiles(true, "Go")
	if err != nil {
		t.Fatal(err)
	}
	initialized := false
	if err := professionalCreateInitialFiles(dir, files, func() error { initialized = true; return nil }); err == nil {
		t.Fatal("existing ignore file did not fail")
	}
	got, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil || string(got) != string(original) {
		t.Fatalf("existing file changed: %q %v", got, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "README.md")); !os.IsNotExist(err) {
		t.Fatalf("README created on conflict: %v", err)
	}
	if initialized {
		t.Fatal("initialized Git after a conflict")
	}
}

func TestProfessionalInitialFilesRejectSymlinksAndRollbackFailure(t *testing.T) {
	dir, elsewhere := professionalSafeTestDir(t), professionalSafeTestDir(t)
	if err := os.Symlink(elsewhere, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := professionalCreateInitialFiles(filepath.Join(dir, "link"), map[string]string{"README.md": "x"}, nil); err == nil {
		t.Fatal("followed directory symlink")
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "README.md")); !os.IsNotExist(err) {
		t.Fatalf("wrote through symlink: %v", err)
	}
	if err := os.Symlink(filepath.Join(elsewhere, "target"), filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if err := professionalCreateInitialFiles(dir, map[string]string{".gitignore": "x"}, nil); err == nil {
		t.Fatal("accepted file symlink")
	}
	if err := os.Remove(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if err := professionalCreateInitialFiles(dir, map[string]string{"README.md": "x", ".gitignore": "y"}, func() error { return errors.New("init failed") }); err == nil {
		t.Fatal("init failure ignored")
	}
	for _, name := range []string{"README.md", ".gitignore"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("failed initialization left %s: %v", name, err)
		}
	}
}

func TestProfessionalInitialFilesOnlyWriteSelected(t *testing.T) {
	dir := professionalSafeTestDir(t)
	files, err := professionalInitialFiles(false, "Python")
	if err != nil {
		t.Fatal(err)
	}
	if err := professionalCreateInitialFiles(dir, files, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "README.md")); !os.IsNotExist(err) {
		t.Fatalf("unselected README exists: %v", err)
	}
}

func TestProfessionalNewRepositorySavesGroupAndSelectedReadme(t *testing.T) {
	root := filepath.Join(professionalSafeTestDir(t), "repo")
	store := t.TempDir()
	opener := &recordedOpener{notRepository: true, snapshot: repository.Snapshot{Root: root, Branch: "main"}}
	a := newApp(opener)
	a.state, a.pathUserData = stateEmpty, store
	updates := newUpdates()
	a.update = updates.update
	tt := ui.NewTester(a.view, 1280, 800)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("New repository"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tt.Frame()
	for _, field := range []struct{ label, value string }{{"Local repository path", root}, {"Group", "Projects"}} {
		if err := tt.Click(field.label); err != nil {
			t.Fatal(err)
		}
		tt.Type(field.value)
	}
	if err := tt.Click("Initialize README"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	waitForProfessionalPickerOpen(t, a, tt, updates)
	if _, err := os.Stat(filepath.Join(root, "README.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".gitignore")); !os.IsNotExist(err) {
		t.Fatalf("unselected gitignore was created: %v", err)
	}
	restored := loadRecentRepositories(store)
	if len(restored) != 1 || restored[0].Group != "Projects" {
		t.Fatalf("group not persisted: %+v", restored)
	}
}

func TestProfessionalCreatedDirectoryCleanupOnlyRemovesOwnedEmptyDirectories(t *testing.T) {
	parent := professionalSafeTestDir(t)
	nested := filepath.Join(parent, "new", "child")
	cleanup, err := professionalPrepareDirectory(nested, true)
	if err != nil {
		t.Fatal(err)
	}
	cleanup(true)
	if _, err := os.Stat(filepath.Join(parent, "new")); !os.IsNotExist(err) {
		t.Fatalf("empty created directories remain: %v", err)
	}
	if _, err := os.Stat(parent); err != nil {
		t.Fatalf("preexisting parent removed: %v", err)
	}

	cleanup, err = professionalPrepareDirectory(nested, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nested, "user-file"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	cleanup(true)
	if data, err := os.ReadFile(filepath.Join(nested, "user-file")); err != nil || string(data) != "keep" {
		t.Fatalf("nonempty directory was removed: %q %v", data, err)
	}
}

func TestProfessionalInitStartedDoesNotRemoveCreatedFiles(t *testing.T) {
	dir := professionalSafeTestDir(t)
	files := map[string]string{"README.md": "keep"}
	err := professionalCreateInitialFiles(dir, files, func() error { return professionalStartedInitError{err: errors.New("canceled after init started")} })
	if err == nil {
		t.Fatal("expected initialization error")
	}
	if data, err := os.ReadFile(filepath.Join(dir, "README.md")); err != nil || string(data) != "keep" {
		t.Fatalf("file changed after init started: %q %v", data, err)
	}
}

func TestProfessionalMacSystemDirectoryAliases(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS system directory aliases")
	}
	for _, path := range []string{"/tmp", "/var"} {
		dir, err := professionalSafeDirectory(path, false)
		if err != nil {
			t.Fatalf("system alias %s: %v", path, err)
		}
		dir.Close()
	}
}

func TestProfessionalCanceledBeforeInitKeepsWrittenFiles(t *testing.T) {
	dir := professionalSafeTestDir(t)
	err := professionalCreateInitialFiles(dir, map[string]string{"README.md": "keep"}, func() error {
		return professionalPreserveInitialFilesError{err: context.Canceled}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled result, got %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "README.md")); err != nil || string(data) != "keep" {
		t.Fatalf("cancel removed a written file: %q %v", data, err)
	}
}

func TestProfessionalOrdinaryDirectoryRetainsSymlinkCompatibility(t *testing.T) {
	parent := professionalSafeTestDir(t)
	target := professionalSafeTestDir(t)
	link := filepath.Join(parent, "ordinary-link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(link, "child")
	cleanup, err := professionalPrepareDirectory(path, false)
	if err != nil {
		t.Fatalf("ordinary path through symlink: %v", err)
	}
	cleanup(false)
	if _, err := os.Stat(filepath.Join(target, "child")); err != nil {
		t.Fatal(err)
	}
	if _, err := professionalSafeDirectory(path, false); err == nil {
		t.Fatal("initial-file path followed a non-system symlink")
	}
}
