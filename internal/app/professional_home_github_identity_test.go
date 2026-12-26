package app

import (
	"errors"
	"strings"
	"testing"
)

func TestProfessionalGitHubSavedCredentialFailureDoesNotUseCLI(t *testing.T) {
	calls := make(chan struct{}, 2)
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories {
		calls <- struct{}{}
		return &fakeHost{err: errors.New("network unavailable")}
	}
	t.Cleanup(func() { newHostingRepositories = before })
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.sshSecretBackend = &fakeSSHKeychain{fail: true}
	h.app.settings.HostingAccounts = []hostingAccount{{ID: "saved", Name: "Saved", Provider: hostingProviderGitHub, URL: "https://github.com"}}
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "saved credential failure", func() bool { return !h.app.clonePicker.loading && h.app.clonePicker.err != "" })
	if !strings.Contains(h.app.clonePicker.err, "SSH system keychain is unavailable") {
		t.Fatalf("actual error missing: %q", h.app.clonePicker.err)
	}
	select {
	case <-calls:
		t.Fatal("saved credential failure fell back to CLI")
	default:
	}
	if h.tester.HasText("Sign in to github.com to access your repositories") {
		t.Fatal("saved credential failure was described as CLI sign-in")
	}
	if _, ok := h.tester.Find("Sign in"); ok {
		t.Fatal("saved profile offered unrelated CLI sign-in")
	}
	if _, ok := h.tester.Find("Manage Git hosting settings"); !ok {
		t.Fatal("account settings are unavailable")
	}
	if err := h.tester.Click("GitHub CLI identity"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.waitFor(t, "explicit CLI failure", func() bool {
		return h.app.clonePicker.source == "cli/github" && !h.app.clonePicker.loading && h.app.clonePicker.err != ""
	})
	select {
	case <-calls:
	default:
		t.Fatal("explicit CLI identity did not load")
	}
	if !strings.Contains(h.app.clonePicker.err, "network unavailable") {
		t.Fatalf("network error missing: %q", h.app.clonePicker.err)
	}
	if h.tester.HasText("Sign in to github.com to access your repositories") {
		t.Fatal("network error was incorrectly labeled signed out")
	}
	if _, ok := h.tester.Find("Sign in"); !ok {
		t.Fatal("explicit CLI identity cannot open real login")
	}
}

func TestProfessionalGitHubSavedAccountsUseTheirOwnCredentials(t *testing.T) {
	calls := make(chan []string, 3)
	before := newHostingRepositories
	newHostingRepositories = func(_ string, env []string) hostingRepositories {
		calls <- append([]string(nil), env...)
		return &fakeHost{err: errors.New("HTTP 401 bad credentials")}
	}
	t.Cleanup(func() { newHostingRepositories = before })
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.sshSecretBackend = &fakeSSHKeychain{}
	first := hostingAccount{ID: "first", Name: "First", Provider: hostingProviderGitHub, URL: "https://github.com"}
	second := hostingAccount{ID: "second", Name: "Second", Provider: hostingProviderGitHub, URL: "https://github.com"}
	h.app.settings.HostingAccounts = []hostingAccount{first, second}
	if err := h.app.sshSecrets().Set(hostingSecretRef(first), "test-first-secret"); err != nil {
		t.Fatal(err)
	}
	if err := h.app.sshSecrets().Set(hostingSecretRef(second), "test-second-secret"); err != nil {
		t.Fatal(err)
	}
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "first account failure", func() bool { return !h.app.clonePicker.loading && h.app.clonePicker.err != "" })
	firstEnv := <-calls
	if !containsTestGitHubToken(firstEnv, "test-first-secret") {
		t.Fatal("first profile did not use its own credentials")
	}
	if !strings.Contains(h.app.clonePicker.err, "HTTP 401") {
		t.Fatalf("authentication error missing: %q", h.app.clonePicker.err)
	}
	if _, ok := h.tester.Find("Sign in"); ok {
		t.Fatal("saved profile offered CLI sign-in")
	}
	if err := h.tester.Click("Use GitHub account Second"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	h.waitFor(t, "second account failure", func() bool {
		return h.app.clonePicker.source == "second" && !h.app.clonePicker.loading && h.app.clonePicker.err != ""
	})
	secondEnv := <-calls
	if !containsTestGitHubToken(secondEnv, "test-second-secret") {
		t.Fatal("second profile did not use its own credentials")
	}
}

func containsTestGitHubToken(env []string, token string) bool {
	for _, value := range env {
		if value == "GH_TOKEN="+token {
			return true
		}
	}
	return false
}

func TestProfessionalGitHubLoginMessageDistinguishesNetworkFailure(t *testing.T) {
	if !professionalGitHubCLINeedsLogin("authentication setup required: authenticate gh with 'gh auth login', then retry") {
		t.Fatal("explicit gh authentication failure was not recognized")
	}
	for _, message := range []string{"network unreachable", "install gh, then authenticate it with 'gh auth login'", "HTTP 401 bad credentials"} {
		if professionalGitHubCLINeedsLogin(message) {
			t.Fatalf("unexpected signed-out classification for %q", message)
		}
	}
}
