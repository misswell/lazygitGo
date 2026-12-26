package repository

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// mergeAutoFile is a snapshot of an individual piece of merge metadata.
// Only regular files are accepted: symlinks and special files are not ours to remove.
type mergeAutoFile struct {
	present bool
	data    []byte
	info    os.FileInfo
}

func mergeAutoReadFile(path string) (mergeAutoFile, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return mergeAutoFile{}, nil
	}
	if err != nil {
		return mergeAutoFile{}, err
	}
	if !info.Mode().IsRegular() {
		return mergeAutoFile{}, mergeAutoUnavailable("merge metadata is not a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return mergeAutoFile{}, err
	}
	return mergeAutoFile{true, data, info}, nil
}

func mergeAutoSameFile(path string, saved mergeAutoFile) error {
	now, err := mergeAutoReadFile(path)
	if err != nil {
		return err
	}
	if now.present != saved.present || (now.present && (!os.SameFile(now.info, saved.info) || !bytes.Equal(now.data, saved.data))) {
		return mergeAutoUnavailable("merge metadata changed; commit manually")
	}
	return nil
}

func mergeAutoLock(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("lock %s: %w", filepath.Base(path), err)
	}
	owned, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	return func() {
		file.Close()
		if current, err := os.Lstat(path); err == nil && os.SameFile(owned, current) {
			_ = os.Remove(path)
		}
	}, nil
}

func (s *gitSession) mergeAutoPath(ctx context.Context, args ...string) (string, error) {
	out, err := s.selectedGit(ctx, nil, args...)
	if err != nil {
		return "", err
	}
	value := strings.TrimSuffix(out, "\n")
	if value == "" || strings.ContainsAny(value, "\r\n") || !filepath.IsAbs(value) {
		return "", mergeAutoUnavailable("unsupported Git path")
	}
	return filepath.Clean(value), nil
}

func (s *gitSession) mergeAutoHooksSupported(ctx context.Context, env []string) error {
	// Detached pre-publication execution cannot preserve post-commit or ref
	// transaction semantics, so their presence requires a manual commit.
	for _, name := range []string{"pre-commit", "prepare-commit-msg", "commit-msg", "post-commit", "reference-transaction"} {
		args := []string{"rev-parse", "--path-format=absolute", "--git-path", "hooks/" + name}
		real, err := s.selectedGit(ctx, nil, args...)
		if err != nil {
			return err
		}
		isolated, err := s.selectedGit(ctx, env, args...)
		if err != nil {
			return err
		}
		real, isolated = strings.TrimSpace(real), strings.TrimSpace(isolated)
		if real == "" || filepath.Clean(real) != filepath.Clean(isolated) {
			return mergeAutoUnavailable("isolated Git hooks configuration differs; commit manually")
		}
		if name == "post-commit" || name == "reference-transaction" {
			if _, err := os.Lstat(real); err == nil {
				return mergeAutoUnavailable(name + " hook requires a manual commit")
			} else if !os.IsNotExist(err) {
				return err
			}
		}
	}
	return nil
}

