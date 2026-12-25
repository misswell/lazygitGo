package repository

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	pathpkg "path"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/jesseduffield/lazygit/pkg/commands/models"
)

var (
	// ErrSelectedCommitUnsupported means the checkout cannot commit an
	// independent selection safely. Remote checkouts, jj workspaces and bare
	// repositories keep using the ordinary Git index workflow.
	ErrSelectedCommitUnsupported = errors.New("selected commit is unavailable for this repository")
	// ErrSelectedCommitStale means HEAD, the branch or a chosen path changed
	// since the selection was made.
	ErrSelectedCommitStale = errors.New("selected commit is stale")
	// ErrSelectedCommitConflict means the index still has unmerged entries.
	ErrSelectedCommitConflict = errors.New("resolve conflicts before committing selected files")
	// ErrSelectedCommitPartial means a chosen path is partly staged. Its two
	// sides cannot be represented by one whole-file pending choice safely.
	ErrSelectedCommitPartial = errors.New("selected file is partly staged")
	// ErrSelectedCommitInProgress means an operation is waiting to be finished
	// or aborted before a normal selected commit is allowed.
	ErrSelectedCommitInProgress = errors.New("finish or abort the current operation before committing selected files")
	// ErrSelectedCommitHooks means a hook changed the temporary index so the
	// resulting commit no longer contained exactly the chosen paths.
	ErrSelectedCommitHooks = errors.New("a commit hook changed files outside the selected paths")
	// ErrSelectedCommitIndexChanged means the real index changed while the
	// selected commit was being created. The new commit is rolled back and the
	// newer index state is left untouched.
	ErrSelectedCommitIndexChanged = errors.New("the Git index changed while committing selected files")
	// ErrSelectedCommitHeadMoved means HEAD, its branch or its parent chain no
	// longer matches this selected commit operation. No branch or index ref is
	// moved in that case, because another commit may already sit on top.
	ErrSelectedCommitHeadMoved = errors.New("HEAD moved while creating the selected commit; inspect history; branch and index were left unchanged")
)

// SelectedCommitRequest commits the working-tree state of exactly Paths.
// ExpectedHead and ExpectedBranch bind the request to the snapshot the user
// approved; an empty ExpectedHead means an unborn branch and an empty
// ExpectedBranch means detached HEAD.
type SelectedCommitRequest struct {
	Summary        string
	Description    string
	Paths          []string
	Amend          bool
	SkipHooks      bool
	ExpectedHead   string
	ExpectedBranch string
}

// SelectedCommitResult reports the commit created by a selected commit.
type SelectedCommitResult struct {
	Hash  string
	Paths []string
}

// SelectedCommitSession is an optional capability. It is deliberately apart
// from ChangesSession so adapters that only implement ordinary Git staging
// continue to compile and fall back to the real index workflow.
type SelectedCommitSession interface {
	CommitSelected(context.Context, SelectedCommitRequest) (SelectedCommitResult, error)
}

// SelectedCommitCapability reports whether a session is a local ordinary Git
// checkout that can use independent pending selections.
type SelectedCommitCapability interface {
	SelectedCommitSupported() bool
}

// SelectedCommitRiskSession checks only the files a selected commit will add.
type SelectedCommitRiskSession interface {
	SelectedCommitRisks(context.Context, []string) ([]CommitRisk, error)
}

// WorkingTreeDiffSession reads the complete HEAD-to-working-tree diff of a
// file, including changes already present in the Git index. Independent
// pending rows use it instead of the one-sided Diff method.
type WorkingTreeDiffSession interface {
	WorkingTreeDiff(context.Context, File, DiffOptions) (Diff, error)
}

var (
	_ SelectedCommitSession     = (*gitSession)(nil)
	_ SelectedCommitCapability  = (*gitSession)(nil)
	_ SelectedCommitRiskSession = (*gitSession)(nil)
	_ WorkingTreeDiffSession    = (*gitSession)(nil)
)

// SelectedCommitSupported limits independent pending commits to local,
// non-jj Git checkouts with a working tree.
func (s *gitSession) SelectedCommitSupported() bool {
	return s != nil && s.remote == nil && s.sshClient == nil && s.git != nil &&
		s.git.RepoPaths.WorktreePath() != "" && (s.jj == nil || !s.jj.enabled())
}

