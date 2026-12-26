package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalControlInfo(tester *ui.Tester, label string) (ui.AccessInfo, bool) {
	for _, role := range []ui.AccessRole{ui.RoleButton, ui.RoleMenuButton} {
		if info, ok := tester.AccessByRole(role, label); ok {
			return info, true
		}
	}
	return ui.AccessInfo{}, false
}

func clickProfessionalButton(t *testing.T, tester *ui.Tester, label string) {
	t.Helper()
	info, ok := professionalControlInfo(tester, label)
	if !ok || info.Disabled || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("button %q is unavailable: found=%v disabled=%v bounds=%+v", label, ok, info.Disabled, info.Bounds)
	}
	tester.ClickAt(ui.Point{
		X: info.Bounds.X + info.Bounds.W/2,
		Y: info.Bounds.Y + info.Bounds.H/2,
	})
	tester.Frame()
}

func professionalButtonBounds(t *testing.T, tester *ui.Tester, label string) ui.Rect {
	t.Helper()
	info, ok := professionalControlInfo(tester, label)
	if !ok || info.Disabled || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("button %q is not visible: found=%v disabled=%v offscreen=%v bounds=%+v",
			label, ok, info.Disabled, info.Offscreen, info.Bounds)
	}
	return info.Bounds
}

func TestProfessionalHeaderUsesHistoryAndPreservesAuxiliaryPanel(t *testing.T) {
	h := menuTestApp(t)
	h.app.settings.CommitsAsHistory = false
	h.app.setWorkspaceTab(sectionChanges)
	h.refresh()

	if !h.app.professionalShellActive() {
		t.Fatal("normal Git repository did not use the professional shell")
	}

	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	if h.app.workspaceTab != sectionHistory {
		t.Fatalf("first History click opened section %d, want History (%d)", h.app.workspaceTab, sectionHistory)
	}

	clickProfessionalButton(t, h.tester, "Changes")
	h.refresh()
	if h.app.workspaceTab != sectionChanges {
		t.Fatalf("Changes button opened section %d", h.app.workspaceTab)
	}

	clickProfessionalButton(t, h.tester, "Branches")
	h.refresh()
	if h.app.workspaceTab != sectionChanges {
		t.Fatalf("opening the branches panel changed the main page to %d", h.app.workspaceTab)
	}
	if h.app.professional.auxPanel != professionalAuxBranches || !h.app.professionalAuxShown() {
		t.Fatalf("branches panel state = %v, shown=%v", h.app.professional.auxPanel, h.app.professionalAuxShown())
	}
	if _, ok := h.tester.Find("Search branches"); !ok {
		t.Fatal("branches auxiliary panel did not render the existing branch list")
	}

	clickProfessionalButton(t, h.tester, "History")
	h.refresh()
	if h.app.workspaceTab != sectionHistory {
		t.Fatalf("History after opening branches went to section %d", h.app.workspaceTab)
	}
	if h.app.professional.auxPanel != professionalAuxBranches || !h.app.professionalAuxShown() {
		t.Fatal("switching between Changes and History dropped the branches panel")
	}
	if _, ok := h.tester.Find("Search branches"); !ok {
		t.Fatal("branches auxiliary panel disappeared after switching main pages")
	}

	clickProfessionalButton(t, h.tester, "Branches")
	h.refresh()
	if h.app.professional.auxPanel != professionalAuxNone {
		t.Fatalf("second Branches click left panel %v open", h.app.professional.auxPanel)
	}
	if h.app.workspaceTab != sectionHistory {
		t.Fatalf("closing branches changed main page to %d", h.app.workspaceTab)
	}
}

