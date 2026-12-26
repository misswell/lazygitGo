package app

import (
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalOrdinaryNewRepositoryUsesOriginalOpener(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	opener := &recordedOpener{notRepository: true, snapshot: repository.Snapshot{Root: root, Branch: "main"}}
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
	tt.Type(root)
	if err := tt.Click("Create repository"); err != nil {
		t.Fatal(err)
	}
	waitForProfessionalPickerOpen(t, a, tt, updates)
	if len(opener.inited) != 1 || opener.inited[0] != root {
		t.Fatalf("ordinary initializer called for %v", opener.inited)
	}
}