// CommitSelected builds a temporary index from HEAD, stages only the chosen
// paths there, commits through Git (so native hooks, signing and commit
// configuration still run), and then updates only those paths in the real
// index. Unrelated staged entries are never copied into the commit and are not
// reset. A failed command or a changed real index leaves the real index alone.
func (s *gitSession) CommitSelected(ctx context.Context, request SelectedCommitRequest) (SelectedCommitResult, error) {
	if err := ctx.Err(); err != nil {
		return SelectedCommitResult{}, err
	}
	if !s.SelectedCommitSupported() {
		return SelectedCommitResult{}, fmt.Errorf("%w: use Git index mode", ErrSelectedCommitUnsupported)
	}
	summary := strings.TrimSpace(request.Summary)
	if summary == "" {
		return SelectedCommitResult{}, fmt.Errorf("commit summary is required")
	}
	paths, err := normalizeSelectedPaths(request.Paths)
	if err != nil {
		return SelectedCommitResult{}, err
	}
	if len(paths) == 0 {
		return SelectedCommitResult{}, fmt.Errorf("choose at least one pending file")
	}

	unlock := s.lockWorktreeMutation()
	defer unlock()
	if err := s.preflightSelectedCommit(ctx, request, paths); err != nil {
		return SelectedCommitResult{}, err
	}

	summaryLabel := "Commit " + summary
	if request.SkipHooks {
		summaryLabel = "Commit without hooks " + summary
	}
	if request.Amend {
		summaryLabel = "Amend HEAD"
	}
	var result SelectedCommitResult
	err = s.runWorkspaceMutation(ctx, OperationCommit, summaryLabel, true, func() error {
		var commitErr error
		result, commitErr = s.commitSelectedLocked(ctx, request, summary, paths)
		return commitErr
	}, func(ctx context.Context) (WorkSnapshot, error) {
		return s.captureWorkSnapshotWithIgnored(ctx, RecoverySnapshotKind, summaryLabel, nil,
			workspaceArchiveScope{AllIgnored: false})
	})
	if err != nil {
		return SelectedCommitResult{}, err
	}
	return result, nil
}

func normalizeSelectedPaths(input []string) ([]string, error) {
	seen := make(map[string]bool, len(input))
	paths := make([]string, 0, len(input))
	for _, raw := range input {
		if raw == "" || strings.ContainsRune(raw, '\x00') || strings.HasSuffix(raw, "/") {
			return nil, fmt.Errorf("invalid selected path %q", raw)
		}
		cleaned := pathpkg.Clean(raw)
		if cleaned != raw || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") ||
			pathpkg.IsAbs(cleaned) {
			return nil, fmt.Errorf("invalid selected path %q", raw)
		}
		for _, part := range strings.Split(cleaned, "/") {
			if strings.EqualFold(part, ".git") {
				return nil, fmt.Errorf("invalid selected path %q", raw)
			}
		}
		if !seen[raw] {
			seen[raw] = true
			paths = append(paths, raw)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

func (s *gitSession) preflightSelectedCommit(ctx context.Context, request SelectedCommitRequest, paths []string) error {
	if err := s.selectedCommitReadiness(ctx, request); err != nil {
		return err
	}
	prep, err := s.prepareSelectedIndex(ctx, paths)
	if err != nil {
		return err
	}
	prep.cleanup()
	return nil
}

func (s *gitSession) selectedCommitReadiness(ctx context.Context, request SelectedCommitRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	conflicts, err := s.selectedGit(ctx, nil, "--no-optional-locks", "ls-files", "-u", "-z")
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSelectedCommitConflict, err)
	}
	if conflicts != "" {
		return ErrSelectedCommitConflict
	}
	if state := s.workingTreeState(); state.Any() {
		name := state.Effective().CommandName()
		if name == "" {
			name = "operation"
		}
		return fmt.Errorf("%w: %s", ErrSelectedCommitInProgress, name)
	}
	for _, identity := range []string{"GIT_AUTHOR_IDENT", "GIT_COMMITTER_IDENT"} {
		if _, err := s.selectedGit(ctx, nil, "var", identity); err != nil {
			return fmt.Errorf("configure Git author name and email before committing: %w", err)
		}
	}
	if err := s.selectedHeadMatches(ctx, request.ExpectedHead, request.ExpectedBranch); err != nil {
		return err
	}
	if request.Amend && request.ExpectedHead == "" {
		return fmt.Errorf("cannot amend an unborn branch")
	}
	return nil
}

func (s *gitSession) selectedHeadMatches(ctx context.Context, expectedHead, expectedBranch string) error {
	head, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return err
	}
	if head != expectedHead {
		return fmt.Errorf("%w: HEAD moved from %q to %q", ErrSelectedCommitStale, expectedHead, head)
	}
	branch, err := s.selectedCurrentBranch(ctx)
	if err != nil {
		return err
	}
	if branch != expectedBranch {
		return fmt.Errorf("%w: branch changed from %q to %q", ErrSelectedCommitStale, expectedBranch, branch)
	}
	return nil
}