func TestProfessionalMoreMenuOpensOriginalPages(t *testing.T) {
	h := menuTestApp(t)
	h.app.showCommandPalette = func() {}
	h.app.setWorkspaceTab(sectionChanges)
	h.refresh()

	for _, label := range []string{"Command Palette", "Refresh", "Open in editor", "Theme"} {
		if _, ok := professionalControlInfo(h.tester, label); ok {
			t.Errorf("%q remained a direct header action", label)
		}
	}
	for _, label := range []string{"Show in file manager", "Terminal", "Open branch comparison", "More actions"} {
		professionalButtonBounds(t, h.tester, label)
	}

	originalReveal := revealCodeItemInFolder
	t.Cleanup(func() { revealCodeItemInFolder = originalReveal })
	revealed := ""
	revealCodeItemInFolder = func(path string) { revealed = path }
	clickProfessionalButton(t, h.tester, "Show in file manager")
	if revealed != h.app.snapshot.Root {
		t.Fatalf("folder button revealed %q, want %q", revealed, h.app.snapshot.Root)
	}

	clickProfessionalButton(t, h.tester, "More actions")
	h.tester.Frame()
	h.requireMenuLabels(t, "Command Palette", "Refresh", "Open in editor", "Theme", "Stash")
	h.chooseMenuItem(t, "Stash")
	h.refresh()
	if h.app.workspaceTab != sectionStash {
		t.Fatalf("More > Stash opened section %d", h.app.workspaceTab)
	}
}

func TestProfessionalRailNavigationConfigurationOpensWorkspaceSettings(t *testing.T) {
	h := menuTestApp(t)
	h.app.setWorkspaceTab(sectionChanges)
	h.refresh()

	if _, ok := professionalControlInfo(h.tester, "More"); ok {
		t.Fatal("the activity rail still shows its removed More button")
	}
	clickProfessionalButton(t, h.tester, "Navigation configuration")
	h.refresh()
	if _, ok := h.tester.AccessByRole(ui.RoleDialog, "Navigation configuration"); !ok || h.app.settingsUI.open {
		t.Fatal("navigation choices must open over the repository")
	}
	clickProfessionalButton(t, h.tester, "Workspace settings")
	h.refresh()
	if !h.app.settingsUI.open || h.app.settingsUI.page != settingsPageWorkspace {
		t.Fatalf("navigation configuration opened settings=%v page=%d",
			h.app.settingsUI.open, h.app.settingsUI.page)
	}
}

func TestProfessionalNoRemoteHeaderActions(t *testing.T) {
	h, _ := menuTestAppWithCalls(t)
	h.app.setWorkspaceTab(sectionChanges)
	h.app.snapshot.Remotes = nil
	h.app.repositoryDetailsLoading = false
	h.refresh()

	check, ok := professionalControlInfo(h.tester, "Check for updates")
	if !ok || !check.Disabled || check.Offscreen || check.Bounds.W <= 0 || check.Bounds.H <= 0 {
		t.Fatalf("Check for updates is not a visible disabled button: found=%v info=%+v", ok, check)
	}
	if danger := themeForSettings(h.app.settings, false).Danger; rectHasColor(h.tester, tr("Check for updates"), danger) {
		t.Fatal("Check for updates still uses the danger red face")
	}

	update, ok := professionalControlInfo(h.tester, "Update")
	if !ok || !update.Disabled || update.Offscreen || update.Bounds.W <= 0 || update.Bounds.H <= 0 {
		t.Fatalf("Update is not a visible disabled button: found=%v info=%+v", ok, update)
	}
	options, ok := professionalControlInfo(h.tester, "Pull options")
	if !ok || !options.Disabled || options.Offscreen {
		t.Fatalf("Update dropdown is not disabled: found=%v info=%+v", ok, options)
	}
	for _, removed := range []string{"Fetch", "Pull", "Push"} {
		if _, ok := professionalControlInfo(h.tester, removed); ok {
			t.Errorf("no-remote header still shows %q", removed)
		}
	}

	publish, ok := professionalControlInfo(h.tester, "Publish repository")
	if !ok || publish.Disabled || publish.Offscreen || publish.Bounds.W <= 0 || publish.Bounds.H <= 0 {
		t.Fatalf("Publish repository is not a visible enabled button: found=%v info=%+v", ok, publish)
	}
	clickProfessionalButton(t, h.tester, "Publish repository")
	h.refresh()
	if !h.app.showRemoteForm {
		t.Fatal("Publish repository did not open the new remote configuration")
	}
}

