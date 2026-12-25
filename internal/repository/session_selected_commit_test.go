package repository

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func paritySelectedConfig(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "config", "user.name", "Parity Tester")
	runGit(t, dir, "config", "user.email", "parity@example.com")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	runGit(t, dir, "config", "core.hooksPath", filepath.Join(dir, ".git", "hooks"))
}

func paritySelectedRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "--initial-branch=main")
	paritySelectedConfig(t, dir)
	for name, content := range files {
		parityWriteSelectedFile(t, dir, name, content)
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-m", "base")
	return dir
}

func paritySelectedUnbornRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "--initial-branch=main")
	paritySelectedConfig(t, dir)
	for name, content := range files {
		parityWriteSelectedFile(t, dir, name, content)
	}
	return dir
}

func parityWriteSelectedFile(t *testing.T, dir, name, content string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func parityReadSelectedFile(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func parityReadSelectedIndex(t *testing.T, dir string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".git", "index"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func parityInstallSelectedHook(t *testing.T, dir, name, script string) {
	t.Helper()
	path := filepath.Join(dir, ".git", "hooks", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

func parityOpenSelectedSession(t *testing.T, dir string) *gitSession {
	t.Helper()
	raw, err := (Opener{}).Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	session, ok := raw.(*gitSession)
	if !ok {
		t.Fatalf("opened session has type %T, want *gitSession", raw)
	}
	return session
}

func paritySelectedHead(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(gitOutput(t, dir, "rev-parse", "HEAD"))
}

func paritySelectedIndexLines(t *testing.T, dir string) map[string]string {
	t.Helper()
	lines := make(map[string]string)
	for _, record := range strings.Split(gitOutput(t, dir, "ls-files", "--stage", "-z"), "\x00") {
		if record == "" {
			continue
		}
		meta, path, ok := strings.Cut(record, "\t")
		if !ok {
			t.Fatalf("malformed ls-files record %q", record)
		}
		lines[path] = meta
	}
	return lines
}

func TestParitySelectedCommitPreservesUnrelatedIndexAndWorktree(t *testing.T) {
	dir := paritySelectedRepo(t, map[string]string{
		"README.md":    "readme base\n",
		"example.go":   "package example\n\nconst version = 1\n",
		"selected.txt": "selected base\n",
	})
	parityWriteSelectedFile(t, dir, "README.md", "readme staged\n")
	runGit(t, dir, "add", "README.md")
	parityWriteSelectedFile(t, dir, "example.go", "package example\n\nconst version = 2\n")
	parityWriteSelectedFile(t, dir, "notes.txt", "untracked note\n")
	parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")

	beforeHead := paritySelectedHead(t, dir)
	beforeIndex := parityReadSelectedIndex(t, dir)
	beforeLines := paritySelectedIndexLines(t, dir)
	session := parityOpenSelectedSession(t, dir)
	result, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
		Summary:        "commit only selected",
		Paths:          []string{"selected.txt"},
		ExpectedHead:   beforeHead,
		ExpectedBranch: "main",
	})
	if err != nil {
		t.Fatalf("CommitSelected: %v", err)
	}
	if result.Hash == "" || result.Hash == beforeHead {
		t.Fatalf("result hash = %q, before = %q", result.Hash, beforeHead)
	}
	if got := paritySelectedHead(t, dir); got != result.Hash {
		t.Fatalf("HEAD = %q, want %q", got, result.Hash)
	}
	parents := strings.Fields(strings.TrimSpace(gitOutput(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
	if len(parents) != 2 || parents[0] != result.Hash || parents[1] != beforeHead {
		t.Fatalf("commit parents = %v, want [%s %s]", parents, result.Hash, beforeHead)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")); got != "selected.txt" {
		t.Fatalf("committed paths = %q, want only selected.txt", got)
	}
	if got := gitOutput(t, dir, "show", "HEAD:README.md"); got != "readme base\n" {
		t.Fatalf("HEAD README = %q, unrelated staged README leaked into commit", got)
	}
	if got := gitOutput(t, dir, "show", ":README.md"); got != "readme staged\n" {
		t.Fatalf("index README = %q, want staged content preserved", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--cached", "--name-only")); got != "README.md" {
		t.Fatalf("staged paths after commit = %q, want README.md", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--name-only")); got != "example.go" {
		t.Fatalf("unstaged paths after commit = %q, want example.go", got)
	}
	if got := gitOutput(t, dir, "status", "--porcelain", "--", "notes.txt"); got != "?? notes.txt\n" {
		t.Fatalf("notes status = %q, want untracked", got)
	}
	if got := gitOutput(t, dir, "show", "HEAD:selected.txt"); got != "selected changed\n" {
		t.Fatalf("HEAD selected.txt = %q", got)
	}
	if got := parityReadSelectedFile(t, dir, "README.md"); got != "readme staged\n" {
		t.Fatalf("worktree README = %q", got)
	}
	if got := parityReadSelectedFile(t, dir, "example.go"); got != "package example\n\nconst version = 2\n" {
		t.Fatalf("worktree example.go = %q", got)
	}
	if got := parityReadSelectedFile(t, dir, "notes.txt"); got != "untracked note\n" {
		t.Fatalf("worktree notes.txt = %q", got)
	}
	afterLines := paritySelectedIndexLines(t, dir)
	if len(afterLines) != len(beforeLines) {
		t.Fatalf("index entry count = %d, want %d", len(afterLines), len(beforeLines))
	}
	for path, record := range beforeLines {
		if path == "selected.txt" {
			continue
		}
		if afterLines[path] != record {
			t.Fatalf("unrelated index entry %s changed: %q -> %q", path, record, afterLines[path])
		}
	}
	if beforeIndex == nil || len(parityReadSelectedIndex(t, dir)) == 0 {
		t.Fatal("real index disappeared during selected commit")
	}
}

func TestParitySelectedCommitHookRejectionPreservesState(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell hooks are exercised on POSIX")
	}
	dir := paritySelectedRepo(t, map[string]string{
		"README.md":    "readme base\n",
		"selected.txt": "selected base\n",
	})
	parityWriteSelectedFile(t, dir, "README.md", "readme staged\n")
	runGit(t, dir, "add", "README.md")
	parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")
	parityInstallSelectedHook(t, dir, "pre-commit", "#!/bin/sh\necho rejected >&2\nexit 1\n")

	beforeHead := paritySelectedHead(t, dir)
	beforeIndex := parityReadSelectedIndex(t, dir)
	session := parityOpenSelectedSession(t, dir)
	_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
		Summary:        "rejected",
		Paths:          []string{"selected.txt"},
		ExpectedHead:   beforeHead,
		ExpectedBranch: "main",
	})
	if err == nil {
		t.Fatal("CommitSelected succeeded with a rejecting pre-commit hook")
	}
	if got := paritySelectedHead(t, dir); got != beforeHead {
		t.Fatalf("HEAD = %q, want %q", got, beforeHead)
	}
	if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
		t.Fatal("real index changed after hook rejection")
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--cached", "--name-only")); got != "README.md" {
		t.Fatalf("staged paths = %q, want README.md", got)
	}
	if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--name-only")); got != "selected.txt" {
		t.Fatalf("unstaged paths = %q, want selected.txt", got)
	}
	if got := parityReadSelectedFile(t, dir, "selected.txt"); got != "selected changed\n" {
		t.Fatalf("selected.txt worktree = %q", got)
	}
}

func TestParitySelectedCommitRejectsUnsafeSelections(t *testing.T) {
	t.Run("stale head and branch", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{"selected.txt": "base\n"})
		parityWriteSelectedFile(t, dir, "selected.txt", "changed\n")
		head := paritySelectedHead(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "stale head", Paths: []string{"selected.txt"},
			ExpectedHead: "0000000000000000000000000000000000000000", ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitStale) {
			t.Fatalf("stale head error = %v, want ErrSelectedCommitStale", err)
		}
		_, err = session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "stale branch", Paths: []string{"selected.txt"},
			ExpectedHead: head, ExpectedBranch: "other",
		})
		if !errors.Is(err, ErrSelectedCommitStale) {
			t.Fatalf("stale branch error = %v, want ErrSelectedCommitStale", err)
		}
		if got := paritySelectedHead(t, dir); got != head {
			t.Fatalf("HEAD moved to %q", got)
		}
	})

	t.Run("partly staged file", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{"part.txt": "one\n"})
		parityWriteSelectedFile(t, dir, "part.txt", "one\nstaged\n")
		runGit(t, dir, "add", "part.txt")
		parityWriteSelectedFile(t, dir, "part.txt", "one\nstaged\nunstaged\n")
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "partial", Paths: []string{"part.txt"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitPartial) {
			t.Fatalf("error = %v, want ErrSelectedCommitPartial", err)
		}
		if got := paritySelectedHead(t, dir); got != beforeHead {
			t.Fatalf("HEAD = %q, want %q", got, beforeHead)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed after partial-file refusal")
		}
	})

	t.Run("literal pathspec catches special-name partial file", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("colon and asterisk are not valid Windows file names")
		}
		const name = "[:]*"
		dir := paritySelectedRepo(t, map[string]string{name: "base\n"})
		parityWriteSelectedFile(t, dir, name, "staged\n")
		runGit(t, dir, "--literal-pathspecs", "add", "--", name)
		parityWriteSelectedFile(t, dir, name, "staged\nworktree\n")
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "special partial", Paths: []string{name},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitPartial) {
			t.Fatalf("error = %v, want ErrSelectedCommitPartial for %q", err, name)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed for special-name partial file")
		}
	})

	t.Run("conflict blocks commit", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"conflict.txt": "base\n",
			"selected.txt": "selected base\n",
		})
		runGit(t, dir, "checkout", "-q", "-b", "side")
		parityWriteSelectedFile(t, dir, "conflict.txt", "side\n")
		runGit(t, dir, "commit", "-am", "side")
		runGit(t, dir, "checkout", "-q", "main")
		parityWriteSelectedFile(t, dir, "conflict.txt", "main\n")
		runGit(t, dir, "commit", "-am", "main")
		runGitExpectFailure(t, dir, "merge", "--no-edit", "side")
		parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "conflict", Paths: []string{"selected.txt"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitConflict) {
			t.Fatalf("error = %v, want ErrSelectedCommitConflict", err)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed after conflict refusal")
		}
	})

	t.Run("deleted directory path is refused", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"dir/nested.txt": "base\n",
			"selected.txt":   "base\n",
		})
		if err := os.RemoveAll(filepath.Join(dir, "dir")); err != nil {
			t.Fatal(err)
		}
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "directory", Paths: []string{"dir"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if err == nil || !strings.Contains(err.Error(), "select individual files rather than directory") {
			t.Fatalf("error = %v, want directory refusal", err)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed after directory refusal")
		}
	})
}