func (s *gitSession) selectedCurrentHead(ctx context.Context) (string, error) {
	out, err := s.selectedGit(ctx, nil, "--no-optional-locks", "rev-parse", "--verify", "--quiet", "HEAD")
	if err == nil {
		return strings.TrimSpace(out), nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if _, symErr := s.selectedGit(ctx, nil, "--no-optional-locks", "symbolic-ref", "--quiet", "HEAD"); symErr == nil {
		return "", nil
	}
	return "", fmt.Errorf("read HEAD: %w", err)
}

func (s *gitSession) selectedCurrentBranch(ctx context.Context) (string, error) {
	out, err := s.selectedGit(ctx, nil, "--no-optional-locks", "symbolic-ref", "--quiet", "--short", "HEAD")
	if err == nil {
		return strings.TrimSpace(out), nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if _, headErr := s.selectedGit(ctx, nil, "--no-optional-locks", "rev-parse", "--verify", "--quiet", "HEAD"); headErr == nil {
		return "", nil
	}
	return "", fmt.Errorf("read current branch: %w", err)
}

type selectedIndex struct {
	name    string
	env     []string
	head    string
	base    string
	cleanup func()
}

func (s *gitSession) prepareSelectedIndex(ctx context.Context, paths []string) (selectedIndex, error) {
	if err := s.rejectSelectedPartial(ctx, paths); err != nil {
		return selectedIndex{}, err
	}
	if err := s.rejectSelectedDirectories(ctx, paths); err != nil {
		return selectedIndex{}, err
	}
	head, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return selectedIndex{}, err
	}
	name, cleanup, err := s.temporaryFile("lazygitgo-selected-index-", nil, 0o600)
	if err != nil {
		return selectedIndex{}, fmt.Errorf("create temporary index: %w", err)
	}
	if err := s.fileService().Remove(name); err != nil && !os.IsNotExist(err) {
		cleanup()
		return selectedIndex{}, fmt.Errorf("prepare temporary index: %w", err)
	}
	prep := selectedIndex{name: name, env: []string{"GIT_INDEX_FILE=" + name}, head: head, cleanup: cleanup}
	if head == "" {
		_, err = s.selectedGit(ctx, prep.env, "read-tree", "--empty")
	} else {
		_, err = s.selectedGit(ctx, prep.env, "read-tree", head)
	}
	if err != nil {
		cleanup()
		return selectedIndex{}, fmt.Errorf("initialize temporary index: %w", err)
	}
	addArgs := append([]string{"--literal-pathspecs", "add", "-A", "--"}, paths...)
	if _, err := s.selectedGit(ctx, prep.env, addArgs...); err != nil {
		cleanup()
		return selectedIndex{}, fmt.Errorf("stage selected files in temporary index: %w", err)
	}
	prep.base = head
	if prep.base == "" {
		prep.base = models.EmptyTreeCommitHash
	}
	changed, err := s.selectedGit(ctx, prep.env, "--literal-pathspecs", "diff", "--cached", "--name-only", "-z",
		"--no-renames", prep.base, "--")
	if err != nil {
		cleanup()
		return selectedIndex{}, fmt.Errorf("verify selected files: %w", err)
	}
	changedSet := selectedPathSet(changed)
	allowed := make(map[string]bool, len(paths))
	for _, path := range paths {
		allowed[path] = true
		if !changedSet[path] {
			cleanup()
			return selectedIndex{}, fmt.Errorf("%w: %s has no changes to commit", ErrSelectedCommitStale, path)
		}
	}
	for path := range changedSet {
		if !allowed[path] {
			cleanup()
			return selectedIndex{}, fmt.Errorf("temporary index changed an unselected path %q", path)
		}
	}
	return prep, nil
}

func (s *gitSession) rejectSelectedPartial(ctx context.Context, paths []string) error {
	cached, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "diff", "--cached",
		"--name-only", "-z",
		"--no-renames", "--"}, paths...)...)
	if err != nil {
		return fmt.Errorf("check staged selected files: %w", err)
	}
	unstaged, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "diff",
		"--name-only", "-z", "--no-renames", "--"}, paths...)...)
	if err != nil {
		return fmt.Errorf("check unstaged selected files: %w", err)
	}
	stagedSet := selectedPathSet(cached)
	unstagedSet := selectedPathSet(unstaged)
	for _, path := range paths {
		if stagedSet[path] && unstagedSet[path] {
			return fmt.Errorf("%w: %s; use Git index mode or stage selected lines", ErrSelectedCommitPartial, path)
		}
	}
	return nil
}

