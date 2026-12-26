package repository

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProfessionalHistorySizesReadCommittedTree(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not allow tabs or newlines in file names")
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	name := "a\t[*]\nname.txt"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "--all")
	runGit(t, dir, "commit", "-m", "first")
	hash := strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
	if err := os.WriteFile(filepath.Join(dir, name), []byte("changed worktree"), 0600); err != nil {
		t.Fatal(err)
	}
	s := parityOpenSelectedSession(t, dir)
	got, err := s.CommitFileSizes(t.Context(), hash, []string{name, "missing"})
	if err != nil {
		t.Fatal(err)
	}
	if got[name] != 5 || len(got) != 1 {
		t.Fatalf("sizes = %#v", got)
	}
	if _, err := s.CommitFileSizes(t.Context(), strings.Repeat("0", 40), []string{name}); err == nil {
		t.Fatal("missing commit accepted")
	}
	if _, err := s.CommitFileSizes(t.Context(), "", []string{name}); err == nil {
		t.Fatal("empty commit accepted")
	}
}

func TestProfessionalHistorySizeListingRejectsTruncation(t *testing.T) {
	if _, err := parseProfessionalHistorySizes("100644 blob deadbeef 5\tfile", map[string]bool{"file": true}); err == nil {
		t.Fatal("accepted truncated listing")
	}
}