func TestParitySelectedCommitHooksAndConcurrentIndexSafety(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell hooks are exercised on POSIX")
	}

	t.Run("hook adding extra path is rolled back", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"selected.txt": "selected base\n",
			"extra.txt":    "extra base\n",
		})
		parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")
		parityWriteSelectedFile(t, dir, "extra.txt", "extra changed\n")
		parityInstallSelectedHook(t, dir, "pre-commit", "#!/bin/sh\ngit add extra.txt\n")
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "hook adds extra", Paths: []string{"selected.txt"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitHooks) {
			t.Fatalf("error = %v, want ErrSelectedCommitHooks", err)
		}
		if got := paritySelectedHead(t, dir); got != beforeHead {
			t.Fatalf("HEAD = %q, want rolled back %q", got, beforeHead)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed after hook extra-path rollback")
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--name-only")); !strings.Contains(got, "extra.txt") {
			t.Fatalf("extra.txt no longer unstaged after rollback: %q", got)
		}
	})

	t.Run("concurrent real-index change rolls back commit only", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"selected.txt": "selected base\n",
			"extra.txt":    "extra base\n",
		})
		parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")
		parityWriteSelectedFile(t, dir, "extra.txt", "extra changed\n")
		script := "#!/bin/sh\n" +
			"gitdir=\"$(git rev-parse --absolute-git-dir)\" || exit 1\n" +
			"GIT_INDEX_FILE=\"$gitdir/index\" git add extra.txt || exit 1\n"
		parityInstallSelectedHook(t, dir, "pre-commit", script)
		beforeHead := paritySelectedHead(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "index changed", Paths: []string{"selected.txt"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitIndexChanged) {
			t.Fatalf("error = %v, want ErrSelectedCommitIndexChanged", err)
		}
		if got := paritySelectedHead(t, dir); got != beforeHead {
			t.Fatalf("HEAD = %q, want rolled back %q", got, beforeHead)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--cached", "--name-only")); got != "extra.txt" {
			t.Fatalf("newer real index state = %q, want extra.txt preserved", got)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--name-only")); got != "selected.txt" {
			t.Fatalf("unstaged paths = %q, want selected.txt", got)
		}
	})

	t.Run("post-commit hook advancing HEAD is never rolled back", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"README.md":    "readme base\n",
			"selected.txt": "selected base\n",
		})
		parityWriteSelectedFile(t, dir, "README.md", "readme staged\n")
		runGit(t, dir, "add", "README.md")
		parityWriteSelectedFile(t, dir, "selected.txt", "selected changed\n")
		parityWriteSelectedFile(t, dir, "notes.txt", "untracked note\n")
		script := "#!/bin/sh\n" +
			"tree=\"$(git write-tree)\" || exit 1\n" +
			"followup=\"$(printf 'hook followup\\n' | git commit-tree \"$tree\" -p HEAD)\" || exit 1\n" +
			"branch=\"$(git symbolic-ref --short HEAD)\" || exit 1\n" +
			"git update-ref \"refs/heads/$branch\" \"$followup\" HEAD\n"
		parityInstallSelectedHook(t, dir, "post-commit", script)
		beforeHead := paritySelectedHead(t, dir)
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "selected commit", Paths: []string{"selected.txt"},
			ExpectedHead: beforeHead, ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitHeadMoved) {
			t.Fatalf("error = %v, want ErrSelectedCommitHeadMoved", err)
		}
		if !strings.Contains(err.Error(), "inspect history") {
			t.Fatalf("error %q does not tell the user to inspect history", err)
		}
		followup := paritySelectedHead(t, dir)
		if followup == beforeHead {
			t.Fatal("post-commit follow-up commit was rolled back")
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "rev-list", "--count", "HEAD")); got != "3" {
			t.Fatalf("commit count = %q, want 3 (base, selected, followup)", got)
		}
		parents := strings.Fields(strings.TrimSpace(gitOutput(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
		if len(parents) != 2 || parents[1] == beforeHead {
			t.Fatalf("follow-up parents = %v, want a parent on top of the selected commit", parents)
		}
		selectedCommit := parents[1]
		if got := strings.TrimSpace(gitOutput(t, dir, "diff-tree", "--no-commit-id", "--name-only", "-r", beforeHead, selectedCommit)); got != "selected.txt" {
			t.Fatalf("selected commit paths = %q, want selected.txt", got)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index was written after HEAD had already advanced")
		}
		if got := gitOutput(t, dir, "show", ":README.md"); got != "readme staged\n" {
			t.Fatalf("index README = %q, want staged content preserved", got)
		}
		if got := gitOutput(t, dir, "status", "--porcelain", "--", "notes.txt"); got != "?? notes.txt\n" {
			t.Fatalf("notes status = %q, want untracked", got)
		}
	})
}