func (s *gitSession) rejectSelectedDirectories(ctx context.Context, paths []string) error {
	stages, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "ls-files",
		"--stage", "-z", "--"},
		paths...)...)
	if err != nil {
		return fmt.Errorf("inspect selected paths: %w", err)
	}
	modes := make(map[string]string)
	for _, record := range strings.Split(stages, "\x00") {
		meta, path, ok := strings.Cut(record, "\t")
		if !ok {
			continue
		}
		fields := strings.Fields(meta)
		if len(fields) >= 3 {
			modes[path] = fields[0]
		}
	}
	for _, selected := range paths {
		for indexed := range modes {
			if strings.HasPrefix(indexed, selected+"/") {
				return fmt.Errorf("select individual files rather than directory %s", selected)
			}
		}
	}
	flags, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "ls-files", "-v",
		"-z", "--"},
		paths...)...)
	if err != nil {
		return fmt.Errorf("inspect selected index flags: %w", err)
	}
	for _, record := range strings.Split(flags, "\x00") {
		if len(record) >= 2 && (record[0] == 'S' || record[0] == 's') && record[1] == ' ' {
			return fmt.Errorf("selected path %q is sparse or skip-worktree; use Git index mode", record[2:])
		}
	}
	root := s.git.RepoPaths.WorktreePath()
	for _, path := range paths {
		full, err := s.worktreeFilePath(root, path)
		if err != nil {
			return err
		}
		info, err := s.fileService().Lstat(full)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect selected path %s: %w", path, err)
		}
		if info.IsDir() && modes[path] != "160000" {
			return fmt.Errorf("select individual files rather than directory %s", path)
		}
	}
	return nil
}

func selectedPathSet(output string) map[string]bool {
	set := make(map[string]bool)
	for _, path := range strings.Split(output, "\x00") {
		if path != "" {
			set[path] = true
		}
	}
	return set
}

type selectedIndexFingerprint struct {
	path   string
	exists bool
	size   int64
	digest [sha256.Size]byte
}

func (f selectedIndexFingerprint) equal(other selectedIndexFingerprint) bool {
	return f.path == other.path && f.exists == other.exists && f.size == other.size && f.digest == other.digest
}

func (s *gitSession) captureSelectedIndex(ctx context.Context) (selectedIndexFingerprint, error) {
	indexPath, err := s.selectedGit(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return selectedIndexFingerprint{}, fmt.Errorf("find the Git index: %w", err)
	}
	indexPath = strings.TrimSpace(indexPath)
	_, err = s.fileService().Stat(indexPath)
	if os.IsNotExist(err) {
		return selectedIndexFingerprint{path: indexPath}, nil
	}
	if err != nil {
		return selectedIndexFingerprint{}, fmt.Errorf("read the Git index: %w", err)
	}
	data, err := s.fileService().ReadFile(indexPath)
	if err != nil {
		return selectedIndexFingerprint{}, fmt.Errorf("read the Git index: %w", err)
	}
	return selectedIndexFingerprint{
		path: indexPath, exists: true, size: int64(len(data)), digest: sha256.Sum256(data),
	}, nil
}

