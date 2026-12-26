package app

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/FleetingEcho/lazygitGo/internal/repository"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const professionalMetadataPatch = "diff --git a/file.txt b/file.txt\n--- a/file.txt\n+++ b/file.txt\n@@ -1,2 +1,2 @@\n first\n-old\n+new\n"

func TestProfessionalDiffMetadataUsesCompleteContent(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("first\r\nnew\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	result := professionalDiffReadMetadata(professionalDiffMetadataRequest{whole: professionalMetadataPatch, root: root, path: "file.txt"})
	if result.old.encoding != "UTF-8" || result.old.ending != "LF" || result.new.encoding != "UTF-8" || result.new.ending != "CRLF" {
		t.Fatalf("metadata = %+v", result)
	}
	result = professionalDiffReadMetadata(professionalDiffMetadataRequest{patch: professionalMetadataPatch, root: root, path: "file.txt"})
	if result != (professionalDiffMetadata{}) {
		t.Fatalf("partial patch was treated as complete: %+v", result)
	}
	result = professionalDiffReadMetadata(professionalDiffMetadataRequest{whole: professionalMetadataPatch, root: root, path: "file.txt", staged: true})
	if result.new.ending != "LF" {
		t.Fatalf("staged side should use the index diff, got %+v", result)
	}
}

func TestProfessionalDiffMetadataConservativeCases(t *testing.T) {
	for _, text := range []string{"", "plain text", "\x00binary\n", "\xff\n", "text\x01\n", strings.Repeat("x", professionalDiffMetadataLimit+1)} {
		meta := professionalDiffInspectText(text)
		if text == "plain text" {
			if meta.encoding != "UTF-8" || meta.ending != "" {
				t.Fatalf("no-newline content = %+v", meta)
			}
		} else if meta != (professionalDiffSideMetadata{}) {
			t.Fatalf("unsafe content yielded %+v", meta)
		}
	}
	if got := professionalDiffInspectText("a\r\nb\nc\r").ending; got != "Mixed" {
		t.Fatalf("mixed ending = %q", got)
	}
	if got := professionalDiffReadMetadata(professionalDiffMetadataRequest{whole: professionalMetadataPatch, remote: true}); got.new != (professionalDiffSideMetadata{}) {
		t.Fatalf("remote working text guessed: %+v", got)
	}
	if _, ok := professionalDiffReadWorking(t.TempDir(), "../outside"); ok {
		t.Fatal("path outside repository was read")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "file.txt"), []byte("unrelated\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := professionalDiffReadMetadata(professionalDiffMetadataRequest{whole: professionalMetadataPatch, root: root, path: "file.txt"}); got.new != (professionalDiffSideMetadata{}) {
		t.Fatalf("stale content accepted: %+v", got)
	}
}

func TestProfessionalDiffMetadataAddedDeletedAndBinary(t *testing.T) {
	added := "diff --git a/new b/new\nnew file mode 100644\n--- /dev/null\n+++ b/new\n@@ -0,0 +1 @@\n+new\n"
	oldText, newText, oldPresent, newPresent, ok := professionalDiffFullTexts(added, false)
	if !ok || oldPresent || !newPresent || oldText != "" || newText != "new\n" {
		t.Fatalf("added file = %q %q %v %v %v", oldText, newText, oldPresent, newPresent, ok)
	}
	binary := "diff --git a/a b/a\nBinary files a/a and b/a differ\n"
	if _, _, _, _, ok := professionalDiffFullTexts(binary, true); ok {
		t.Fatal("binary patch accepted")
	}
	partial := "diff --git a/a b/a\n--- a/a\n+++ b/a\n@@ -9 +9 @@\n-a\n+b\n"
	if _, _, _, _, ok := professionalDiffFullTexts(partial, true); ok {
		t.Fatal("missing beginning accepted as a whole file")
	}
}

func TestProfessionalDiffMetadataViewSwitchesFiles(t *testing.T) {
	language := currentLanguage
	currentLanguage = "en"
	t.Cleanup(func() { currentLanguage = language })
	root := t.TempDir()
	for path, text := range map[string]string{"first.txt": "first\r\nnew\r\n", "second.txt": "first\nnew\n"} {
		if err := os.WriteFile(filepath.Join(root, path), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := newApp(fakeOpener{})
	a.snapshot.Root = root
	a.diffSplit = true
	a.diffState = &editor.DiffState{}
	a.diffKey = "first.txt\x00unstaged"
	a.diffPatch, a.diffWhole = professionalMetadataPatch, professionalMetadataPatch
	path := ui.NewSignal("first.txt")
	tt := ui.NewTester(func() {
		ui.DynamicOn(path.Get, func(name string) {
			a.professionalDiffMetadataView(changeRow{file: repository.File{Path: name}})
		})
	}, 700, 80)
	t.Cleanup(tt.Close)
	wait := func(label string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !tt.HasText(label) && time.Now().Before(deadline) {
			runtime.Gosched()
			tt.Frame()
		}
		if !tt.HasText(label) {
			t.Fatalf("missing %q: %q", label, tt.Texts())
		}
	}
	wait("Local changes CRLF")
	if !tt.HasText("UTF-8") || !tt.HasText("Base version LF") {
		t.Fatalf("missing metadata: %q", tt.Texts())
	}
	a.diffKey = "second.txt\x00unstaged"
	path.Set("second.txt")
	tt.Frame()
	if tt.HasText("Local changes CRLF") {
		t.Fatal("old file metadata survived selection change")
	}
	wait("Local changes LF")
}

func TestProfessionalDiffMetadataRejectsMissingLargeAndSymlink(t *testing.T) {
	root := t.TempDir()
	if _, ok := professionalDiffReadWorking(root, "missing"); ok {
		t.Fatal("missing file was accepted")
	}
	large := filepath.Join(root, "large")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(professionalDiffMetadataLimit + 1); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if _, ok := professionalDiffReadWorking(root, "large"); ok {
		t.Fatal("oversized file was accepted")
	}
	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, []byte("text\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "link")); err == nil {
		if _, ok := professionalDiffReadWorking(root, "link"); ok {
			t.Fatal("symlink was accepted")
		}
	}
}

func TestProfessionalDiffMetadataRejectsIntermediateSymlinkEscape(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	outside := filepath.Join(parent, "outside")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(outside, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "file.txt"), []byte("outside\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "outside"), filepath.Join(root, "escape")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if content, ok := professionalDiffReadWorking(root, filepath.Join("escape", "file.txt")); ok {
		t.Fatalf("read outside repository through intermediate symlink: %q", content)
	}
}
