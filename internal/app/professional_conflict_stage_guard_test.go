package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

func conflictStillUnresolved(files []repository.File, path string) bool {
	for _, file := range files {
		if file.Path == path {
			return file.HasMergeConflicts && !file.Staged
		}
	}
	return false
}

func snapshotFileNamed(t *testing.T, files []repository.File, path string) repository.File {
	t.Helper()
	index := slices.IndexFunc(files, func(file repository.File) bool { return file.Path == path })
	if index < 0 {
		t.Fatalf("%s is missing from the snapshot: %+v", path, files)
	}
	return files[index]
}

type conflictStageJJSession struct{ fakeSession }

func (conflictStageJJSession) JJ() bool { return true }

func TestProfessionalConflictSpaceGuardsAndMarkResolvedStillStages(t *testing.T) {
	files := []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
	}
	h, calls := changesTestApp(t, files)
	if h.app.settings.ClassicLayout {
		t.Fatal("professional layout must be the default")
	}

	if err := h.tester.Click("clash.txt"); err != nil {
		t.Fatalf("select clash.txt: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeySpace)
	if !h.tester.HasText(tr("Resolve this conflict first")) ||
		!h.tester.HasText(tr("Use the conflict actions to choose a side or mark it resolved.")) {
		t.Fatalf("Space on a conflict did not point at the conflict actions: %q", h.texts())
	}
	if calls.has("stage:clash.txt") || calls.has("stage-all") {
		t.Fatalf("Space on a conflict marked it resolved through Git: %v", calls.all())
	}
	if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
		t.Fatal("Space resolved clash.txt")
	}

	// An ordinary file in the same conflicted repository still stages with
	// Space through the real Git index.
	if err := h.tester.Click("work.txt"); err != nil {
		t.Fatalf("select work.txt: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeySpace)
	h.waitFor(t, "Space to stage the ordinary file", func() bool { return calls.has("stage:work.txt") })
	h.settle(t)
	if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
		t.Fatal("staging work.txt resolved clash.txt")
	}

	// The dedicated Mark resolved path still goes through beginStageFile.
	clash := snapshotFileNamed(t, h.app.snapshot.Files, "clash.txt")
	h.app.beginStageFile(clash, true)
	h.waitFor(t, "Mark resolved to stage the conflict", func() bool { return calls.has("stage:clash.txt") })
	h.settle(t)
}

func TestProfessionalConflictStageAllStagesOnlyNonConflictFiles(t *testing.T) {
	files := []repository.File{
		{Path: "README.md", Status: "M ", Staged: true, Tracked: true},
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "fresh.txt", Status: "??", Unstaged: true},
		{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
	}
	h, calls := changesTestApp(t, files)
	if h.app.settings.ClassicLayout {
		t.Fatal("professional layout must be the default")
	}
	if err := h.tester.Click("Stage all changes"); err != nil {
		t.Fatalf("Stage all changes is unavailable: %v", err)
	}
	h.waitFor(t, "Stage all to stage the files without conflicts", func() bool {
		return calls.has("stage-files:work.txt,fresh.txt")
	})
	h.settle(t)
	if calls.has("stage-all") {
		t.Fatalf("Stage all used git add -A with an unresolved conflict: %v", calls.all())
	}
	for _, call := range calls.all() {
		if strings.HasPrefix(call, "stage:") || call == "stage-all" ||
			(strings.HasPrefix(call, "stage-files:") && strings.Contains(call, "README.md")) ||
			(strings.HasPrefix(call, "stage-files:") && strings.Contains(call, "clash.txt")) {
			t.Fatalf("Stage all staged the wrong file: %q", call)
		}
	}
	if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
		t.Fatal("Stage all resolved clash.txt")
	}
}

func TestProfessionalConflictOnlyStageAllDoesNotTouchGit(t *testing.T) {
	files := []repository.File{
		{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
	}
	h, calls := changesTestApp(t, files)
	if h.app.settings.ClassicLayout {
		t.Fatal("professional layout must be the default")
	}
	h.app.toggleStageAllShown()
	h.settle(t)
	for _, call := range calls.all() {
		if strings.HasPrefix(call, "stage") || strings.HasPrefix(call, "unstage") {
			t.Fatalf("Stage all with only conflicts touched Git: %q", call)
		}
	}
	if !conflictStillUnresolved(h.app.snapshot.Files, "clash.txt") {
		t.Fatal("Stage all resolved clash.txt")
	}
}

func TestClassicLayoutConflictStageKeepsOriginalBehavior(t *testing.T) {
	files := []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, HasMergeConflicts: true},
	}
	h, calls := changesTestApp(t, files)
	h.app.settings.ClassicLayout = true
	h.app.syncClassicLayout()
	h.refresh()
	if !h.app.settings.ClassicLayout {
		t.Fatal("classic layout did not stay on")
	}

	h.app.stageAllShown()
	h.waitFor(t, "classic Stage all", func() bool { return calls.has("stage-all") })
	h.settle(t)

	if err := h.tester.Click("clash.txt"); err != nil {
		t.Fatalf("select clash.txt in the classic layout: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeySpace)
	h.waitFor(t, "classic conflict Space", func() bool { return calls.has("stage:clash.txt") })
	h.settle(t)
	if calls.has("stage-files:work.txt") {
		t.Fatalf("classic Stage all was filtered: %v", calls.all())
	}
}

func TestJJModeConflictStageKeepsOriginalBehavior(t *testing.T) {
	files := []repository.File{
		{Path: "work.txt", Status: " M", Unstaged: true, Tracked: true},
		{Path: "clash.txt", Status: "UU", Unstaged: true, Tracked: true, JJConflict: true},
	}
	h, calls := changesTestApp(t, files)
	base, ok := h.app.session.(fakeSession)
	if !ok {
		t.Fatalf("fixture session has type %T, want fakeSession", h.app.session)
	}
	h.app.session = conflictStageJJSession{fakeSession: base}
	h.refresh()
	if !h.app.jjMode() {
		t.Fatal("jj session did not enter jj mode")
	}

	h.app.stageAllShown()
	h.waitFor(t, "jj Stage all", func() bool { return calls.has("stage-all") })
	h.settle(t)

	if err := h.tester.Click("clash.txt"); err != nil {
		t.Fatalf("select clash.txt in jj mode: %v", err)
	}
	h.settle(t)
	h.press(t, ui.KeySpace)
	h.waitFor(t, "jj conflict Space", func() bool { return calls.has("stage:clash.txt") })
	h.settle(t)
	for _, call := range calls.all() {
		if strings.HasPrefix(call, "stage-files:") {
			t.Fatalf("jj Stage all was filtered: %q", call)
		}
	}
}