func (s *gitSession) commitSelectedLocked(ctx context.Context, request SelectedCommitRequest, summary string, paths []string) (SelectedCommitResult, error) {
	if err := ctx.Err(); err != nil {
		return SelectedCommitResult{}, err
	}
	prep, err := s.prepareSelectedIndex(ctx, paths)
	if err != nil {
		return SelectedCommitResult{}, err
	}
	defer prep.cleanup()
	if err := s.selectedCommitReadiness(ctx, request); err != nil {
		return SelectedCommitResult{}, err
	}
	if prep.head != request.ExpectedHead {
		return SelectedCommitResult{}, fmt.Errorf("%w: temporary index base is %q, expected %q",
			ErrSelectedCommitStale, prep.head, request.ExpectedHead)
	}
	beforeIndex, err := s.captureSelectedIndex(ctx)
	if err != nil {
		return SelectedCommitResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return SelectedCommitResult{}, err
	}
	if err := s.selectedHeadMatches(ctx, request.ExpectedHead, request.ExpectedBranch); err != nil {
		return SelectedCommitResult{}, err
	}

	args := []string{"git", "commit"}
	if request.Amend {
		args = append(args, "--amend")
	}
	if request.SkipHooks {
		args = append(args, "--no-verify")
	}
	args = append(args, "-m", summary)
	if description := strings.TrimSpace(request.Description); description != "" {
		args = append(args, "-m", description)
	}
	env := append(append([]string(nil), prep.env...), GitHookJudgedEnv+"=1")
	output, commitErr := s.cmd.New(args).AddEnvVars(env...).RunWithOutput()
	if commitErr != nil {
		afterCtx := context.Background()
		afterHead, headErr := s.selectedCurrentHead(afterCtx)
		if headErr == nil && afterHead != prep.head {
			return SelectedCommitResult{}, fmt.Errorf("%w: create selected commit failed: %v: %s",
				ErrSelectedCommitHeadMoved, commitErr, strings.TrimSpace(output))
		}
		return SelectedCommitResult{}, fmt.Errorf("create selected commit: %w: %s", commitErr, strings.TrimSpace(output))
	}

	afterCtx := context.Background()
	newHead, err := s.selectedCurrentHead(afterCtx)
	if err != nil {
		return SelectedCommitResult{}, fmt.Errorf("read committed HEAD: %w", err)
	}
	if newHead == "" || newHead == prep.head {
		return SelectedCommitResult{}, fmt.Errorf("%w: Git did not leave a new commit", ErrSelectedCommitHeadMoved)
	}
	if err := s.verifySelectedCommitHead(afterCtx, prep, request.Amend, request.ExpectedBranch, newHead); err != nil {
		return SelectedCommitResult{}, err
	}
	changed, err := s.selectedCommitChangedPaths(afterCtx, prep.head, newHead)
	if err != nil {
		return SelectedCommitResult{}, err
	}
	allowed := make(map[string]bool, len(paths))
	for _, path := range paths {
		allowed[path] = true
	}
	for _, path := range changed {
		if !allowed[path] {
			rollbackErr := s.rollbackSelectedCommit(afterCtx, prep, request.Amend, newHead, request.ExpectedBranch)
			if rollbackErr != nil {
				return SelectedCommitResult{}, fmt.Errorf("%w: %s (rollback failed: %v)", ErrSelectedCommitHooks, path, rollbackErr)
			}
			return SelectedCommitResult{}, fmt.Errorf("%w: %s", ErrSelectedCommitHooks, path)
		}
	}
	changedSet := make(map[string]bool, len(changed))
	for _, path := range changed {
		changedSet[path] = true
	}
	for _, path := range paths {
		if !changedSet[path] {
			rollbackErr := s.rollbackSelectedCommit(afterCtx, prep, request.Amend, newHead, request.ExpectedBranch)
			if rollbackErr != nil {
				return SelectedCommitResult{}, fmt.Errorf("%w: %s was not committed (rollback failed: %v)", ErrSelectedCommitStale, path, rollbackErr)
			}
			return SelectedCommitResult{}, fmt.Errorf("%w: %s was not committed", ErrSelectedCommitStale, path)
		}
	}
	afterIndex, err := s.captureSelectedIndex(afterCtx)
	if err != nil {
		rollbackErr := s.rollbackSelectedCommit(afterCtx, prep, request.Amend, newHead, request.ExpectedBranch)
		if rollbackErr != nil {
			return SelectedCommitResult{}, fmt.Errorf("%w: %v (rollback failed: %v)", ErrSelectedCommitIndexChanged, err, rollbackErr)
		}
		return SelectedCommitResult{}, fmt.Errorf("%w: %v", ErrSelectedCommitIndexChanged, err)
	}
	if !beforeIndex.equal(afterIndex) {
		rollbackErr := s.rollbackSelectedCommit(afterCtx, prep, request.Amend, newHead, request.ExpectedBranch)
		if rollbackErr != nil {
			return SelectedCommitResult{}, fmt.Errorf("%w (rollback failed: %v)", ErrSelectedCommitIndexChanged, rollbackErr)
		}
		return SelectedCommitResult{}, ErrSelectedCommitIndexChanged
	}
	if err := s.verifySelectedCommitHead(afterCtx, prep, request.Amend, request.ExpectedBranch, newHead); err != nil {
		return SelectedCommitResult{}, err
	}
	resetArgs := append([]string{"--literal-pathspecs", "reset", "-q", newHead, "--"}, paths...)
	if _, err := s.selectedGit(afterCtx, nil, resetArgs...); err != nil {
		rollbackErr := s.rollbackSelectedCommit(afterCtx, prep, request.Amend, newHead, request.ExpectedBranch)
		if rollbackErr != nil {
			return SelectedCommitResult{}, fmt.Errorf("update selected index paths: %w (rollback failed: %v)", err, rollbackErr)
		}
		return SelectedCommitResult{}, fmt.Errorf("update selected index paths: %w", err)
	}
	return SelectedCommitResult{Hash: newHead, Paths: append([]string(nil), paths...)}, nil
}

