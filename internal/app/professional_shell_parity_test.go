package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func parityShellSource(t *testing.T) (repositoryOpener, string) {
	t.Helper()
	if repo := strings.TrimSpace(os.Getenv("UGITGO_PARITY_REPO")); repo != "" {
		return repository.Opener{}, repo
	}

	root := t.TempDir()
	for _, name := range []string{
		"main.go",
		"README.md",
		"internal/repository/session.go",
		"ui/appevents.go",
		"docs/notes.md",
		"old.go",
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("// parity screenshot fixture\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	snapshot := screenshotSnapshot()
	snapshot.Root = root
	return screenshotOpener{snapshot: snapshot}, root
}

// newParityShellFixture builds the real shell view over a repository snapshot.
// The home tab and repository tab are real pages; no test-only shell is drawn.
func newParityShellFixture(t *testing.T, opener repositoryOpener, root string, width, height int) (*shell, *ui.Tester, *updates, *tab, *tab) {
	t.Helper()
	s := newShell(opener)
	s.setWindowActivity(windowForeground)
	s.settings = legacyWorkflowPreferences(defaultSettings())
	s.settings.Theme = defaultTheme
	s.settings.Language = "zh-Hans"
	s.pathUserData = t.TempDir()
	updated := newUpdates()
	s.update = updated.update
	s.invalidate = func() {}
	tt := ui.NewTester(s.view, float32(width), float32(height))
	t.Cleanup(tt.Close)
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	s.start(root)
	updated.pump(t, tt, "parity repository open", func() bool {
		a := s.activeApp()
		return a != nil && (a.state == stateReady || a.state == stateError)
	})
	if a := s.activeApp(); a.state != stateReady {
		t.Fatalf("open parity repository %q: %v", root, a.errMessage)
	}
	s.activeApp().workspaceTab = sectionChanges
	s.activeApp().changed()
	project := s.tabs[0]
	home := s.newTab("")
	s.tabs = []*tab{home, project}
	s.activate(s.indexOf(project))
	redraw()
	tt.Frame()
	finishFrames(tt)
	return s, tt, updated, home, project
}

func TestParityShellFrameLayoutAndTheme(t *testing.T) {
	s, tt, _, _ := newShellShot(t, true, defaultTheme)
	redraw()
	tt.Frame()
	finishFrames(tt)

	if defaultTheme != "UGit Dark" {
		t.Fatalf("default theme = %q, want UGit Dark", defaultTheme)
	}
	theme := themeChoices[defaultTheme].build()
	for _, check := range []struct {
		name string
		got  string
		want string
	}{
		{"background", formatCustomAccent(theme.Background), "#242424"},
		{"surface", formatCustomAccent(theme.Surface), "#2b2b2b"},
		{"surfaceHover", formatCustomAccent(theme.SurfaceHover), "#303030"},
		{"border", formatCustomAccent(theme.Border), "#393939"},
		{"text", formatCustomAccent(theme.Text), "#cccccc"},
		{"textMuted", formatCustomAccent(theme.TextMuted), "#a0a0a0"},
		{"accent", formatCustomAccent(theme.Accent), "#3085fa"},
		{"accentText", formatCustomAccent(theme.AccentText), "#ffffff"},
	} {
		if check.got != check.want {
			t.Errorf("UGit Dark %s = %s, want %s", check.name, check.got, check.want)
		}
	}

	homeTab := requireRect(t, tt, tr("Home"))
	if homeTab.H < tabPillHeight-1 || homeTab.H > tabPillHeight+1 {
		t.Errorf("title tab height = %v, want %v", homeTab.H, tabPillHeight)
	}
	if homeTab.Y < 0 || homeTab.Y+homeTab.H > titleBarHeight+1 {
		t.Errorf("title tab %+v is outside the %vpx title bar", homeTab, titleBarHeight)
	}
	for _, label := range []string{tr("Repositories"), tr("All tabs")} {
		info, ok := professionalControlInfo(tt, label)
		if !ok {
			t.Fatalf("title bar is missing %q", label)
		}
		if info.Bounds.Y < 0 || info.Bounds.Y+info.Bounds.H > titleBarHeight+1 {
			t.Errorf("title bar control %q is outside the bar: %+v", label, info.Bounds)
		}
	}

	header := requireRect(t, tt, tr("Repository header"))
	if header.Y < titleBarHeight-1 || header.Y > titleBarHeight+1 {
		t.Errorf("repository header y = %v, want %v", header.Y, titleBarHeight)
	}
	if header.H < professionalHeaderHeight-1 || header.H > professionalHeaderHeight+1 {
		t.Errorf("repository header height = %v, want %v", header.H, professionalHeaderHeight)
	}
	var nav []ui.Rect
	for _, label := range []string{tr("Workspace"), tr("Changes"), tr("History")} {
		info, ok := professionalControlInfo(tt, label)
		if !ok || info.Disabled || info.Offscreen {
			t.Fatalf("toolbar control %q unavailable: %+v", label, info)
		}
		r := info.Bounds
		if r.H < professionalNavButtonHeight-1 || r.H > professionalNavButtonHeight+1 {
			t.Errorf("%s height = %v, want %v", label, r.H, professionalNavButtonHeight)
		}
		if r.W < professionalNavButtonMinWidth-1 || r.W > professionalNavButtonMaxWidth+1 {
			t.Errorf("%s width = %v, want %v..%v", label, r.W, professionalNavButtonMinWidth, professionalNavButtonMaxWidth)
		}
		if r.Y < header.Y || r.Y+r.H > header.Y+header.H+1 {
			t.Errorf("%s at %+v is outside the repository header %+v", label, r, header)
		}
		nav = append(nav, r)
	}
	for i := 1; i < len(nav); i++ {
		if nav[i].X < nav[i-1].X+nav[i-1].W-1 {
			t.Errorf("toolbar page buttons overlap: %+v and %+v", nav[i-1], nav[i])
		}
	}
	if !areaHasColor(tt, nav[1], theme.Accent) {
		t.Errorf("selected Changes button at %+v has no UGit blue fill", nav[1])
	}

	railLabels := []string{
		tr("Directory tree"), tr("Branches"), tr("Tags"), tr("Submodules"), tr("Search files"),
		tr("Navigation configuration"),
	}
	var rail []ui.Rect
	for i, label := range railLabels {
		info, ok := professionalControlInfo(tt, label)
		if !ok {
			t.Fatalf("activity rail is missing %q", label)
		}
		r := info.Bounds
		if r.W < professionalRailButtonSize-1 || r.W > professionalRailButtonSize+1 ||
			r.H < professionalRailButtonSize-1 || r.H > professionalRailButtonSize+1 {
			t.Errorf("rail button %q size = %+v, want %v", label, r, professionalRailButtonSize)
		}
		if r.X < 0 || r.X+r.W > professionalRailWidth+1 {
			t.Errorf("rail button %q is outside the %vpx rail: %+v", label, professionalRailWidth, r)
		}
		if center := r.X + r.W/2; center < 23.5 || center > 25.5 {
			t.Errorf("rail button %q center x = %v, want about 24.5", label, center)
		}
		if i == 0 {
			if center := r.Y + r.H/2; center < 134 || center > 136 {
				t.Errorf("first rail button center y = %v, want 135", center)
			}
		} else {
			previous := rail[i-1]
			if gap := (r.Y + r.H/2) - (previous.Y + previous.H/2); gap < 47 || gap > 49 {
				t.Errorf("rail buttons %q -> %q center gap = %v, want 48", railLabels[i-1], label, gap)
			}
		}
		rail = append(rail, r)
	}
	if _, ok := professionalControlInfo(tt, tr("More")); ok {
		t.Fatal("the activity rail still shows a More button")
	}

	status := requireRect(t, tt, tr("Status bar"))
	if status.H < professionalStatusBarHeight-1 || status.H > professionalStatusBarHeight+1 {
		t.Errorf("status bar height = %v, want %v", status.H, professionalStatusBarHeight)
	}
	if status.Y+status.H < 799 || status.Y+status.H > 801 {
		t.Errorf("status bar %+v is not anchored to the 800px window bottom", status)
	}
	settings := professionalButtonBounds(t, tt, tr("Settings"))
	if settings.Y+settings.H > status.Y+1 {
		t.Errorf("settings button %+v overlaps the status bar %+v", settings, status)
	}
	for _, label := range []string{tr("Appearance"), tr("Storage & cache")} {
		r := requireRect(t, tt, label)
		if r.Y < status.Y-1 || r.Y+r.H > status.Y+status.H+1 {
			t.Errorf("status control %q at %+v is outside the status bar %+v", label, r, status)
		}
	}

	clickProfessionalButton(t, tt, tr("History"))
	redraw()
	tt.Frame()
	finishFrames(tt)
	if got := s.activeApp().workspaceTab; got != sectionHistory {
		t.Fatalf("first History click opened section %d, want %d", got, sectionHistory)
	}

	clickProfessionalButton(t, tt, tr("Changes"))
	redraw()
	tt.Frame()
	clickProfessionalButton(t, tt, tr("Branches"))
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !s.activeApp().professionalAuxShown() {
		t.Fatal("Branches rail button did not open the auxiliary drawer")
	}
	if s.activeApp().workspaceTab != sectionChanges {
		t.Fatalf("opening Branches changed the main page to %d", s.activeApp().workspaceTab)
	}
	if _, ok := tt.Find(tr("Search branches")); !ok {
		t.Fatal("Branches drawer did not render the existing branch list")
	}
	clickProfessionalButton(t, tt, tr("History"))
	redraw()
	tt.Frame()
	if !s.activeApp().professionalAuxShown() {
		t.Fatal("switching to History closed the Branches drawer")
	}
	clickProfessionalButton(t, tt, tr("Branches"))
	redraw()
	tt.Frame()
	if s.activeApp().professionalAuxShown() {
		t.Fatal("second Branches click did not close the drawer")
	}

	if err := tt.Click(tr("Storage & cache")); err != nil {
		t.Fatalf("click Storage & cache: %v", err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !s.activeApp().settingsUI.open || s.activeApp().settingsUI.page != settingsPageCache {
		t.Fatalf("Storage & cache opened settings=%v page=%d", s.activeApp().settingsUI.open, s.activeApp().settingsUI.page)
	}
}

func TestParityShellTitleBarNavigation(t *testing.T) {
	s, tt, _, _ := newShellShot(t, true, defaultTheme)
	redraw()
	tt.Frame()
	finishFrames(tt)
	project := s.activeTab()

	if err := tt.Click(tr("Repositories")); err != nil {
		t.Fatalf("click Repositories: %v", err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if !s.activeTab().isHome() {
		t.Fatalf("Repositories did not activate the home tab: %v", s.tabTitles())
	}

	if err := tt.Click(project.title()); err != nil {
		t.Fatalf("click repository tab %q: %v", project.title(), err)
	}
	redraw()
	tt.Frame()
	finishFrames(tt)
	if s.activeTab() != project {
		t.Fatalf("repository tab did not return to %q: %v", project.title(), s.tabTitles())
	}
}

func TestParityShellCompactToolbarStaysReachable(t *testing.T) {
	_, tt, _, _ := newShellShot(t, true, defaultTheme)
	tt.Resize(700, 800)
	redraw()
	tt.Frame()
	finishFrames(tt)

	labels := []string{
		tr("Repository actions"), tr("Workspace"), tr("Changes"), tr("History"), tr("Switch branch"),
		tr("Fetch"), tr("Pull"), tr("Push"), tr("Show in file manager"), tr("Terminal"),
		tr("Open branch comparison"), tr("More actions"),
	}
	first := professionalButtonBounds(t, tt, labels[0])
	rowY := first.Y + first.H/2
	previousRight := float32(-1)
	for _, label := range labels {
		bounds := professionalButtonBounds(t, tt, label)
		if bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > 700 || bounds.Y+bounds.H > 800 {
			t.Errorf("%s is outside the compact window: %+v", label, bounds)
		}
		if center := bounds.Y + bounds.H/2; center < rowY-1 || center > rowY+1 {
			t.Errorf("%s left the single toolbar row: center=%v want=%v", label, center, rowY)
		}
		if previousRight >= 0 && bounds.X < previousRight-0.5 {
			t.Errorf("%s overlaps the previous toolbar control: x=%v previous right=%v", label, bounds.X, previousRight)
		}
		previousRight = bounds.X + bounds.W
	}
}

func TestParityShellChineseNavigationAndRailConfiguration(t *testing.T) {
	beforeLanguage := currentLanguage
	t.Cleanup(func() { currentLanguage = beforeLanguage })
	currentLanguage = "zh-Hans"
	opener, root := parityShellSource(t)
	s, tt, _, _, project := newParityShellFixture(t, opener, root, 1280, 800)
	t.Cleanup(s.shutdown)

	if got := tr("Changes navigation"); got != "变更" {
		t.Fatalf("Chinese Changes navigation label = %q, want 变更", got)
	}
	clickProfessionalButton(t, tt, tr("Changes navigation"))
	redraw()
	tt.Frame()
	finishFrames(tt)
	if project.app.workspaceTab != sectionChanges {
		t.Fatalf("Changes navigation opened section %d, want %d", project.app.workspaceTab, sectionChanges)
	}

	tabsBefore := len(s.tabs)
	clickProfessionalButton(t, tt, tr("Navigation configuration"))
	redraw()
	tt.Frame()
	finishFrames(tt)
	if _, ok := tt.AccessByRole(ui.RoleDialog, tr("Navigation configuration")); !ok || s.activeTab() != project || len(s.tabs) != tabsBefore {
		t.Fatal("navigation choices did not open on the original repository tab")
	}
	clickProfessionalButton(t, tt, tr("Workspace settings"))
	redraw()
	tt.Frame()
	finishFrames(tt)
	settings := s.settingsTab()
	if settings == nil || settings == project || s.activeTab() != settings || len(s.tabs) != tabsBefore+1 {
		t.Fatalf("navigation configuration did not activate one Settings tab: active=%v settings=%v tabs=%d",
			s.activeTab(), settings, len(s.tabs))
	}
	if settings.repository() || settings.app.settingsTab == nil || s.indexOf(project) < 0 {
		t.Fatal("navigation configuration replaced the repository instead of opening a real Settings tab")
	}
	if !settings.app.settingsUI.open || settings.app.settingsUI.page != settingsPageWorkspace {
		t.Fatalf("navigation configuration opened settings=%v page=%d",
			settings.app.settingsUI.open, settings.app.settingsUI.page)
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, tr("Search settings")); !ok {
		t.Fatal("navigation configuration did not render the Settings page")
	}
}

func TestParityShellScreenshots(t *testing.T) {
	dir := os.Getenv("MYGO_SHOTS")
	if dir == "" {
		t.Skip("set MYGO_SHOTS to a directory to write parity shell screenshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	beforeLanguage := currentLanguage
	currentLanguage = "zh-Hans"
	t.Cleanup(func() { currentLanguage = beforeLanguage })

	opener, root := parityShellSource(t)
	s, tt, updated, home, project := newParityShellFixture(t, opener, root, 1864, 1050)
	t.Cleanup(s.shutdown)
	shot := func(name string) {
		redraw()
		tt.Frame()
		finishFrames(tt)
		saveScreenshot(t, dir, name, tt)
	}

	s.activate(s.indexOf(home))
	updated.pump(t, tt, "parity home screenshot", func() bool { return s.activeTab() == home })
	shot("parity-shell-zh-dark-home")

	if err := tt.Click(tr("Open repository")); err != nil {
		t.Fatalf("open repository manager: %v", err)
	}
	updated.pump(t, tt, "parity repository manager screenshot", func() bool {
		return home.app.professionalHomeManagerOpen
	})
	shot("parity-shell-zh-dark-repositories")

	s.activate(s.indexOf(project))
	updated.pump(t, tt, "parity repository tab", func() bool { return s.activeTab() == project })
	clickProfessionalButton(t, tt, tr("Workspace"))
	updated.pump(t, tt, "parity workspace screenshot", func() bool {
		workspace := project.app.professionalWorkspace
		return project.app.workspaceTab == sectionCode && workspace.active && workspace.loaded && !workspace.loading
	})
	shot("parity-shell-zh-dark-workspace")

	clickProfessionalButton(t, tt, tr("Changes navigation"))
	updated.pump(t, tt, "parity changes screenshot", func() bool {
		return project.app.workspaceTab == sectionChanges && !project.app.diffLoading
	})
	shot("parity-shell-zh-dark-changes")

	clickProfessionalButton(t, tt, tr("History"))
	updated.pump(t, tt, "parity history screenshot", func() bool {
		selected := commitHashAt(project.app.visibleCommits(), project.app.selectedCommit)
		return project.app.workspaceTab == sectionHistory && selected != "" &&
			project.app.commitFilesHash == selected && !project.app.commitFilesLoading &&
			len(project.app.commitFiles) > 0
	})
	shot("parity-shell-zh-dark-history")

	clickProfessionalButton(t, tt, tr("Branches"))
	updated.pump(t, tt, "parity branches drawer screenshot", func() bool {
		return project.app.professionalAuxShown()
	})
	if project.app.workspaceTab != sectionHistory {
		t.Fatalf("opening Branches left History for section %d", project.app.workspaceTab)
	}
	shot("parity-shell-zh-dark-branches")
}