func TestProfessionalToolbarClicksAndCompactHeaderStayReachable(t *testing.T) {
	t.Run("Compare", func(t *testing.T) {
		h, _ := menuTestAppWithCalls(t)
		h.app.setWorkspaceTab(sectionChanges)
		h.refresh()

		clickProfessionalButton(t, h.tester, "Open branch comparison")
		h.refresh()
		if h.app.workspaceTab != sectionCompare {
			t.Fatalf("Compare button opened section %d", h.app.workspaceTab)
		}
	})

	t.Run("Compact header", func(t *testing.T) {
		h, _ := menuTestAppWithCalls(t)
		h.app.setWorkspaceTab(sectionChanges)
		h.tester.Resize(700, 800)
		h.refresh()

		labels := []string{
			"Repository actions", "Workspace", "Changes", "History", "Switch branch",
			"Fetch", "Pull", "Push", "Show in file manager", "Terminal", "Open branch comparison", "More actions",
		}
		first := professionalButtonBounds(t, h.tester, labels[0])
		rowY := first.Y + first.H/2
		previousRight := float32(-1)
		for _, label := range labels {
			bounds := professionalButtonBounds(t, h.tester, label)
			if bounds.X < 0 || bounds.Y < 0 || bounds.X+bounds.W > 700 || bounds.Y+bounds.H > 800 {
				t.Errorf("%s is outside the compact window: %+v", label, bounds)
			}
			if center := bounds.Y + bounds.H/2; center < rowY-1 || center > rowY+1 {
				t.Errorf("%s left the single header row: center=%v want=%v", label, center, rowY)
			}
			if previousRight >= 0 && bounds.X < previousRight-0.5 {
				t.Errorf("%s overlaps the previous header control: x=%v previous right=%v", label, bounds.X, previousRight)
			}
			previousRight = bounds.X + bounds.W
		}
	})

	t.Run("Fetch", func(t *testing.T) {
		h, calls := menuTestAppWithCalls(t)
		h.app.setWorkspaceTab(sectionChanges)
		h.refresh()

		clickProfessionalButton(t, h.tester, "Fetch")
		h.waitFor(t, "fetch from the professional toolbar to finish", func() bool {
			return calls.has("fetch") && !h.app.actionBusy
		})
		h.refresh()

		clickProfessionalButton(t, h.tester, "Open branch comparison")
		h.refresh()
		if h.app.workspaceTab != sectionCompare {
			t.Fatalf("Compare button after fetch opened section %d", h.app.workspaceTab)
		}
	})
}

func TestProfessionalAuxStateAvoidsDuplicateMainPage(t *testing.T) {
	a := &app{settings: appSettings{VisibleSections: slices.Clone(workspaceSectionIDs)}}
	a.workspaceTab = sectionChanges
	a.toggleProfessionalAux(professionalAuxBranches)
	if a.workspaceTab != sectionChanges || !a.professionalAuxShown() {
		t.Fatalf("opening branches changed main page=%d shown=%v", a.workspaceTab, a.professionalAuxShown())
	}
	a.workspaceTab = sectionBranches
	if a.professionalAuxShown() {
		t.Fatal("branches panel would mount a second copy of the Branches page")
	}
	a.leaveProfessionalAuxForPage(sectionBranches)
	if a.professional.auxPanel != professionalAuxNone {
		t.Fatalf("opening the Branches page kept auxiliary panel %v", a.professional.auxPanel)
	}
}

func TestProfessionalHeaderDensityBreakpoints(t *testing.T) {
	for _, test := range []struct {
		width float32
		want  int
	}{
		{1200, professionalHeaderWide},
		{900, professionalHeaderCompact},
		{600, professionalHeaderNarrow},
	} {
		if got := professionalHeaderDensityForWidth(test.width); got != test.want {
			t.Errorf("width %v density = %d, want %d", test.width, got, test.want)
		}
	}
}