func (s *gitSession) selectedCommitChangedPaths(ctx context.Context, from, to string) ([]string, error) {
	args := []string{"--no-optional-locks", "diff-tree", "--no-commit-id", "--name-only", "-r", "-z", "--no-renames"}
	if from == "" {
		args = append(args, "--root", to)
	} else {
		args = append(args, from, to)
	}
	out, err := s.selectedGit(ctx, nil, args...)
	if err != nil {
		return nil, fmt.Errorf("verify selected commit contents: %w", err)
	}
	var paths []string
	for _, path := range strings.Split(out, "\x00") {
		if path != "" {
			paths = append(paths, path)
		}
	}
	return paths, nil
}

func (s *gitSession) selectedCommitParents(ctx context.Context, commit string) ([]string, error) {
	out, err := s.selectedGit(ctx, nil, "--no-optional-locks", "rev-list", "--parents", "-n", "1", commit)
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return nil, fmt.Errorf("commit %s has no identity", commit)
	}
	return fields[1:], nil
}

// selectedCommitParentsMatch confirms the commit at HEAD is the one this
// operation created: an ordinary commit has prep.head as its only parent, an
// amended commit keeps the old HEAD's parents, and an initial commit is a root.
func (s *gitSession) selectedCommitParentsMatch(ctx context.Context, prep selectedIndex, amend bool, commit string) (bool, error) {
	got, err := s.selectedCommitParents(ctx, commit)
	if err != nil {
		return false, err
	}
	if prep.head == "" {
		return len(got) == 0, nil
	}
	if amend {
		want, err := s.selectedCommitParents(ctx, prep.head)
		if err != nil {
			return false, err
		}
		return slices.Equal(got, want), nil
	}
	return len(got) == 1 && got[0] == prep.head, nil
}