func TestParitySelectedCommitAmendAndUnborn(t *testing.T) {
	t.Run("amend preserves unrelated staged index", func(t *testing.T) {
		dir := paritySelectedRepo(t, map[string]string{
			"README.md":    "readme base\n",
			"selected.txt": "selected base\n",
		})
		oldHead := paritySelectedHead(t, dir)
		parityWriteSelectedFile(t, dir, "README.md", "readme staged\n")
		runGit(t, dir, "add", "README.md")
		parityWriteSelectedFile(t, dir, "selected.txt", "selected amended\n")
		session := parityOpenSelectedSession(t, dir)
		result, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "amended subject", Amend: true, Paths: []string{"selected.txt"},
			ExpectedHead: oldHead, ExpectedBranch: "main",
		})
		if err != nil {
			t.Fatalf("CommitSelected amend: %v", err)
		}
		if result.Hash == "" || result.Hash == oldHead {
			t.Fatalf("amended hash = %q, old = %q", result.Hash, oldHead)
		}
		parents := strings.Fields(strings.TrimSpace(gitOutput(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
		if len(parents) != 1 || parents[0] != result.Hash {
			t.Fatalf("amended root parents = %v, want none", parents)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "log", "-1", "--format=%s")); got != "amended subject" {
			t.Fatalf("amended subject = %q", got)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff-tree", "--no-commit-id", "--name-only", "-r", oldHead, result.Hash)); got != "selected.txt" {
			t.Fatalf("amended paths = %q, want selected.txt", got)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--cached", "--name-only")); got != "README.md" {
			t.Fatalf("staged paths = %q, want README.md", got)
		}
		if got := gitOutput(t, dir, "show", ":README.md"); got != "readme staged\n" {
			t.Fatalf("index README = %q", got)
		}
		if got := gitOutput(t, dir, "show", "HEAD:README.md"); got != "readme base\n" {
			t.Fatalf("HEAD README = %q", got)
		}
	})

	t.Run("unborn branch commits selected file only", func(t *testing.T) {
		dir := paritySelectedUnbornRepo(t, map[string]string{
			"first.txt":  "first\n",
			"second.txt": "second\n",
		})
		session := parityOpenSelectedSession(t, dir)
		result, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "first commit", Paths: []string{"first.txt"},
			ExpectedHead: "", ExpectedBranch: "main",
		})
		if err != nil {
			t.Fatalf("CommitSelected unborn: %v", err)
		}
		if got := paritySelectedHead(t, dir); got != result.Hash {
			t.Fatalf("HEAD = %q, want %q", got, result.Hash)
		}
		parents := strings.Fields(strings.TrimSpace(gitOutput(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
		if len(parents) != 1 {
			t.Fatalf("root commit parents = %v, want none", parents)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", "HEAD")); got != "first.txt" {
			t.Fatalf("root commit paths = %q, want first.txt", got)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "ls-files")); got != "first.txt" {
			t.Fatalf("index files = %q, want first.txt", got)
		}
		if got := gitOutput(t, dir, "status", "--porcelain", "--", "second.txt"); got != "?? second.txt\n" {
			t.Fatalf("second.txt status = %q, want untracked", got)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "diff", "--name-only")); got != "" {
			t.Fatalf("unstaged after unborn commit = %q", got)
		}
	})

	t.Run("unborn extra hook path deletes the new branch", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("shell hooks are exercised on POSIX")
		}
		dir := paritySelectedUnbornRepo(t, map[string]string{
			"first.txt":  "first\n",
			"second.txt": "second\n",
		})
		parityInstallSelectedHook(t, dir, "pre-commit", "#!/bin/sh\ngit add second.txt\n")
		beforeIndex := parityReadSelectedIndex(t, dir)
		session := parityOpenSelectedSession(t, dir)
		_, err := session.CommitSelected(context.Background(), SelectedCommitRequest{
			Summary: "first commit", Paths: []string{"first.txt"},
			ExpectedHead: "", ExpectedBranch: "main",
		})
		if !errors.Is(err, ErrSelectedCommitHooks) {
			t.Fatalf("error = %v, want ErrSelectedCommitHooks", err)
		}
		if err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "--quiet", "HEAD").Run(); err == nil {
			t.Fatal("HEAD exists after unborn rollback")
		}
		if refs := strings.TrimSpace(gitOutput(t, dir, "for-each-ref", "--format=%(refname)", "refs/heads")); refs != "" {
			t.Fatalf("branch refs after unborn rollback = %q, want none", refs)
		}
		if got := strings.TrimSpace(gitOutput(t, dir, "symbolic-ref", "--short", "HEAD")); got != "main" {
			t.Fatalf("symbolic HEAD = %q, want main", got)
		}
		if got := parityReadSelectedIndex(t, dir); string(got) != string(beforeIndex) {
			t.Fatal("real index changed after unborn rollback")
		}
		status := gitOutput(t, dir, "status", "--porcelain")
		if !strings.Contains(status, "?? first.txt") || !strings.Contains(status, "?? second.txt") {
			t.Fatalf("unborn worktree status = %q, want both files untracked", status)
		}
	})
}

