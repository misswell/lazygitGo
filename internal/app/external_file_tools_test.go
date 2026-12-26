package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui/editor"
)

// Only the header is needed: the process boundary is always intercepted.
func fileToolFixture(t *testing.T, merge bool) fileToolRule {
	t.Helper()
	path := filepath.Join(t.TempDir(), "Review Tool")
	magic := "\x7fELF"
	switch runtime.GOOS {
	case "windows":
		path += ".exe"
		magic = "MZ00"
	case "darwin":
		magic = "\xcf\xfa\xed\xfe"
	}
	if err := os.WriteFile(path, []byte(magic+"fixture"), 0700); err != nil {
		t.Fatal(err)
	}
	path, digest, err := inspectFileTool(path)
	if err != nil {
		t.Fatal(err)
	}
	return fileToolRule{Merge: merge, Extension: ".txt", Program: path, Digest: digest, Arguments: fileToolDefaultArguments(merge)}
}

func TestFileToolRulesPersistAndSeparateModes(t *testing.T) {
	diff := fileToolFixture(t, false)
	merge := fileToolFixture(t, true)
	if fileToolExtension(" TXT ") != ".txt" {
		t.Fatal("extension normalization")
	}
	for _, value := range []string{"", "*", "../txt", ".a.b", ".go;rm", "/file", "."} {
		if fileToolExtension(value) != "" {
			t.Errorf("accepted invalid extension %q", value)
		}
	}
	rules, ok := updatedFileTools([]fileToolRule{diff}, -1, merge)
	if !ok {
		t.Fatal("the two tables should be independent")
	}
	if _, ok := updatedFileTools(rules, -1, diff); ok {
		t.Fatal("duplicate suffix accepted")
	}
	updated := diff
	updated.Extension = ".go"
	next, ok := updatedFileTools(rules, 0, updated)
	if !ok || next[0] != updated || rules[0] != diff {
		t.Fatal("editing mutated the shared settings slice")
	}
	dir := t.TempDir()
	settings := defaultSettings()
	settings.FileTools = rules
	if err := saveAppSettings(dir, settings); err != nil {
		t.Fatal(err)
	}
	loaded := loadAppSettings(dir)
	for _, want := range rules {
		got, ok := matchFileTool(loaded.FileTools, "mixed.Case.TXT", want.Merge)
		if !ok || got != want {
			t.Fatal("lost the mode or extension after reload")
		}
	}
	if _, ok := matchFileTool(loaded.FileTools, "note.md", false); ok {
		t.Fatal("unconfigured suffix matched")
	}
	if _, ok := matchFileTool([]fileToolRule{diff, diff}, "a.txt", false); ok {
		t.Fatal("ambiguous imported rule was used")
	}
}

func TestFileToolArgumentsRejectCommandsAndMissingFiles(t *testing.T) {
	rule := fileToolFixture(t, false)
	for _, args := range []string{
		"{left}", "{left} {left} {right}", "{left} {right} {output}",
		"{left} {right}; echo test", "-c {left} {right}", "{left} {right} $(pwd)",
		"--config=./project {left} {right}", "{left} {right}\n--diff", "{left} {right} @options",
	} {
		rule.Arguments = args
		if rule.valid() {
			t.Errorf("accepted %q", args)
		}
	}
	rule.Arguments = "--wait --diff \"{left}\" {right}"
	dir := filepath.Join(t.TempDir(), "with spaces")
	got, ok := rule.arguments(dir)
	if !ok || !slices.Equal(got, []string{"--wait", "--diff", filepath.Join(dir, "left.txt"), filepath.Join(dir, "right.txt")}) {
		t.Fatalf("incorrect argv %q", got)
	}
	rule.Merge = true
	if rule.valid() {
		t.Fatal("merge accepted a missing base and output")
	}
}