func (s *gitSession) mergeAutoRejectUnsafeHooks(ctx context.Context) error {
	for _, name := range []string{"post-commit", "reference-transaction"} {
		path, err := s.mergeAutoPath(ctx, "rev-parse", "--path-format=absolute", "--git-path", "hooks/"+name)
		if err != nil {
			return err
		}
		if _, err := os.Lstat(path); err == nil {
			return mergeAutoUnavailable(name + " hook requires a manual commit")
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func (s *gitSession) mergeAutoPrivateIndex(ctx context.Context, env []string) (string, error) {
	entries, err := s.selectedGit(ctx, env, "ls-files", "--stage", "-z")
	if err != nil {
		return "", err
	}
	flags, err := s.selectedGit(ctx, env, "ls-files", "-v", "-z")
	if err != nil {
		return "", err
	}
	return entries + "\x00" + flags, nil
}

func (s *gitSession) commitResolvedMergeIsolated(ctx context.Context, expected ResolvedMergeAutoCommit, summary, description string) error {
	if !s.ResolvedMergeAutoCommitSupported() {
		return mergeAutoUnavailable("only local Git worktrees are supported")
	}
	summary = strings.TrimSpace(summary)
	if summary == "" || strings.ContainsAny(summary, "\r\n\x00") || strings.ContainsRune(description, '\x00') {
		return mergeAutoUnavailable("invalid commit message")
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	if err := s.verifyResolvedMergeAuto(ctx, expected); err != nil {
		return err
	}
	if err := s.mergeAutoRejectUnsafeHooks(ctx); err != nil {
		return err
	}
	label := "Commit " + summary
	return s.runWorkspaceMutation(ctx, OperationCommit, label, true, func() error {
		return s.commitResolvedMergeIsolatedLocked(ctx, expected, summary, description)
	}, func(ctx context.Context) (WorkSnapshot, error) {
		return s.captureWorkSnapshotWithIgnored(ctx, RecoverySnapshotKind, label, nil,
			workspaceArchiveScope{AllIgnored: false})
	})
}

func (s *gitSession) commitResolvedMergeIsolatedLocked(ctx context.Context, expected ResolvedMergeAutoCommit, summary, description string) error {
	if err := s.verifyResolvedMergeAuto(ctx, expected); err != nil {
		return err
	}
	branch, err := s.selectedGit(ctx, nil, "symbolic-ref", "-q", "HEAD")
	if err != nil {
		return mergeAutoUnavailable("detached HEAD requires a manual commit")
	}
	branch = strings.TrimSpace(branch)
	if !strings.HasPrefix(branch, "refs/heads/") {
		return mergeAutoUnavailable("unsupported HEAD reference")
	}
	gitdir, err := s.mergeAutoPath(ctx, "rev-parse", "--path-format=absolute", "--absolute-git-dir")
	if err != nil {
		return err
	}
	common, err := s.mergeAutoPath(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	index, err := s.mergeAutoPath(ctx, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return err
	}
	indexFile, err := mergeAutoReadFile(index)
	if err != nil || !indexFile.present {
		return mergeAutoUnavailable("cannot read the real index")
	}
	names := []string{"MERGE_HEAD", "MERGE_MSG", "MERGE_MODE", "AUTO_MERGE"}
	metadata := make(map[string]mergeAutoFile, len(names))
	for _, name := range names {
		f, err := mergeAutoReadFile(filepath.Join(gitdir, name))
		if err != nil {
			return err
		}
		metadata[name] = f
	}
	if !metadata["MERGE_HEAD"].present || strings.TrimSpace(string(metadata["MERGE_HEAD"].data)) != expected.MergeHeadSHA {
		return mergeAutoUnavailable("merge head changed")
	}
	private, err := os.MkdirTemp(gitdir, "ugitgo-merge-")
	if err != nil {
		return err
	}
	privateInfo, err := os.Lstat(private)
	if err != nil {
		return err
	}
	defer func() {
		if current, err := os.Lstat(private); err == nil && os.SameFile(privateInfo, current) {
			_ = os.RemoveAll(private)
		}
	}()
	for name, data := range map[string][]byte{"HEAD": []byte(expected.HeadSHA + "\n"), "commondir": []byte(common + "\n"), "index": indexFile.data} {
		if err := os.WriteFile(filepath.Join(private, name), data, 0600); err != nil {
			return err
		}
	}
	for _, name := range []string{"MERGE_HEAD", "MERGE_MSG", "MERGE_MODE"} {
		if f := metadata[name]; f.present {
			if err := os.WriteFile(filepath.Join(private, name), f.data, 0600); err != nil {
				return err
			}
		}
	}
	env := []string{"GIT_DIR=" + private, "GIT_COMMON_DIR=" + common, "GIT_WORK_TREE=" + s.git.RepoPaths.WorktreePath(), "GIT_INDEX_FILE=" + filepath.Join(private, "index"), GitHookJudgedEnv + "=1"}
	realConfig, err := s.selectedGit(ctx, nil, "config", "--list", "-z")
	if err != nil {
		return err
	}
	privateConfig, err := s.selectedGit(ctx, env, "config", "--list", "-z")
	if err != nil || realConfig != privateConfig {
		return mergeAutoUnavailable("isolated Git configuration differs; commit manually")
	}
	if err := s.mergeAutoHooksSupported(ctx, env); err != nil {
		return err
	}
	tree, err := s.selectedGit(ctx, env, "write-tree")
	if err != nil || strings.TrimSpace(tree) != expected.IndexTree {
		return mergeAutoUnavailable("private index differs from the verified tree")
	}
	if err := s.verifyResolvedMergeAuto(ctx, expected); err != nil {
		return err
	}
	privateIndex, err := s.mergeAutoPrivateIndex(ctx, env)
	if err != nil {
		return err
	}
	args := []string{"commit", "-m", summary}
	if description != "" {
		args = append(args, "-m", description)
	}
	if output, err := s.selectedGit(ctx, env, args...); err != nil {
		return fmt.Errorf("create isolated merge commit: %w: %s", err, strings.TrimSpace(output))
	}
	commit, err := s.selectedGit(ctx, env, "rev-parse", "--verify", "HEAD")
	if err != nil {
		return err
	}
	commit = strings.TrimSpace(commit)
	if !validMergeAutoObject(commit) {
		return mergeAutoUnavailable("invalid isolated commit")
	}
	parents, err := s.selectedGit(ctx, env, "rev-list", "--parents", "-n", "1", commit)
	if err != nil {
		return err
	}
	fields := strings.Fields(parents)
	if len(fields) != 3 || fields[0] != commit || fields[1] != expected.HeadSHA || fields[2] != expected.MergeHeadSHA {
		return mergeAutoUnavailable("isolated commit has unexpected parents")
	}
	committedTree, err := s.selectedGit(ctx, env, "rev-parse", commit+"^{tree}")
	if err != nil || strings.TrimSpace(committedTree) != expected.IndexTree {
		return mergeAutoUnavailable("a hook changed the committed index; commit manually")
	}
	privateTree, err := s.selectedGit(ctx, env, "write-tree")
	if err != nil || strings.TrimSpace(privateTree) != expected.IndexTree {
		return mergeAutoUnavailable("a hook changed the private index; commit manually")
	}
	privateIndexAfter, err := s.mergeAutoPrivateIndex(ctx, env)
	if err != nil || privateIndexAfter != privateIndex {
		return mergeAutoUnavailable("a hook changed the private index; commit manually")
	}
	if err := s.mergeAutoHooksSupported(ctx, env); err != nil {
		return err
	}
	releaseIndex, err := mergeAutoLock(index + ".lock")
	if err != nil {
		return err
	}
	defer releaseIndex()
	// Once publication starts it is not cancellable; otherwise a successful
	// update-ref interrupted at process exit could be mistaken for a failure.
	finalCtx := context.Background()
	currentBranch, err := s.selectedGit(finalCtx, nil, "symbolic-ref", "-q", "HEAD")
	if err != nil || strings.TrimSpace(currentBranch) != branch {
		return mergeAutoUnavailable("branch changed before publication")
	}
	currentHead, err := s.selectedCurrentHead(finalCtx)
	if err != nil || currentHead != expected.HeadSHA {
		return mergeAutoUnavailable("HEAD changed before publication")
	}
	if err := mergeAutoSameFile(index, indexFile); err != nil {
		return mergeAutoUnavailable("real index changed before publication")
	}
	for _, name := range names {
		if err := mergeAutoSameFile(filepath.Join(gitdir, name), metadata[name]); err != nil {
			return err
		}
	}
	if err := s.mergeAutoHooksSupported(finalCtx, env); err != nil {
		return err
	}
	finalConfig, err := s.selectedGit(finalCtx, nil, "config", "--list", "-z")
	if err != nil || finalConfig != realConfig {
		return mergeAutoUnavailable("Git configuration changed before publication")
	}
	// Git takes the reference locks itself. Do not hold HEAD.lock while it
	// updates the branch and its reflog.
	currentBranch, err = s.selectedGit(finalCtx, nil, "symbolic-ref", "-q", "HEAD")
	if err != nil || strings.TrimSpace(currentBranch) != branch {
		return mergeAutoUnavailable("branch changed before publication")
	}
	if _, err := s.selectedGit(finalCtx, nil, "update-ref", "--no-deref", "-m", "ugitgo: merge commit", branch, commit, expected.HeadSHA); err != nil {
		return fmt.Errorf("publish merge commit: %w", err)
	}
	currentBranch, branchErr := s.selectedGit(finalCtx, nil, "symbolic-ref", "-q", "HEAD")
	currentHead, headErr := s.selectedCurrentHead(finalCtx)
	if branchErr != nil || strings.TrimSpace(currentBranch) != branch || headErr != nil || currentHead != commit {
		return fmt.Errorf("merge commit published to %s, but HEAD or branch changed; merge metadata was not cleaned", branch)
	}
	for _, name := range names {
		path := filepath.Join(gitdir, name)
		saved := metadata[name]
		if err := mergeAutoSameFile(path, saved); err != nil {
			return fmt.Errorf("merge committed; metadata not cleaned: %w", err)
		}
		if saved.present {
			if err := os.Remove(path); err != nil {
				return fmt.Errorf("merge committed; remove %s: %w", name, err)
			}
		}
	}
	return s.verifyResolvedMergeAutoResult(expected)
}
