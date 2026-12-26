package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalNewFolderWithoutGitOpensAsPlainWorkspace(t *testing.T) {
	dir := t.TempDir()
	opener := &recordedOpener{notRepository: true}
	a := newApp(opener)
	a.state = stateEmpty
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
	if err := tt.Click("Local repository path"); err != nil {
		t.Fatal(err)
	}
	tt.Type(dir)
	if err := tt.Click("Initialize in selected path"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	for step := 0; step < 20 && a.state != stateReady; step++ {
		if a.state == stateError {
			t.Fatalf("open folder: %s", a.errMessage)
		}
		updates.waitForUpdate(t)
		redraw()
		tt.Frame()
	}
	if !a.editorOnlyWorkspace() || cleanRepoPath(a.snapshot.Root) != cleanRepoPath(dir) {
		t.Fatalf("plain workspace: state=%v root=%q", a.state, a.snapshot.Root)
	}
	if len(opener.inited) != 0 {
		t.Fatalf("plain folder was initialized: %v", opener.inited)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
		t.Fatalf("plain folder acquired .git: %v", err)
	}
}
