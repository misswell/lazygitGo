package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/forge"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func TestProfessionalCloneURLDerivesDestinationAndPreservesEditedParent(t *testing.T) {
	(&fakeHost{}).use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.cloneParent = t.TempDir()
	h.tester.Click("Clone repository")
	h.refresh()
	if err := h.tester.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("Remote repository URL"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("https://github.com/example/first.git")
	h.refresh()
	if got, want := h.app.cloneDestination, filepath.Join(h.app.cloneParent, "first"); got != want {
		t.Fatalf("destination %q, want %q", got, want)
	}
	parent := t.TempDir()
	h.app.cloneDestination = filepath.Join(parent, "custom")
	h.app.cloneDestinationManual = true
	h.app.cloneURL = "git@github.com:example/second.git"
	h.app.updateProfessionalCloneDestination()
	if got, want := h.app.cloneDestination, filepath.Join(parent, "second"); got != want {
		t.Fatalf("SSH destination %q, want %q", got, want)
	}
	h.app.cloneURL = ""
	h.app.updateProfessionalCloneDestination()
	h.refresh()
	if h.app.cloneDestination != parent {
		t.Fatalf("cleared destination %q, want %q", h.app.cloneDestination, parent)
	}
	if err := h.tester.Click("Clone and open"); err == nil && h.app.state == stateCloning {
		t.Fatal("empty URL started a clone")
	}
}

func TestProfessionalGitHubListsAndChoosesHostedRepository(t *testing.T) {
	host := &fakeHost{pages: [][]forge.HostedRepository{hostedFixtures()[:2]}}
	host.use(t)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.app.cloneParent = t.TempDir()
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "GitHub repositories", func() bool { return !h.app.clonePicker.loading && len(h.app.clonePicker.items) == 2 })
	if h.app.clonePicker.source != "cli/github" {
		t.Fatalf("source %q", h.app.clonePicker.source)
	}
	if err := h.tester.Click("Search repositories"); err != nil {
		t.Fatal(err)
	}
	h.tester.Type("rocket")
	h.refresh()
	if h.tester.HasText("octo/notes") {
		t.Fatal("search did not filter the list")
	}
	if err := h.tester.Click("Choose octo/rocket"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if h.app.cloneURL != "https://github.com/octo/rocket.git" || h.app.cloneDestination != filepath.Join(h.app.cloneParent, "rocket") {
		t.Fatalf("selected URL=%q destination=%q", h.app.cloneURL, h.app.cloneDestination)
	}
	if _, ok := h.tester.Find("Remote repository URL"); !ok {
		t.Fatal("selection did not open URL form")
	}
}

func TestProfessionalClonePreferencesRestoreURLAndParent(t *testing.T) {
	(&fakeHost{}).use(t)
	data, parent := t.TempDir(), t.TempDir()
	saveProfessionalClonePreferences(data, parent)
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = data
	h.tester.Click("Clone repository")
	h.refresh()
	h.waitFor(t, "last clone parent", func() bool { return h.app.cloneParent == parent })
	if _, ok := h.tester.Find("Remote repository URL"); !ok {
		t.Fatal("last successful URL form was not restored")
	}
	if h.app.cloneDestination != parent {
		t.Fatalf("destination %q, want parent %q", h.app.cloneDestination, parent)
	}
}

func TestProfessionalCloneRejectsNonemptyDestination(t *testing.T) {
	parent := t.TempDir()
	destination := filepath.Join(parent, "occupied")
	if err := os.Mkdir(destination, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(destination, "keep")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	err := repository.CloneRepository(context.Background(), repository.CloneOptions{URL: "https://github.com/example/occupied.git", Destination: destination}, nil)
	if err == nil {
		t.Fatal("Git accepted a nonempty destination")
	}
	if data, err := os.ReadFile(marker); err != nil || string(data) != "keep" {
		t.Fatalf("existing content changed: %q, %v", data, err)
	}
}

type professionalBlockingHost struct {
	fakeHost
	started  chan struct{}
	canceled chan struct{}
}

func (h *professionalBlockingHost) List(ctx context.Context, _ func([]forge.HostedRepository)) (bool, error) {
	close(h.started)
	<-ctx.Done()
	close(h.canceled)
	return false, ctx.Err()
}

func TestProfessionalGitHubCancelsListWhenLeavingPage(t *testing.T) {
	host := &professionalBlockingHost{started: make(chan struct{}), canceled: make(chan struct{})}
	before := newHostingRepositories
	newHostingRepositories = func(string, []string) hostingRepositories { return host }
	t.Cleanup(func() { newHostingRepositories = before })
	h := cloneTestApp(t, fakeOpener{})
	h.app.pathUserData = ""
	h.tester.Click("Clone repository")
	h.refresh()
	select {
	case <-host.started:
	case <-time.After(2 * time.Second):
		t.Fatal("GitHub list did not start")
	}
	if err := h.tester.Click("URL (Git)"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	select {
	case <-host.canceled:
	case <-time.After(2 * time.Second):
		t.Fatal("leaving GitHub did not cancel list")
	}
}
