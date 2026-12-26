package app

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type pendingBranchCheckoutSession struct {
	fakeSession
	started chan struct{}
	release chan struct{}
}

func (s *pendingBranchCheckoutSession) CheckoutBranch(ctx context.Context, name string) error {
	close(s.started)
	select {
	case <-s.release:
		return s.fakeSession.CheckoutBranch(ctx, name)
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestProfessionalDrawerShortcutsWaitForCheckoutAndStillConfirm(t *testing.T) {
	for _, test := range []struct {
		name        string
		mods        ui.Modifiers
		key         ui.Key
		destructive bool
	}{
		{name: "fast-forward", key: ui.KeyF},
		{name: "force checkout", mods: ui.Shift, key: ui.KeyF, destructive: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			h, calls := menuTestAppWithCalls(t)
			started, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			t.Cleanup(func() { once.Do(func() { close(release) }) })
			h.app.session = &pendingBranchCheckoutSession{fakeSession: fakeSession{snapshot: h.app.snapshot, calls: calls}, started: started, release: release}
			if err := h.tester.Click("Branches"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if err := h.tester.Click("feature"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-started:
			case <-time.After(3 * time.Second):
				t.Fatal("checkout did not start")
			}
			h.refresh()
			h.tester.Key(test.mods, test.key)
			h.refresh()
			if h.app.confirm == nil || !h.app.confirm.disabled || h.app.confirm.destructive != test.destructive {
				t.Fatalf("waiting confirmation: %+v", h.app.confirm)
			}
			if calls.has("fast-forward:feature") || calls.has("force-checkout:feature") {
				t.Fatal("branch action ran without confirmation")
			}
			once.Do(func() { close(release) })
			h.waitFor(t, "checkout to finish and confirmation to become available", func() bool { return !h.app.actionBusy && h.app.confirm != nil && !h.app.confirm.disabled })
			if h.app.confirm.destructive != test.destructive {
				t.Fatal("confirmation lost its destructive state")
			}
			if err := h.tester.Click("Cancel"); err != nil {
				t.Fatal(err)
			}
			h.refresh()
			if calls.has("fast-forward:feature") || calls.has("force-checkout:feature") {
				t.Fatal("cancel ran the branch action")
			}
		})
	}
}

func TestProfessionalDrawerCancelsConfirmationWhileCheckoutRuns(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	started, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	t.Cleanup(func() { once.Do(func() { close(release) }) })
	h.app.session = &pendingBranchCheckoutSession{fakeSession: fakeSession{snapshot: h.app.snapshot, calls: calls}, started: started, release: release}
	if err := h.tester.Click("Branches"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	if err := h.tester.Click("feature"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("checkout did not start")
	}
	h.refresh()
	h.tester.Key(ui.Shift, ui.KeyF)
	h.refresh()
	if h.app.confirm == nil || !h.app.confirm.disabled {
		t.Fatal("missing pending confirmation")
	}
	if err := h.tester.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	once.Do(func() { close(release) })
	h.waitFor(t, "checkout completion", func() bool { return !h.app.actionBusy })
	h.refresh()
	if h.app.confirm != nil || calls.has("force-checkout:feature") {
		t.Fatal("cancelled action resumed after checkout")
	}
}
