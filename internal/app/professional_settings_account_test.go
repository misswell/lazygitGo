package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func professionalAccountSettingsFixture(t *testing.T, accounts []hostingAccount) (*app, *ui.Tester) {
	t.Helper()
	return professionalAccountSettingsFixtureAtWidth(t, accounts, 1024)
}

func professionalAccountSettingsFixtureAtWidth(t *testing.T, accounts []hostingAccount, width int) (*app, *ui.Tester) {
	t.Helper()
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	root := t.TempDir()
	snapshot := screenshotSnapshot()
	snapshot.Root = root
	// These tests exercise explicit bindings without auto-detecting a host.
	snapshot.Remotes = nil
	shell, tester, updates, _, project := newParityShellFixture(t, screenshotOpener{snapshot: snapshot}, root, width, 660)
	t.Cleanup(shell.shutdown)
	project.app.settings.HostingAccounts = accounts
	project.app.settings.Language = "en"
	shell.settings.Language = "en"
	currentLanguage = "en"
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	shell.applyPending()
	updates.pump(t, tester, "account settings", func() bool { return shell.settingsTab() != nil && shell.activeTab() == shell.settingsTab() })
	page := shell.settingsTab().app
	page.sshSecretBackend = &fakeSSHKeychain{}
	redraw()
	tester.Frame()
	finishFrames(tester)
	return page, tester
}

