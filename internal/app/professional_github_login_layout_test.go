package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/app/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalGitHubLoginButtonAndDialogLayout(t *testing.T) {
	previous := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = previous })
	a := newApp(fakeOpener{})
	a.clonePicker.source = "cli/github"
	tester := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Text("Sign in to github.com to access your repositories").Style(s.Grow(1), s.MinWidth(0))
			a.professionalGitHubLoginButtonWith(professionalGitHubLoginFake{}, func() {}, func(string) {})
		})
	}, 640, 600)
	t.Cleanup(tester.Close)
	tester.Frame()
	finishFrames(tester)
	button, ok := tester.AccessNamed("Sign in")
	if !ok || button.Offscreen || button.Bounds.W != 120 || button.Bounds.H != 25 {
		t.Fatalf("login button should be 120 by 25: %+v", button)
	}
	label, ok := tester.Find("Sign in to github.com to access your repositories")
	if !ok || label.Y+label.H/2 < button.Bounds.Y+button.Bounds.H/2-3 || label.Y+label.H/2 > button.Bounds.Y+button.Bounds.H/2+3 || button.Bounds.X < label.X+label.W {
		t.Fatalf("login button is not on the right of the label: label=%+v button=%+v", label, button)
	}
	if err := tester.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	finishFrames(tester)
	checkButtons := func() {
		t.Helper()
		if _, ok := tester.AccessByRole(ui.RoleDialog, "Sign in with your browser"); !ok ||
			!tester.HasExactText("github.com requires authentication through your browser.") {
			t.Fatal("confirmation must explain browser sign-in")
		}
		cancel, cancelOK := tester.AccessByRole(ui.RoleButton, "Cancel")
		// The trigger and the confirmation now have the same short label.
		var login ui.AccessInfo
		loginOK := false
		for _, node := range tester.AccessAll() {
			if node.Role == ui.RoleButton && node.Name == "Sign in" && node.ID != button.ID {
				login, loginOK = node, true
				break
			}
		}
		if !cancelOK || !loginOK || cancel.Offscreen || login.Offscreen || cancel.Bounds.H != 30 || login.Bounds.H != 30 ||
			cancel.Bounds.X+cancel.Bounds.W > login.Bounds.X || cancel.Bounds.Y != login.Bounds.Y {
			t.Fatalf("dialog actions are not aligned: cancel=%+v login=%+v", cancel, login)
		}
	}
	checkButtons()
	tester.Resize(340, 600)
	tester.Frame()
	finishFrames(tester)
	checkButtons()
}

func TestProfessionalGitHubLoginUsesCatalogTranslations(t *testing.T) {
	if got := i18n.Tr("Sign in", "zh-Hans"); got != "登录" {
		t.Fatalf("short GitHub confirmation label = %q", got)
	}
	for _, language := range []string{"zh-Hans", "zh-Hant", "ja", "ko", "es", "fr"} {
		for _, message := range []string{
			"Sign in with your browser", "github.com requires authentication through your browser.",
			"Waiting for GitHub authorization…", "Device code", "Open github.com/login/device",
			"Sign in to github.com to access your repositories", "Sign in",
			"GitHub CLI manages its own credentials. If the system credential store is unavailable, it may save a token in plain text.",
		} {
			if translated := i18n.Tr(message, language); translated == "" || translated == message {
				t.Errorf("%s translation for %q = %q", language, message, translated)
			}
		}
	}
}
