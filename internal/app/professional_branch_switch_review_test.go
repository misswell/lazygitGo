package app

import (
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
)

func TestProfessionalBranchSwitchRefreshDoesNotReuseStaleTimes(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.session = squashSession{fakeSession: fakeSession{snapshot: a.snapshot, calls: calls}}
	a.snapshot.Commits[0].UnixTimestamp = 123
	a.branchTips = map[string]repository.BranchTip{"feature": {Unix: 456}}
	a.branchTipsSeq = a.snapshotSeq
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	h.tester.Type("feature")
	h.refresh()
	if rows := a.professionalBranchSwitchItems(); len(rows) != 1 || rows[0].TipUnix != 456 {
		t.Fatalf("missing current branch time: %+v", rows)
	}
	a.snapshotSeq++
	if rows := a.professionalBranchSwitchItems(); len(rows) != 1 || rows[0].TipUnix != 0 {
		t.Fatalf("branch time leaked across snapshots: %+v", rows)
	}
	h.refresh()
	h.waitFor(t, "branch times for the new snapshot", func() bool {
		return !a.branchTipsLoading && a.branchTipsSeq == a.snapshotSeq
	})
	if !a.professionalBranchSwitch.open || a.professionalBranchSwitch.selected != "feature" || a.professionalBranchSwitch.query != "feature" {
		t.Fatal("refresh discarded the filtered branch selection")
	}
	h.tester.Key(0, ui.KeyEscape)
	h.refresh()
	if rows := a.professionalBranchSwitchItems(); len(rows) == 0 || rows[0].Branch.Name != "main" || rows[0].TipUnix != 123 {
		t.Fatalf("missing verified HEAD timestamp: %+v", rows)
	}
	a.snapshot.HeadHash = "another-head"
	if rows := a.professionalBranchSwitchItems(); rows[0].TipUnix != 0 {
		t.Fatal("used a filtered history entry as HEAD")
	}
}

func TestProfessionalBranchSwitchEnterRespectsCurrentBranchFallback(t *testing.T) {
	h, calls := menuTestAppWithCalls(t)
	a := h.app
	a.snapshot.Branches[0].Head = false
	a.snapshot.Head = ""
	a.snapshotSeq++
	h.refresh()
	h.tester.Key(ui.Cmd, ui.KeyB)
	h.refresh()
	row := parityBranchSwitchAccessible(t, h.tester, ui.RoleListItem, "main (local)")
	if !row.Disabled || !row.Selected {
		t.Fatal("current branch fallback is not marked as current")
	}
	h.tester.Key(0, ui.KeyEnter)
	h.refresh()
	if !a.professionalBranchSwitch.open || calls.has("checkout:main") {
		t.Fatal("Enter bypassed the disabled current branch")
	}
}