func TestProfessionalSettingsAccountColumnsAndRealPlatforms(t *testing.T) {
	accounts := []hostingAccount{
		{ID: "personal", Name: "Personal", Provider: hostingProviderGitHub, URL: "https://github.com"},
		{ID: "team", Name: "Team", Provider: hostingProviderGitLab, URL: "https://git.example.org"},
	}
	_, tester := professionalAccountSettingsFixture(t, accounts)
	first := professionalButtonBounds(t, tester, "Account")
	platform := professionalButtonBounds(t, tester, "github.com")
	if absF(first.X-20) > 2 || absF(first.Y-59) > 2 || absF(first.W-150) > 2 || absF(first.H-36) > 2 {
		t.Fatalf("primary column geometry = %+v", first)
	}
	if absF(platform.X-210) > 2 || absF(platform.Y-59) > 2 || absF(platform.W-150) > 2 || absF(platform.H-36) > 2 {
		t.Fatalf("platform column geometry = %+v", platform)
	}
	if !tester.HasText("Personal") || tester.HasText("Team") {
		t.Fatalf("wrong selected platform: %q", tester.Texts())
	}
	if err := tester.Click("git.example.org"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !tester.HasText("Team") || tester.HasText("Personal") {
		t.Fatalf("platform selection did not filter actual profiles: %q", tester.Texts())
	}
	if _, ok := tester.AccessByRole(ui.RoleTextField, "Search settings"); !ok {
		t.Fatal("settings search disappeared")
	}
}

func TestProfessionalSettingsAccountAddOpensRealEditor(t *testing.T) {
	page, tester := professionalAccountSettingsFixture(t, nil)
	if !tester.HasText("No Git hosts yet") {
		t.Fatal("empty account state missing")
	}
	if err := tester.Click("Add a Git host"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !page.hostingAccess.open || !page.hostingAccess.editing || page.hostingAccess.profileID != "" || len(page.settings.HostingAccounts) != 0 {
		t.Fatal("add did not open the actual empty hosting editor")
	}
}

func TestProfessionalSettingsAccountAddGitHubFeedsCloneWithoutRebinding(t *testing.T) {
	existing := hostingAccount{ID: "work", Name: "Work", Provider: hostingProviderGitLab, URL: "https://gitlab.com"}
	page, tester := professionalAccountSettingsFixture(t, []hostingAccount{existing})
	page.pathUserData = t.TempDir()
	key := hostingBindingKey(page.remoteWebRepositoryKey())
	bound := hostingBinding{ProfileID: existing.ID, Project: "team/repo"}
	page.settings.HostingBindings = map[string]hostingBinding{key: bound}
	redraw()
	tester.Frame()
	finishFrames(tester)
	clickProfessionalButton(t, tester, "gitlab.com")
	tester.Resize(1280, 1000)
	finishFrames(tester)
	if !tester.HasText("Work") {
		t.Fatal("resizing reset the selected platform")
	}
	clickProfessionalButton(t, tester, "Add a Git host")
	finishFrames(tester)
	if page.hostingAccess.provider != hostingProviderGitLab || page.hostingAccess.url != existing.URL ||
		page.hostingAccess.repoKey != "" || page.hostingAccess.profileID != "" || page.hostingAccess.project != "" {
		t.Fatal("add must start a global draft for the selected platform")
	}
	for _, label := range []string{"Hosting provider", "GitHub"} {
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		finishFrames(tester)
	}
	if page.hostingAccess.provider != hostingProviderGitHub || page.hostingAccess.url != "https://github.com" {
		t.Fatal("switching to GitHub kept the previous platform's address")
	}
	if err := tester.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	finishFrames(tester)
	if page.hostingAccess.editing || len(page.settings.HostingAccounts) != 2 || page.settings.HostingBindings[key] != bound {
		t.Fatal("saving the new platform must leave the repository binding unchanged")
	}
	saved := page.hostingAccess.profileID
	source, found := page.professionalGitHubSource(page.professionalPublicGitHubSource())
	if !found || saved == "" || source.key != saved || source.account.ID != saved {
		t.Fatal("the new GitHub profile is missing from the professional clone source list")
	}
	if err := tester.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	finishFrames(tester)
	if page.hostingAccess.open || !tester.HasText(source.account.Name) || tester.HasText("Work") {
		t.Fatal("returning from Save did not select the saved GitHub platform")
	}
}

func TestProfessionalSettingsAccountUseAlreadyBoundDoesNotUnbind(t *testing.T) {
	account := hostingAccount{ID: "work", Name: "Work", Provider: hostingProviderGitHub, URL: "https://github.com"}
	page, tester := professionalAccountSettingsFixture(t, []hostingAccount{account})
	key := hostingBindingKey(page.remoteWebRepositoryKey())
	bound := hostingBinding{ProfileID: account.ID, Project: "team/repo"}
	page.settings.HostingBindings = map[string]hostingBinding{key: bound}
	redraw()
	tester.Frame()
	finishFrames(tester)
	clickProfessionalButton(t, tester, "Use configuration Work")
	finishFrames(tester)
	if page.settings.HostingBindings[key] != bound {
		t.Fatal("using the active profile disabled or replaced its project binding")
	}
}

func TestProfessionalSettingsAccountEditUsesSavedProfile(t *testing.T) {
	accounts := []hostingAccount{{ID: "team", Name: "Team", Provider: hostingProviderGitLab, URL: "https://git.example.org"}}
	page, tester := professionalAccountSettingsFixture(t, accounts)
	if err := tester.Click("git.example.org"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Edit configuration Team"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !page.hostingAccess.open || !page.hostingAccess.editing || page.hostingAccess.profileID != "team" {
		t.Fatal("edit did not open the selected saved profile")
	}
	if err := tester.Click("Close editor and return to configurations"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if len(page.settings.HostingAccounts) != 1 || page.settings.HostingAccounts[0].Name != "Team" {
		t.Fatal("closing edit changed the profile")
	}
}

func TestProfessionalSettingsAccountSwitchUsesRepositoryBinding(t *testing.T) {
	accounts := []hostingAccount{{ID: "team", Name: "Team", Provider: hostingProviderGitLab, URL: "https://git.example.org"}}
	page, tester := professionalAccountSettingsFixture(t, accounts)
	if err := tester.Click("git.example.org"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Use configuration Team"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	binding, ok := page.hostingBindingForRepository(page.remoteWebRepositoryKey())
	if !ok || binding.ProfileID != "team" {
		t.Fatalf("repository binding = %+v, found=%v", binding, ok)
	}
}

func TestProfessionalSettingsAccountDeleteCanBeCanceled(t *testing.T) {
	accounts := []hostingAccount{{ID: "team", Name: "Team", Provider: hostingProviderGitLab, URL: "https://git.example.org"}}
	page, tester := professionalAccountSettingsFixture(t, accounts)
	if err := tester.Click("git.example.org"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Delete configuration Team"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.confirm == nil {
		t.Fatal("delete did not request confirmation")
	}
	if err := tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.confirm != nil || len(page.settings.HostingAccounts) != 1 || page.settings.HostingAccounts[0].ID != "team" {
		t.Fatal("cancel deleted or changed the saved profile")
	}
}

func TestProfessionalSettingsAccountNarrowSearchNavigation(t *testing.T) {
	page, tester := professionalAccountSettingsFixtureAtWidth(t, nil, 680)
	for _, label := range []string{"Account", "github.com", "Add a Git host"} {
		info, ok := professionalControlInfo(tester, label)
		if !ok || info.Offscreen || info.Bounds.W <= 0 {
			t.Fatalf("narrow control %q unavailable: %+v", label, info)
		}
	}
	if err := tester.Click("Search settings"); err != nil {
		t.Fatal(err)
	}
	tester.Type("font size")
	redraw()
	tester.Frame()
	finishFrames(tester)
	if err := tester.Click("Interface font size — Text & fonts"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if page.settingsTab.category != settingsTabCategoryAppearance || page.settingsUI.page != settingsPageTypography {
		t.Fatal("search did not navigate out of account settings")
	}
}

func TestProfessionalSettingsAccountWideSpacingAndAddRow(t *testing.T) {
	_, tester := professionalAccountSettingsFixtureAtWidth(t, nil, 1280)
	search, ok := tester.AccessByRole(ui.RoleTextField, "Search settings")
	if !ok || absF(search.Bounds.X-400) > 1.5 || absF(search.Bounds.Y-59) > 1.5 {
		t.Fatalf("search should start after both account rails: %+v", search.Bounds)
	}
	for _, column := range []struct {
		x    float32
		rows []string
	}{
		{20, []string{"Account", "Git", "SSH keys"}},
		{210, []string{"github.com", "gitlab.com", "bitbucket.org"}},
	} {
		for i, label := range column.rows {
			rect := professionalButtonBounds(t, tester, label)
			if absF(rect.X-column.x) > 1.5 || absF(rect.Y-float32(59+i*43)) > 1.5 ||
				absF(rect.W-150) > 1.5 || absF(rect.H-36) > 1.5 {
				t.Fatalf("account row %q = %+v, want 150×36 with 7px gaps", label, rect)
			}
		}
	}
	domain := professionalButtonBounds(t, tester, "github.com")
	add := professionalButtonBounds(t, tester, "Add a Git host")
	details := professionalButtonBounds(t, tester, "Git hosting settings")
	gap := details.Y - (search.Bounds.Y + search.Bounds.H)
	if gap < 12 || gap > 16 {
		t.Fatalf("search-to-details gap = %v, want 12–16", gap)
	}
	if absF(add.X-domain.X) > 1.5 || absF(add.W-domain.W) > 1.5 || absF(add.W-150) > 1.5 || absF(add.H-32) > 1.5 || absF(add.Y-188) > 1.5 {
		t.Fatalf("add row = %+v, domain = %+v; want aligned 150×32", add, domain)
	}
	if err := tester.Click("Add a Git host"); err != nil {
		t.Fatal(err)
	}
}

func TestProfessionalSettingsAccountEmptySelectedHostOffersRealAdd(t *testing.T) {
	accounts := []hostingAccount{{ID: "team", Name: "Team", Provider: hostingProviderGitLab, URL: "https://git.example.org"}}
	page, tester := professionalAccountSettingsFixture(t, accounts)
	if !tester.HasText("No configurations for this host") || tester.HasText("No Git hosts yet") || tester.HasText("Team") {
		t.Fatalf("empty selected host is misleading: %q", tester.Texts())
	}
	if err := tester.Click("Add Git host"); err != nil {
		t.Fatal(err)
	}
	redraw()
	tester.Frame()
	finishFrames(tester)
	if !page.hostingAccess.open || !page.hostingAccess.editing || page.hostingAccess.profileID != "" || len(page.settings.HostingAccounts) != 1 {
		t.Fatal("empty host add did not open the real editor without changing profiles")
	}
}

func TestProfessionalSettingsAccountNarrowEmptyActionsFit(t *testing.T) {
	_, tester := professionalAccountSettingsFixtureAtWidth(t, nil, 680)
	for _, label := range []string{"github.com", "Add a Git host", "Add Git host"} {
		info, ok := professionalControlInfo(tester, label)
		if !ok || info.Offscreen || info.Bounds.W <= 0 || info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > 681 {
			t.Fatalf("narrow account control %q is clipped: found=%v info=%+v", label, ok, info)
		}
	}
}