func (s *gitSession) verifySelectedCommitHead(ctx context.Context, prep selectedIndex, amend bool, expectedBranch, commit string) error {
	head, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return fmt.Errorf("%w: read HEAD: %v", ErrSelectedCommitHeadMoved, err)
	}
	if head != commit {
		return fmt.Errorf("%w: HEAD is %q instead of %q", ErrSelectedCommitHeadMoved, head, commit)
	}
	branch, err := s.selectedCurrentBranch(ctx)
	if err != nil {
		return fmt.Errorf("%w: read branch: %v", ErrSelectedCommitHeadMoved, err)
	}
	if branch != expectedBranch {
		return fmt.Errorf("%w: branch is %q instead of %q", ErrSelectedCommitHeadMoved, branch, expectedBranch)
	}
	match, err := s.selectedCommitParentsMatch(ctx, prep, amend, commit)
	if err != nil {
		return fmt.Errorf("%w: verify commit parent: %v", ErrSelectedCommitHeadMoved, err)
	}
	if !match {
		return fmt.Errorf("%w: commit %s is not the direct result of this operation",
			ErrSelectedCommitHeadMoved, commit)
	}
	return nil
}

func (s *gitSession) rollbackSelectedCommit(ctx context.Context, prep selectedIndex, amend bool, newHead, expectedBranch string) error {
	if err := s.verifySelectedCommitHead(ctx, prep, amend, expectedBranch, newHead); err != nil {
		return fmt.Errorf("refuse to roll back: %w", err)
	}
	oldHead := prep.head
	currentHead, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return err
	}
	if currentHead != newHead {
		return fmt.Errorf("HEAD moved again before rollback")
	}
	branch, err := s.selectedCurrentBranch(ctx)
	if err != nil {
		return err
	}
	if branch != expectedBranch {
		return fmt.Errorf("branch changed before rollback")
	}
	ref := "HEAD"
	if expectedBranch != "" {
		ref = "refs/heads/" + expectedBranch
	}
	if oldHead == "" {
		if expectedBranch == "" {
			return fmt.Errorf("cannot roll back an unborn detached HEAD")
		}
		if _, err := s.selectedGit(ctx, nil, "update-ref", "-m", "lazygitGo: roll back selected commit", "-d", ref, newHead); err != nil {
			return fmt.Errorf("delete rollback branch: %w", err)
		}
	} else if _, err := s.selectedGit(ctx, nil, "update-ref", "-m", "lazygitGo: roll back selected commit", ref, oldHead, newHead); err != nil {
		return fmt.Errorf("move HEAD back: %w", err)
	}
	restored, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return err
	}
	if restored != oldHead {
		return fmt.Errorf("HEAD did not return to its previous commit")
	}
	restoredBranch, err := s.selectedCurrentBranch(ctx)
	if err != nil {
		return err
	}
	if restoredBranch != expectedBranch {
		return fmt.Errorf("branch did not return to %q", expectedBranch)
	}
	return nil
}

// SelectedCommitRisks runs the same secret and large-file checks as
// StagedRisks against a temporary index containing only the chosen paths.
func (s *gitSession) SelectedCommitRisks(ctx context.Context, input []string) ([]CommitRisk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !s.SelectedCommitSupported() {
		return nil, fmt.Errorf("%w: use Git index mode", ErrSelectedCommitUnsupported)
	}
	paths, err := normalizeSelectedPaths(input)
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, nil
	}
	prep, err := s.prepareSelectedIndex(ctx, paths)
	if err != nil {
		return nil, err
	}
	defer prep.cleanup()
	raw, err := s.historyChangeGitEnv(ctx, prep.env, "", "--literal-pathspecs", "diff", "--cached", "--raw", "-z",
		"--no-renames", "--no-abbrev", "--diff-filter=AMT", prep.base, "--")
	if err != nil {
		return nil, fmt.Errorf("check selected changes: %w", err)
	}
	type staged struct {
		path, object string
		added        bool
	}
	var files []staged
	fields := strings.Split(raw, "\x00")
	for i := 0; i+1 < len(fields); i += 2 {
		meta := strings.Fields(fields[i])
		if len(meta) != 5 || meta[1] == "160000" {
			continue
		}
		files = append(files, staged{path: fields[i+1], object: meta[3], added: meta[4] == "A"})
	}
	if len(files) == 0 {
		return nil, nil
	}
	var objects strings.Builder
	for _, file := range files {
		objects.WriteString(file.object + "\n")
	}
	output, err := s.historyChangeGitEnv(ctx, prep.env, objects.String(), "cat-file", "--batch-check=%(objectsize)")
	if err != nil {
		return nil, fmt.Errorf("check selected changes: %w", err)
	}
	sizes := strings.Split(strings.TrimSpace(output), "\n")
	var risks []CommitRisk
	var scan []string
	for i, file := range files {
		var size int64
		if i < len(sizes) {
			size, _ = strconv.ParseInt(sizes[i], 10, 64)
		}
		if size >= commitRiskLargeBytes {
			risks = append(risks, CommitRisk{Kind: RiskLargeFile, Path: file.path, Bytes: size})
		}
		if file.added && secretFileName(file.path) {
			risks = append(risks, CommitRisk{Kind: RiskSecretFile, Path: file.path})
		}
		if size <= commitRiskScanBytes && len(scan) < commitRiskScanFiles {
			scan = append(scan, file.path)
		}
	}
	if len(scan) > 0 {
		args := []string{"--literal-pathspecs", "-c", "core.quotePath=false", "diff", "--cached", "-U0",
			"--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", "--src-prefix=a/", "--dst-prefix=b/",
			prep.base, "--"}
		args = append(args, scan...)
		patch, err := s.historyChangeGitEnv(ctx, prep.env, "", args...)
		if err != nil {
			return nil, fmt.Errorf("check selected changes: %w", err)
		}
		risks = append(risks, secretLines(patch)...)
	}
	return risks[:min(len(risks), commitRiskLimit)], nil
}

