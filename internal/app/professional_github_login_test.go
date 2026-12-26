package app

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type professionalGitHubLoginAttempt struct {
	ctx    context.Context
	report func(string)
	result chan error
}

type professionalGitHubLoginFake struct {
	attempts chan professionalGitHubLoginAttempt
}

func (f professionalGitHubLoginFake) Login(ctx context.Context, report func(string)) error {
	attempt := professionalGitHubLoginAttempt{ctx: ctx, report: report, result: make(chan error, 1)}
	f.attempts <- attempt
	select {
	case err := <-attempt.result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestProfessionalGitHubLoginConfirmCancelRetryAndSuccess(t *testing.T) {
	oldLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = oldLanguage })
	a := newApp(fakeOpener{})
	a.clonePicker.source = "cli/github"
	fake := professionalGitHubLoginFake{attempts: make(chan professionalGitHubLoginAttempt, 3)}
	refreshed := 0
	var opened []string
	tt := ui.NewTester(func() {
		a.professionalGitHubLoginButtonWith(fake, func() { refreshed++ }, func(url string) { opened = append(opened, url) })
	}, 900, 700)
	t.Cleanup(tt.Close)
	frame := func() { redraw(); tt.Frame(); finishFrames(tt) }
	wait := func(what string, condition func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			if condition() {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			runtime.Gosched()
			frame()
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		frame()
	}
	confirmLogin := func() {
		t.Helper()
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Sign in with your browser"); !ok {
			t.Fatal("browser sign-in confirmation is not open")
		}
		click("Sign in")
	}
	frame()
	click("Sign in")
	if !tt.HasText("github.com requires authentication through your browser.") {
		t.Fatal("confirmation is missing")
	}
	select {
	case <-fake.attempts:
		t.Fatal("authentication started before confirmation")
	default:
	}
	click("Cancel")
	select {
	case <-fake.attempts:
		t.Fatal("cancel started authentication")
	default:
	}

	click("Sign in")
	confirmLogin()
	var first professionalGitHubLoginAttempt
	wait("first attempt", func() bool {
		select {
		case first = <-fake.attempts:
			return true
		default:
			return false
		}
	})
	first.report("AB12-CD34")
	wait("device code", func() bool { return tt.HasText("AB12-CD34") })
	if len(opened) != 1 || opened[0] != professionalGitHubDeviceURL {
		t.Fatalf("browser URLs = %v", opened)
	}
	click("Cancel")
	if first.ctx.Err() == nil || tt.HasText("AB12-CD34") {
		t.Fatal("cancel did not stop and clear the attempt")
	}
	if refreshed != 0 {
		t.Fatal("cancellation refreshed the repository list")
	}

	click("Sign in")
	confirmLogin()
	var second professionalGitHubLoginAttempt
	wait("retry", func() bool {
		select {
		case second = <-fake.attempts:
			return true
		default:
			return false
		}
	})
	second.result <- errors.New("sensitive CLI output")
	wait("failure", func() bool {
		return tt.HasText("GitHub sign-in could not be completed. Check GitHub CLI and its credential store, then retry or use a terminal.")
	})
	if tt.HasText("sensitive CLI output") {
		t.Fatal("CLI output leaked into the interface")
	}
	if refreshed != 0 {
		t.Fatal("failed authentication refreshed the repository list")
	}
	confirmLogin()
	var third professionalGitHubLoginAttempt
	wait("second retry", func() bool {
		select {
		case third = <-fake.attempts:
			return true
		default:
			return false
		}
	})
	third.result <- context.DeadlineExceeded
	wait("timeout", func() bool { return tt.HasText("GitHub sign-in timed out. Try again or use a terminal.") })
	confirmLogin()
	var fourth professionalGitHubLoginAttempt
	wait("retry after timeout", func() bool {
		select {
		case fourth = <-fake.attempts:
			return true
		default:
			return false
		}
	})
	fourth.result <- nil
	wait("repository refresh", func() bool { return refreshed == 1 })
	if tt.HasText("Sign in with your browser") {
		t.Fatal("dialog remains after successful authentication")
	}
}

func TestProfessionalGitHubLoginSourceChangeInvalidatesAttempt(t *testing.T) {
	oldLanguage := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = oldLanguage })
	a := newApp(fakeOpener{})
	a.clonePicker.source = "cli/github"
	fake := professionalGitHubLoginFake{attempts: make(chan professionalGitHubLoginAttempt, 1)}
	refreshed := 0
	tt := ui.NewTester(func() {
		a.professionalGitHubLoginButtonWith(fake, func() { refreshed++ }, func(string) { t.Error("stale attempt opened browser") })
	}, 900, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Sign in with your browser"); !ok {
		t.Fatal("browser sign-in confirmation is not open")
	}
	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	var attempt professionalGitHubLoginAttempt
	select {
	case attempt = <-fake.attempts:
	case <-time.After(5 * time.Second):
		t.Fatal("attempt did not start")
	}
	a.clonePicker.source = "cli/gitlab"
	redraw()
	tt.Frame()
	if attempt.ctx.Err() == nil {
		t.Fatal("source change did not cancel authentication")
	}
	attempt.report("AB12-CD34")
	attempt.result <- nil
	tt.Frame()
	if refreshed != 0 || tt.HasText("AB12-CD34") {
		t.Fatal("stale result affected the new source")
	}
}
