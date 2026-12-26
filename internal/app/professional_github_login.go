package app

import (
	"context"
	"errors"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const professionalGitHubDeviceURL = "https://github.com/login/device"
const professionalGitHubLoginTimeout = 5 * time.Minute

type professionalGitHubLoginRunner interface {
	Login(context.Context, func(string)) error
}

func (a *app) professionalGitHubLoginButton() {
	a.professionalGitHubLoginButtonWith(professionalGitHubCLI{}, a.loadClonePicker, currentServices().OpenURL)
}

// The runner and refresh callback are per component so tests and concurrent
// windows do not share authentication state.
func (a *app) professionalGitHubLoginButtonWith(runner professionalGitHubLoginRunner, refresh func(), openURL func(string)) {
	open := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	code := ui.NewSignal("")
	message := ui.NewSignal("")
	services := currentServices()
	var cancel context.CancelFunc
	var serial uint64
	alive := true
	stop := func() {
		serial++
		if cancel != nil {
			cancel()
			cancel = nil
		}
		busy.Set(false)
		code.Set("")
	}
	closeDialog := func() { stop(); message.Set(""); open.Set(false) }
	ui.OnCleanup(safeEvent0(func() { alive = false; stop() }))
	// gh login can only refresh the CLI identity, never a saved profile,
	// even when both point at github.com.
	validSource := func() bool { return a.clonePicker.source == "cli/github" }
	ui.Watch(live(func() string { return a.clonePicker.source }), func(source, _ string) {
		if open.Peek() && source != "cli/github" {
			closeDialog()
		}
	})
	start := func() {
		if busy.Peek() || !validSource() {
			return
		}
		stop()
		message.Set("")
		busy.Set(true)
		ctx, stopContext := context.WithTimeout(context.Background(), professionalGitHubLoginTimeout)
		cancel = stopContext
		attempt := serial
		go func() {
			err := runner.Login(ctx, func(deviceCode string) {
				services.Post(func() {
					if !alive || serial != attempt || ctx.Err() != nil {
						return
					}
					if !validSource() {
						closeDialog()
						return
					}
					if !professionalGitHubDeviceCodePattern.MatchString(deviceCode) {
						return
					}
					code.Set(deviceCode)
					openURL(professionalGitHubDeviceURL)
				})
			})
			services.Post(func() {
				if !alive || serial != attempt {
					return
				}
				if !validSource() {
					closeDialog()
					return
				}
				timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
				stop()
				if err == nil && !timedOut {
					open.Set(false)
					refresh()
					return
				}
				if timedOut {
					message.Set(tr("GitHub sign-in timed out. Try again or use a terminal."))
				} else {
					message.Set(tr("GitHub sign-in could not be completed. Check GitHub CLI and its credential store, then retry or use a terminal."))
				}
			})
		}()
	}
	navButton(tr("Sign in")).Style(s.Width(120), s.Height(25), s.Shrink(0)).OnClick(handler(func() { message.Set(""); open.Set(true) }))
	a.hostingDialog(open.Get, 480, func() string { return "Sign in with your browser" }, closeDialog, func() {
		ui.Text(tr("Sign in with your browser")).Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text(tr("github.com requires authentication through your browser."))
		ui.Text(tr("GitHub CLI requests authorization and stores its credentials. If the system credential store is unavailable, cancel and handle login in a terminal. GitHub CLI may otherwise store credentials in a plain text file.")).Style(s.TextColor(s.Palette.TextMuted))
		ui.Show(busy.Get, func() { ui.Text(tr("Waiting for GitHub authorization…")) })
		ui.Show(func() bool { return code.Get() != "" }, func() {
			ui.Text(tr("Device code"))
			ui.Text(code.Get).Selectable()
			navButton(tr("Open github.com/login/device")).OnClick(handler(func() { openURL(professionalGitHubDeviceURL) }))
		})
		ui.Show(func() bool { return message.Get() != "" }, func() { ui.Text(message.Get).Style(s.TextColor(s.Palette.Danger)) })
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			navButton(tr("Cancel")).Style(s.MinWidth(100), s.Height(30), s.Padding(0, 12)).OnClick(handler(closeDialog))
			navPrimaryButton(tr("Sign in")).Style(s.MinWidth(120), s.Height(30), s.Padding(0, 12)).Disabled(busy.Get).OnClick(handler(start))
		})
	})
}