// WorkingTreeDiff reads HEAD-to-working-tree changes for one file. Unlike
// Diff, it includes both the Git index side and later working-tree edits, so
// independent pending rows show the complete change they would commit.
func (s *gitSession) WorkingTreeDiff(ctx context.Context, file File, options DiffOptions) (Diff, error) {
	if err := ctx.Err(); err != nil {
		return Diff{}, err
	}
	if s.remote != nil || s.sshClient != nil {
		return Diff{}, fmt.Errorf("working-tree diff is unavailable for remote repositories")
	}
	optionArgs, err := diffOptionArgs(options)
	if err != nil {
		return Diff{}, fmt.Errorf("load working-tree file diff: %w", err)
	}
	paths := fileNames(file)
	indexed, err := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "ls-files",
		"--cached", "-z", "--"},
		paths...)...)
	if err != nil {
		return Diff{}, fmt.Errorf("check working-tree path: %w", err)
	}
	known := indexed != ""
	if !known {
		head, headErr := s.selectedCurrentHead(ctx)
		if headErr != nil {
			return Diff{}, headErr
		}
		if head != "" {
			tree, treeErr := s.selectedGit(ctx, nil, append([]string{"--no-optional-locks", "--literal-pathspecs", "ls-tree", "-r",
				"--name-only", "-z", head, "--"}, paths...)...)
			if treeErr != nil {
				return Diff{}, fmt.Errorf("check HEAD path: %w", treeErr)
			}
			known = tree != ""
		}
	}
	if !known {
		untracked := file
		untracked.Tracked = false
		untracked.Staged = false
		untracked.Unstaged = true
		return s.Diff(ctx, untracked, options)
	}
	head, err := s.selectedCurrentHead(ctx)
	if err != nil {
		return Diff{}, err
	}
	base := head
	if base == "" {
		base = models.EmptyTreeCommitHash
	}
	args := append([]string{"--no-optional-locks", "--literal-pathspecs", "diff", "--no-color", "--no-ext-diff",
		"--no-textconv", "--submodule"},
		optionArgs...)
	args = append(args, base, "--")
	args = append(args, paths...)
	patch, err := s.selectedGit(ctx, nil, args...)
	if err != nil {
		return Diff{}, fmt.Errorf("load working-tree file diff: %w", err)
	}
	return Diff{Patch: patch, Kind: "WorkingTree"}, nil
}

func (s *gitSession) selectedGit(ctx context.Context, env []string, args ...string) (string, error) {
	command, err := s.commandContext(ctx, append([]string{"git"}, args...))
	if err != nil {
		return "", err
	}
	if len(env) > 0 {
		command = command.AddEnvVars(env...)
	}
	return s.runWithOutputContext(ctx, command)
}