func TestParityWorkingTreeDiffReadsFullChange(t *testing.T) {
	dir := paritySelectedRepo(t, map[string]string{"example.go": "one\ntwo\n"})
	session := parityOpenSelectedSession(t, dir)
	parityWriteSelectedFile(t, dir, "example.go", "one\nTWO\n")
	diff, err := session.WorkingTreeDiff(context.Background(),
		File{Path: "example.go", Tracked: true, Unstaged: true}, DiffOptions{ContextLines: 3})
	if err != nil {
		t.Fatalf("WorkingTreeDiff unstaged: %v", err)
	}
	if diff.Kind != "WorkingTree" || !strings.Contains(diff.Patch, "-two") || !strings.Contains(diff.Patch, "+TWO") {
		t.Fatalf("unstaged working-tree diff = %+v", diff)
	}
	parityWriteSelectedFile(t, dir, "example.go", "one\nSTAGED\n")
	runGit(t, dir, "add", "example.go")
	parityWriteSelectedFile(t, dir, "example.go", "one\nSTAGED\nWORKTREE\n")
	diff, err = session.WorkingTreeDiff(context.Background(),
		File{Path: "example.go", Tracked: true, Staged: true, Unstaged: true}, DiffOptions{ContextLines: 3})
	if err != nil {
		t.Fatalf("WorkingTreeDiff partial: %v", err)
	}
	for _, want := range []string{"-two", "+STAGED", "+WORKTREE"} {
		if !strings.Contains(diff.Patch, want) {
			t.Fatalf("partial working-tree diff missing %q: %s", want, diff.Patch)
		}
	}
	parityWriteSelectedFile(t, dir, "notes.txt", "hello\n")
	diff, err = session.WorkingTreeDiff(context.Background(), File{Path: "notes.txt"}, DiffOptions{ContextLines: 3})
	if err != nil {
		t.Fatalf("WorkingTreeDiff untracked: %v", err)
	}
	if diff.Kind != "Untracked" || !strings.Contains(diff.Patch, "+hello") {
		t.Fatalf("untracked working-tree diff = %+v", diff)
	}
}
