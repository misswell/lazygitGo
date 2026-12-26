package repository

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mergeAutoFixture(t *testing.T) (string, ResolvedMergeAutoCommitSession, ResolvedMergeAutoCommit) {
	t.Helper()
	dir := fileRecoveryUURepository(t, false)
	if err := os.WriteFile(filepath.Join(dir, "already.txt"), []byte("staged before resolution\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "already.txt")
	session, err := openFullRepositorySessionForTest((Opener{}).Open(context.Background(), dir))
	if err != nil {
		t.Fatal(err)
	}
	auto := session.(ResolvedMergeAutoCommitSession)
	token, err := auto.ResolveConflictAndStage(context.Background(), File{Path: "f.txt", HasMergeConflicts: true}, true)
	if err != nil || !token.Valid() {
		t.Fatalf("resolution token: %+v, %v", token, err)
	}
	return dir, auto, token
}

func TestProfessionalMergeAutoRealCommitAndDuplicate(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err != nil {
		t.Fatal(err)
	}
	parents := strings.Fields(string(fileRecoveryGitBytes(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
	if len(parents) != 3 || parents[1] != token.HeadSHA || parents[2] != token.MergeHeadSHA {
		t.Fatalf("parents: %v", parents)
	}
	if got := string(fileRecoveryGitBytes(t, dir, "show", "HEAD:already.txt")); got != "staged before resolution\n" {
		t.Fatalf("staged content: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "MERGE_HEAD")); !os.IsNotExist(err) {
		t.Fatalf("merge metadata remains: %v", err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("duplicate commit succeeded")
	}
}

func TestProfessionalMergeAutoRejectsChangedIndex(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "already.txt"), []byte("unexpected\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "already.txt")
	err := auto.CommitResolvedMerge(context.Background(), token, "merge", "")
	if !errors.Is(err, ErrResolvedMergeAutoCommitUnavailable) {
		t.Fatalf("changed index: %v", err)
	}
	if head := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); head != token.HeadSHA {
		t.Fatalf("HEAD advanced: %s", head)
	}
}

func TestProfessionalMergeAutoHookFailureAllowsManualRetry(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nprintf ran > .git/auto-hook-ran\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("failing hook accepted")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "auto-hook-ran")); err != nil {
		t.Fatalf("commit was rejected without executing the hook: %v", err)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "commit", "-m", "manual retry")
	parents := strings.Fields(string(fileRecoveryGitBytes(t, dir, "rev-list", "--parents", "-n", "1", "HEAD")))
	if len(parents) != 3 || parents[1] != token.HeadSHA || parents[2] != token.MergeHeadSHA {
		t.Fatalf("manual merge parents: %v", parents)
	}
}

func TestProfessionalMergeAutoRejectsChangedMergeHead(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	if err := os.WriteFile(filepath.Join(dir, ".git", "MERGE_HEAD"), []byte(token.HeadSHA+"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); !errors.Is(err, ErrResolvedMergeAutoCommitUnavailable) {
		t.Fatalf("changed merge head: %v", err)
	}
	if head := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); head != token.HeadSHA {
		t.Fatalf("HEAD advanced: %s", head)
	}
}

func TestProfessionalMergeAutoRejectsChangedIndexFlags(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	runGit(t, dir, "update-index", "--assume-unchanged", "already.txt")
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); !errors.Is(err, ErrResolvedMergeAutoCommitUnavailable) {
		t.Fatalf("changed index flags: %v", err)
	}
}

func TestProfessionalMergeAutoBaselineRejectsChangesBeforeResolution(t *testing.T) {
	dir := fileRecoveryUURepository(t, false)
	session, err := openFullRepositorySessionForTest((Opener{}).Open(context.Background(), dir))
	if err != nil {
		t.Fatal(err)
	}
	auto := session.(ResolvedMergeAutoCommitSession)
	head := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD")))
	mergeHead := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "MERGE_HEAD")))
	baseline, err := auto.CaptureResolvedMergeBaseline(context.Background(), head, mergeHead, []string{"f.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "unexpected.txt"), []byte("unexpected staged content\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "unexpected.txt")
	token, err := auto.ResolveConflictAndStageChecked(context.Background(), File{Path: "f.txt", HasMergeConflicts: true}, true, baseline)
	if err != nil {
		t.Fatal(err)
	}
	if token.Valid() || token.Unavailable == "" {
		t.Fatalf("changed baseline accepted: %+v", token)
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); got != head {
		t.Fatalf("HEAD changed: %s", got)
	}
	if got := string(fileRecoveryGitBytes(t, dir, "show", ":unexpected.txt")); got != "unexpected staged content\n" {
		t.Fatalf("staged content lost: %q", got)
	}
}

func TestProfessionalMergeAutoRejectsHookIndexMutation(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "unrelated.txt"), []byte("not approved\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ngit add -- unrelated.txt\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("hook-added content was published")
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); got != token.HeadSHA {
		t.Fatalf("HEAD moved: %s", got)
	}
	if got := string(fileRecoveryGitBytes(t, dir, "diff", "--cached", "--name-only")); strings.Contains(got, "unrelated.txt") {
		t.Fatalf("real index was modified: %s", got)
	}
}

