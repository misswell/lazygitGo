package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestProfessionalMergeAutoRealCheckboxAndConflictResolution(t *testing.T) {
	dir, session := newFileRecoveryConflict(t, conflictVersions{
		name: "conflict.txt", base: []byte("base\n"), current: []byte("current\n"), incoming: []byte("incoming\n"),
	})
	h := newFileRecoveryApp(t, dir, session)
	h.app.confirm = nil
	h.refresh()
	check, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving")
	if !ok || check.Checked || check.Disabled {
		t.Fatalf("initial checkbox: %+v, found=%v", check, ok)
	}
	if err := h.tester.Click("Auto-commit after resolving"); err != nil {
		t.Fatal(err)
	}
	h.refresh()
	check, ok = h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving")
	if !ok || !check.Checked {
		t.Fatalf("explicit opt-in: %+v, found=%v", check, ok)
	}
	h.waitFor(t, "index baseline", func() bool { return h.app.professionalMergeAuto.baseline != nil })
	before := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD"))
	incoming := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "MERGE_HEAD"))
	if err := h.tester.Click("Use current conflict.txt"); err != nil {
		t.Fatalf("resolve: %v; texts=%q", err, h.texts())
	}
	h.confirmAttentionForTest(t)
	h.waitFor(t, "automatic local merge commit", func() bool {
		return h.app.actionError != "" || !h.app.actionBusy && h.app.snapshot.HeadHash != before && h.app.snapshot.OperationState == nil
	})
	if h.app.actionError != "" {
		t.Fatalf("automatic merge commit failed: %s", h.app.actionError)
	}
	parents := strings.Fields(runGitIn(t, dir, "rev-list", "--parents", "-n", "1", "HEAD"))
	if len(parents) != 3 || parents[1] != before || parents[2] != incoming {
		t.Fatalf("merge parents: %v", parents)
	}
}

func TestProfessionalMergeAutoRealInteractionRejectsNewStaging(t *testing.T) {
	dir, session := newFileRecoveryConflict(t, conflictVersions{
		name: "conflict.txt", base: []byte("base\n"), current: []byte("current\n"), incoming: []byte("incoming\n"),
	})
	h := newFileRecoveryApp(t, dir, session)
	h.app.confirm = nil
	if err := h.tester.Click("Auto-commit after resolving"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "index baseline", func() bool { return h.app.professionalMergeAuto.baseline != nil })
	before := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(dir, "unexpected.txt"), []byte("unexpected\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGitIn(t, dir, "add", "unexpected.txt")
	if err := h.tester.Click("Use current conflict.txt"); err != nil {
		t.Fatal(err)
	}
	h.confirmAttentionForTest(t)
	h.waitFor(t, "resolved without auto-commit", func() bool { return !h.app.actionBusy && !hasConflictedFiles(h.app.snapshot.Files) })
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD")); got != before {
		t.Fatalf("unexpected commit: %s", got)
	}
	if got := runGitIn(t, dir, "show", ":unexpected.txt"); got != "unexpected\n" {
		t.Fatalf("unexpected staging lost: %q", got)
	}
}

func TestProfessionalMergeAutoDefaultOffDoesNotCommit(t *testing.T) {
	dir, session := newFileRecoveryConflict(t, conflictVersions{
		name: "conflict.txt", base: []byte("base\n"), current: []byte("current\n"), incoming: []byte("incoming\n"),
	})
	h := newFileRecoveryApp(t, dir, session)
	h.app.confirm = nil
	before := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD"))
	if err := h.tester.Click("Use current conflict.txt"); err != nil {
		t.Fatal(err)
	}
	h.confirmAttentionForTest(t)
	h.waitFor(t, "manual resolution refresh", func() bool { return !h.app.actionBusy && !hasConflictedFiles(h.app.snapshot.Files) })
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD")); got != before {
		t.Fatalf("default-off advanced HEAD: %s", got)
	}
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "MERGE_HEAD")); got == "" {
		t.Fatal("merge was committed without opt-in")
	}
}

func TestProfessionalMergeAutoAbortDoesNotReuseOptInForSameMerge(t *testing.T) {
	dir, session := newFileRecoveryConflict(t, conflictVersions{
		name: "conflict.txt", base: []byte("base\n"), current: []byte("current\n"), incoming: []byte("incoming\n"),
	})
	h := newFileRecoveryApp(t, dir, session)
	h.app.confirm = nil
	before := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD"))
	incoming := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "MERGE_HEAD"))
	if err := h.tester.Click("Auto-commit after resolving"); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "index baseline", func() bool { return h.app.professionalMergeAuto.baseline != nil })
	if err := h.tester.Click("Abort"); err != nil {
		t.Fatalf("open abort: %v", err)
	}
	h.refresh()
	if err := h.tester.Click("Abort"); err != nil {
		t.Fatalf("confirm abort: %v", err)
	}
	h.waitFor(t, "abort merge", func() bool {
		return !h.app.actionBusy && h.app.actionError == "" && h.app.snapshot.OperationState == nil
	})
	cmd := exec.Command("git", "-C", dir, "merge", "feature", "-m", "merge")
	if output, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("repeated merge did not conflict: %s", output)
	}
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD")); got != before {
		t.Fatalf("HEAD changed: %s", got)
	}
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "MERGE_HEAD")); got != incoming {
		t.Fatalf("merge head changed: %s", got)
	}
	h.app.requestQuietRefresh()
	h.waitFor(t, "repeated merge", func() bool {
		return h.app.snapshot.OperationState != nil && hasConflictedFiles(h.app.snapshot.Files)
	})
	h.refresh()
	check, ok := h.tester.AccessByRole(ui.RoleCheckBox, "Auto-commit after resolving")
	if !ok || check.Checked || check.Disabled {
		t.Fatalf("new merge must require a fresh opt-in: %+v, found=%v", check, ok)
	}
	if err := h.tester.Click("Use current conflict.txt"); err != nil {
		t.Fatal(err)
	}
	h.confirmAttentionForTest(t)
	h.waitFor(t, "manual resolution", func() bool {
		return !h.app.actionBusy && h.app.actionError == "" && !hasConflictedFiles(h.app.snapshot.Files)
	})
	if got := strings.TrimSpace(runGitIn(t, dir, "rev-parse", "HEAD")); got != before {
		t.Fatalf("old opt-in committed the repeated merge: %s", got)
	}
}
