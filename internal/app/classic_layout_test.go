package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func classicLayoutHasButton(tester *ui.Tester, label string) bool {
	for _, role := range []ui.AccessRole{ui.RoleButton, ui.RoleMenuButton} {
		if _, ok := tester.AccessByRole(role, label); ok {
			return true
		}
	}
	return false
}

func TestClassicLayout(t *testing.T) {
	h := menuTestApp(t)
	dir := t.TempDir()
	h.app.pathUserData = dir

	if h.app.settings.ClassicLayout {
		t.Fatal("Classic layout must be off by default")
	}
	if !h.app.professionalShellActive() {
		t.Fatal("the professional layout must be the default")
	}
	if _, ok := h.tester.Find("Collapse workspace sidebar"); ok {
		t.Fatal("the professional layout showed the classic workspace sidebar")
	}
	if !classicLayoutHasButton(h.tester, "Repository actions") {
		t.Fatalf("the professional repository header is missing: %q", h.texts())
	}

	h.tester.Key(ui.Ctrl, ui.KeyComma)
	h.refresh()
	if !h.app.settingsUI.open {
		t.Fatal("Settings did not open from the keyboard")
	}
	if err := h.tester.Click("Layout & density settings"); err != nil {
		t.Fatalf("open Layout & density settings: %v", err)
	}
	h.refresh()
	if !h.tester.HasText("Classic layout") {
		t.Fatalf("Layout settings do not show Classic layout: %q", h.texts())
	}
	if _, ok := h.tester.AccessByRole(ui.RoleSwitch, "Classic layout"); !ok {
		t.Fatal("Classic layout switch is missing")
	}
	if err := h.tester.Click("Classic layout"); err != nil {
		t.Fatalf("turn on Classic layout: %v", err)
	}
	h.refresh()
	if !h.app.settings.ClassicLayout {
		t.Fatal("turning on Classic layout did not update the setting")
	}
	if h.app.professionalShellActive() {
		t.Fatal("the professional shell stayed active with Classic layout on")
	}
	if !loadAppSettings(dir).ClassicLayout {
		t.Fatal("Classic layout was not saved")
	}
	if err := h.tester.Click("Done"); err != nil {
		t.Fatalf("close Settings: %v", err)
	}
	h.refresh()
	if _, ok := h.tester.Find("Collapse workspace sidebar"); !ok {
		t.Fatalf("the classic workspace sidebar is missing: %q", h.texts())
	}
	if classicLayoutHasButton(h.tester, "Repository actions") {
		t.Fatal("the professional repository header stayed visible in Classic layout")
	}

	restarted := newApp(fakeOpener{})
	restarted.pathUserData = dir
	restarted.loadSettings()
	if !restarted.settings.ClassicLayout {
		t.Fatal("Classic layout did not survive a restart")
	}

	h.tester.Key(ui.Ctrl, ui.KeyComma)
	h.refresh()
	if !h.app.settingsUI.open {
		t.Fatal("Settings did not reopen")
	}
	if !h.tester.HasText("Classic layout") {
		if err := h.tester.Click("Layout & density settings"); err != nil {
			t.Fatalf("reopen Layout & density settings: %v", err)
		}
		h.refresh()
	}
	if err := h.tester.Click("Classic layout"); err != nil {
		t.Fatalf("turn off Classic layout: %v", err)
	}
	h.refresh()
	if h.app.settings.ClassicLayout {
		t.Fatal("turning off Classic layout did not update the setting")
	}
	if !h.app.professionalShellActive() {
		t.Fatal("the professional shell did not return after turning Classic layout off")
	}
	if loadAppSettings(dir).ClassicLayout {
		t.Fatal("turning off Classic layout was not saved")
	}
	if err := h.tester.Click("Done"); err != nil {
		t.Fatalf("close Settings after turning Classic layout off: %v", err)
	}
	h.refresh()
	if _, ok := h.tester.Find("Collapse workspace sidebar"); ok {
		t.Fatal("the classic workspace sidebar stayed visible after turning Classic layout off")
	}
	if !classicLayoutHasButton(h.tester, "Repository actions") {
		t.Fatalf("the professional repository header did not return: %q", h.texts())
	}
}