func TestFileToolSnapshotsAndExclusiveMergeExport(t *testing.T) {
	root := t.TempDir()
	original := filepath.Join(root, "file.txt")
	if err := os.WriteFile(original, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, merge := range []bool{false, true} {
		r := fileToolFixture(t, merge)
		selection := fileToolSnapshot{root: root, path: "file.txt", merge: merge, left: "ours", right: "theirs", base: "base"}
		var dir string
		output, err := runFileTool(context.Background(), r, selection, func(cmd *exec.Cmd) error {
			dir = cmd.Dir
			if cmd.Path != r.Program || cmd.Args[0] != r.Program || fileToolInside(root, dir) {
				t.Fatal("unexpected process or working directory")
			}
			inputs := map[string]string{"left": "ours", "right": "theirs"}
			if merge {
				inputs["base"] = "base"
			}
			for role, want := range inputs {
				path := filepath.Join(dir, role+".txt")
				contents, err := os.ReadFile(path)
				if err != nil || string(contents) != want || !slices.Contains(cmd.Args, path) {
					t.Fatalf("incorrect %s snapshot", role)
				}
			}
			if merge {
				path := filepath.Join(dir, "output.txt")
				if !slices.Contains(cmd.Args, path) {
					t.Fatal("output is missing")
				}
				return os.WriteFile(path, []byte("resolved"), 0600)
			}
			return nil
		})
		if err != nil || dir == "" {
			t.Fatalf("run failed: %v", err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatal("temporary inputs leaked")
		}
		if merge {
			if output != "resolved" {
				t.Fatal("merge output lost")
			}
			if err := saveFileToolCopy(original, output); err == nil {
				t.Fatal("overwrote an existing file")
			}
			if err := saveFileToolCopy(filepath.Join(t.TempDir(), "copy.txt"), output); err != nil {
				t.Fatal(err)
			}
		}
	}
	if data, err := os.ReadFile(original); err != nil || string(data) != "original" {
		t.Fatal("original changed")
	}
}

func TestFileToolRejectsScriptsCheckoutsAndReplacedProgram(t *testing.T) {
	rule := fileToolFixture(t, false)
	root := t.TempDir()
	s := fileToolSnapshot{root: root, path: "file.txt", left: "left", right: "right"}
	never := func(*exec.Cmd) error { t.Fatal("unexpected tool launch"); return nil }
	if _, _, err := inspectFileTool("relative-program"); err == nil {
		t.Fatal("relative executable accepted")
	}
	if err := os.Mkdir(filepath.Join(filepath.Dir(rule.Program), ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := runFileTool(context.Background(), rule, s, never); err == nil {
		t.Fatal("repository executable accepted")
	}
	rule = fileToolFixture(t, false)
	if err := os.WriteFile(rule.Program, []byte("#!/bin/sh\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, _, err := inspectFileTool(rule.Program); err == nil {
		t.Fatal("script accepted")
	}
	rule = fileToolFixture(t, false)
	rule.Digest = strings.Repeat("0", 64)
	if _, err := runFileTool(context.Background(), rule, s, never); err == nil {
		t.Fatal("changed executable accepted")
	}
	rule = fileToolFixture(t, true)
	s.merge = true
	if _, err := runFileTool(context.Background(), rule, s, func(*exec.Cmd) error { return nil }); err == nil {
		t.Fatal("missing output reported as success")
	}
}

func TestFileToolSelectionRequiresCompleteMatchingSnapshot(t *testing.T) {
	source := newApp(fakeOpener{})
	source.snapshot.Root = t.TempDir()
	source.workspaceTab = sectionChanges
	source.selectedFile = 0
	source.changeRows = []changeRow{{file: repository.File{Path: "file.txt"}}}
	source.diffState = &editor.DiffState{}
	source.diffKey = "file.txt\x00unstaged"
	source.diffPatch = professionalMetadataPatch
	page := newApp(fakeOpener{})
	page.snapshot.Root = source.snapshot.Root
	page.settingsTab = &settingsTabState{contextOrigin: &tab{app: source}}
	if _, ok := page.fileToolSelection(); ok {
		t.Fatal("ordinary partial patch was accepted")
	}
	source.diffWhole = professionalMetadataPatch
	if s, ok := page.fileToolSelection(); !ok || s.left != "first\nold\n" || s.right != "first\nnew\n" {
		t.Fatal("complete diff unavailable")
	}
	source.diffWhole = ""
	source.diffWholeFile = true
	if _, ok := page.fileToolSelection(); !ok {
		t.Fatal("explicit whole-file view unavailable")
	}
	source.diffOptions.IgnoreWhitespace = true
	if _, ok := page.fileToolSelection(); ok {
		t.Fatal("whitespace-filtered patch accepted")
	}
	source.changeRows[0].file.HasMergeConflicts = true
	source.diffKey = "conflict\x00file.txt"
	stage := func(text string) repository.ConflictStage {
		return repository.ConflictStage{Present: true, Content: text}
	}
	source.conflictStages = repository.ConflictStages{Current: stage("ours"), Incoming: stage("theirs")}
	if _, ok := page.fileToolSelection(); ok {
		t.Fatal("missing stage was synthesized")
	}
	source.conflictStages.Base = stage("ancestor")
	if s, ok := page.fileToolSelection(); !ok || !s.merge || s.base != "ancestor" || s.left != "ours" || s.right != "theirs" {
		t.Fatal("wrong conflict stage mapping")
	}
	source.diffKey = "conflict\x00other.txt"
	if _, ok := page.fileToolSelection(); ok {
		t.Fatal("stale stages accepted")
	}
}