func TestProfessionalMergeAutoRejectsExternalIndexChangeDuringHook(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	if err := os.WriteFile(filepath.Join(dir, "external.txt"), []byte("external staging\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	script := "#!/bin/sh\nunset GIT_DIR GIT_COMMON_DIR GIT_INDEX_FILE GIT_WORK_TREE\ngit add -- external.txt\n"
	if err := os.WriteFile(hook, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("external index change was published")
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); got != token.HeadSHA {
		t.Fatalf("HEAD moved: %s", got)
	}
	if got := string(fileRecoveryGitBytes(t, dir, "show", ":external.txt")); got != "external staging\n" {
		t.Fatalf("external staging was lost: %q", got)
	}
}

func TestProfessionalMergeAutoRejectsConcurrentHeadMovement(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	script := "#!/bin/sh\ngit update-ref refs/heads/main " + token.MergeHeadSHA + " " + token.HeadSHA + "\n"
	if err := os.WriteFile(hook, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("concurrent HEAD change was overwritten")
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); got != token.MergeHeadSHA {
		t.Fatalf("concurrent HEAD not preserved: %s", got)
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "MERGE_HEAD"))); got != token.MergeHeadSHA {
		t.Fatalf("merge metadata changed: %s", got)
	}
}

func TestProfessionalMergeAutoRejectsBranchSwitchAtSameHead(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	runGit(t, dir, "branch", "other", token.HeadSHA)
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	script := "#!/bin/sh\nunset GIT_DIR GIT_COMMON_DIR GIT_INDEX_FILE GIT_WORK_TREE\ngit symbolic-ref HEAD refs/heads/other\n"
	if err := os.WriteFile(hook, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("branch switch at the same HEAD was accepted")
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "symbolic-ref", "HEAD"))); got != "refs/heads/other" {
		t.Fatalf("concurrent branch switch was changed: %s", got)
	}
	for _, branch := range []string{"main", "other"} {
		if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", branch))); got != token.HeadSHA {
			t.Fatalf("branch %s moved: %s", branch, got)
		}
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "MERGE_HEAD"))); got != token.MergeHeadSHA {
		t.Fatalf("merge metadata changed: %s", got)
	}
}

func TestProfessionalMergeAutoRejectsPostCommitHookBeforeRunningIt(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	hook := filepath.Join(dir, ".git", "hooks", "post-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nprintf ran > .git/post-commit-ran\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("post-commit hook should require manual commit")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git", "post-commit-ran")); !os.IsNotExist(err) {
		t.Fatalf("post-commit hook ran before publication: %v", err)
	}
	if got := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); got != token.HeadSHA {
		t.Fatalf("HEAD moved: %s", got)
	}
}

func TestProfessionalMergeAutoDoesNotRemoveAnotherIndexLock(t *testing.T) {
	dir, auto, token := mergeAutoFixture(t)
	lock := filepath.Join(dir, ".git", "index.lock")
	if err := os.WriteFile(lock, []byte("other process"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := auto.CommitResolvedMerge(context.Background(), token, "merge", ""); err == nil {
		t.Fatal("commit ignored an existing lock")
	}
	if got, err := os.ReadFile(lock); err != nil || string(got) != "other process" {
		t.Fatalf("other lock changed: %q, %v", got, err)
	}
	if head := strings.TrimSpace(string(fileRecoveryGitBytes(t, dir, "rev-parse", "HEAD"))); head != token.HeadSHA {
		t.Fatalf("HEAD advanced: %s", head)
	}
}
