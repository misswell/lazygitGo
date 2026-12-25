package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

// A fresh window opened on an ordinary Git repository reaches the Workspace
// file list through shell.start and the page's own first render. Nothing in
// this test selects the workspace, sets its active flag, or calls its opener.
func TestFreshRepositoryStartupRendersWorkspaceFiles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	writeCodeTestFile(t, root, "alpha.txt", "alpha\n")

	s := newShell(pathOpener{snapshot: repository.Snapshot{
		Root: root, Branch: "main", HeadHash: "abc123",
	}})
	s.setWindowActivity(windowForeground)
	s.pathUserData = t.TempDir()
	updated := newUpdates()
	s.update = updated.update
	s.invalidate = func() {}
	tt := ui.NewTester(s.view, 1280, 800)
	t.Cleanup(tt.Close)
	s.start(root)
	updated.pump(t, tt, "fresh Workspace startup", func() bool {
		a := s.activeApp()
		workspace := &a.professionalWorkspace
		return a.state == stateReady && a.workspaceTab == sectionCode && workspace.active &&
			workspace.loaded && !workspace.loading
	})

	a := s.activeApp()
	if a.editorOnlyWorkspace() || a.jjMode() {
		t.Fatal("fresh Git fixture lost its normal repository identity")
	}
	if !a.professionalWorkspaceShown() {
		t.Fatal("fresh repository did not keep the Workspace browser on the active page")
	}
	if a.settings.StartSection != "" || a.settings.OpenRepositoriesOnOverview {
		t.Fatalf("defaults should leave the start page unset and Overview off: %+v", a.settings)
	}
	if !tt.HasText("alpha.txt") {
		t.Fatalf("Workspace startup did not render the repository file: %q", tt.Texts())
	}
}

func TestExplicitStartPreferencesSurviveRealStartup(t *testing.T) {
	for _, test := range []struct {
		name     string
		settings func(*appSettings)
		tab      int
	}{
		{name: "editor", tab: sectionCode, settings: func(s *appSettings) {
			s.StartSection = "code"
		}},
		{name: "overview", tab: sectionOverview, settings: func(s *appSettings) {
			s.OpenRepositoriesOnOverview = true
			s.OverviewStartConfigured = false
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "repo")
			if err := os.MkdirAll(root, 0o755); err != nil {
				t.Fatal(err)
			}
			s := newShell(pathOpener{snapshot: repository.Snapshot{Root: root, Branch: "main", HeadHash: "abc123"}})
			s.setWindowActivity(windowForeground)
			s.settings = defaultSettings()
			test.settings(&s.settings)
			s.pathUserData = t.TempDir()
			updated := newUpdates()
			s.update = updated.update
			s.invalidate = func() {}
			tt := ui.NewTester(s.view, 1280, 800)
			t.Cleanup(tt.Close)
			s.start(root)
			updated.pump(t, tt, test.name+" start preference", func() bool {
				return s.activeApp().state == stateReady
			})
			a := s.activeApp()
			if a.workspaceTab != test.tab {
				t.Fatalf("explicit %s start opened %d", test.name, a.workspaceTab)
			}
			if a.professionalWorkspaceShown() || a.professionalWorkspace.active {
				t.Fatalf("explicit %s start was replaced by the Workspace browser", test.name)
			}
		})
	}
}

type startupJJSession struct{ fakeSession }

func (startupJJSession) JJ() bool { return true }

func TestRestoredSessionAndJJSurviveRealStartup(t *testing.T) {
	t.Run("restored session", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "repo")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		dataDir := t.TempDir()
		if err := writeWorkspaceData(workspaceFile(dataDir, root, false, "position"), workspacePosition{
			Section: workspaceSectionIDs[sectionStash],
		}); err != nil {
			t.Fatal(err)
		}
		s := newShell(pathOpener{snapshot: repository.Snapshot{Root: root, Branch: "main", HeadHash: "abc123"}})
		s.setWindowActivity(windowForeground)
		s.settings = defaultSettings()
		s.pathUserData = dataDir
		updated := newUpdates()
		s.update = updated.update
		s.invalidate = func() {}
		tt := ui.NewTester(s.view, 1280, 800)
		t.Cleanup(tt.Close)
		s.start(root)
		updated.pump(t, tt, "restored stash session", func() bool {
			a := s.activeApp()
			return a.state == stateReady && a.workspaceTab == sectionStash
		})
		a := s.activeApp()
		if a.professionalWorkspaceShown() || a.professionalWorkspace.active {
			t.Fatal("restored session was replaced by the default Workspace browser")
		}
	})

	t.Run("jj", func(t *testing.T) {
		root := filepath.Join(t.TempDir(), "repo")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		session := startupJJSession{fakeSession{snapshot: repository.Snapshot{
			Root: root, Branch: "main", HeadHash: "abc123",
		}}}
		s := newShell(fixedSessionOpener{session: session})
		s.setWindowActivity(windowForeground)
		s.settings = defaultSettings()
		s.pathUserData = t.TempDir()
		updated := newUpdates()
		s.update = updated.update
		s.invalidate = func() {}
		tt := ui.NewTester(s.view, 1280, 800)
		t.Cleanup(tt.Close)
		s.start(root)
		updated.pump(t, tt, "jj startup", func() bool {
			return s.activeApp().state == stateReady
		})
		a := s.activeApp()
		if a.workspaceTab != sectionCode || a.professionalWorkspaceShown() || a.professionalWorkspace.active {
			t.Fatalf("jj startup left its established editor: tab=%d active=%v shown=%v",
				a.workspaceTab, a.professionalWorkspace.active, a.professionalWorkspaceShown())
		}
	})
}
