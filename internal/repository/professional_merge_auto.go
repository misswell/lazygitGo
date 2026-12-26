package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// ErrResolvedMergeAutoCommitUnavailable means the merge, HEAD, index or
// operation metadata no longer matches the resolution that armed the commit.
var ErrResolvedMergeAutoCommitUnavailable = errors.New("resolved merge auto-commit is no longer eligible")

// ResolvedMergeAutoCommit identifies the exact ordinary merge state produced
// by resolving the last conflict. Git checks it again under the mutation lock
// before committing, so a later external edit cannot be committed by mistake.
type ResolvedMergeAutoCommit struct {
	HeadSHA              string
	MergeHeadSHA         string
	OperationFingerprint string
	IndexTree            string
	IndexDigest          string
	ResolvedPath         string
	Unavailable          string
}

// ResolvedMergeBaseline records the index seen when the user opted in.
// Each digest excludes one initially conflicted path; all other entries,
// including any other conflicts, must still match when the last path is staged.
type ResolvedMergeBaseline struct {
	HeadSHA, MergeHeadSHA string
	OtherIndex            map[string]string
}

// Valid reports whether the token carries every value required for a guarded
// merge commit.
func (r ResolvedMergeAutoCommit) Valid() bool {
	return validMergeAutoObject(r.HeadSHA) && validMergeAutoObject(r.MergeHeadSHA) &&
		strings.TrimSpace(r.OperationFingerprint) != "" &&
		validMergeAutoObject(r.IndexTree) && len(r.IndexDigest) == 64 && strings.TrimSpace(r.ResolvedPath) != ""
}

// Key is stable while the captured merge and index remain unchanged.
func (r ResolvedMergeAutoCommit) Key() string {
	return strings.Join([]string{
		r.HeadSHA, r.MergeHeadSHA, r.OperationFingerprint, r.IndexTree, r.IndexDigest, r.ResolvedPath,
	}, "\x00")
}

// ResolvedMergeAutoCommitSession stages one last merge conflict while capturing
// the exact resulting state, then commits only that state after hooks run.
type ResolvedMergeAutoCommitSession interface {
	ResolvedMergeAutoCommitSupported() bool
	CaptureResolvedMergeBaseline(context.Context, string, string, []string) (ResolvedMergeBaseline, error)
	StageResolvedMergeChecked(context.Context, File, ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error)
	ResolveConflictAndStageChecked(context.Context, File, bool, ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error)
	StageResolvedMerge(ctx context.Context, file File) (ResolvedMergeAutoCommit, error)
	ResolveConflictAndStage(ctx context.Context, file File, current bool) (ResolvedMergeAutoCommit, error)
	CommitResolvedMerge(ctx context.Context, expected ResolvedMergeAutoCommit, summary, description string) error
}

func (s *gitSession) ResolvedMergeAutoCommitSupported() bool {
	return s.SelectedCommitSupported()
}

func (s *gitSession) CaptureResolvedMergeBaseline(ctx context.Context, head, mergeHead string, paths []string) (ResolvedMergeBaseline, error) {
	unlock := s.lockWorktreeMutation()
	defer unlock()
	state, err := s.OperationState(ctx)
	if err != nil {
		return ResolvedMergeBaseline{}, err
	}
	if state.Type != OperationTypeMerge || state.OntoSHA != head || state.IncomingSHA != mergeHead {
		return ResolvedMergeBaseline{}, mergeAutoUnavailable("merge changed before capturing the index")
	}
	before, unmerged, err := s.resolvedMergeIndexDigest(ctx, "")
	if err != nil {
		return ResolvedMergeBaseline{}, err
	}
	if len(paths) != 1 || len(unmerged) != 1 {
		return ResolvedMergeBaseline{}, mergeAutoUnavailable("conflicts changed before capturing the index")
	}
	baseline := ResolvedMergeBaseline{HeadSHA: head, MergeHeadSHA: mergeHead, OtherIndex: make(map[string]string, len(paths))}
	for _, path := range paths {
		if !unmerged[path] || baseline.OtherIndex[path] != "" {
			return ResolvedMergeBaseline{}, mergeAutoUnavailable("conflicts changed before capturing the index")
		}
		digest, _, err := s.resolvedMergeIndexDigest(ctx, path)
		if err != nil {
			return ResolvedMergeBaseline{}, err
		}
		baseline.OtherIndex[path] = digest
	}
	after, _, err := s.resolvedMergeIndexDigest(ctx, "")
	if err != nil {
		return ResolvedMergeBaseline{}, err
	}
	latest, err := s.OperationState(ctx)
	if err != nil {
		return ResolvedMergeBaseline{}, err
	}
	if before != after || latest.Fingerprint != state.Fingerprint || latest.OntoSHA != head || latest.IncomingSHA != mergeHead {
		return ResolvedMergeBaseline{}, mergeAutoUnavailable("index or merge changed while capturing the baseline")
	}
	return baseline, nil
}

type resolvedMergeAutoBefore struct {
	headSHA, mergeHeadSHA string
	otherIndexDigest      string
}

func validMergeAutoObject(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func mergeAutoUnavailable(reason string) error {
	return fmt.Errorf("%w: %s", ErrResolvedMergeAutoCommitUnavailable, reason)
}

// resolvedMergeIndexDigest hashes every index entry except excluded. It also
// returns every path that still has unmerged stages.
func (s *gitSession) resolvedMergeIndexDigest(ctx context.Context, excluded string) (string, map[string]bool, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	output, err := s.cmd.New([]string{"git", "ls-files", "--stage", "-z"}).RunWithOutput()
	if err != nil {
		return "", nil, fmt.Errorf("read merge index: %w", err)
	}
	digest := sha256.New()
	unmerged := map[string]bool{}
	for _, record := range strings.Split(output, "\x00") {
		if record == "" {
			continue
		}
		meta, path, ok := strings.Cut(record, "\t")
		if !ok {
			return "", nil, fmt.Errorf("read merge index: malformed stage record")
		}
		fields := strings.Fields(meta)
		if len(fields) != 3 {
			return "", nil, fmt.Errorf("read merge index: malformed stage metadata")
		}
		if fields[2] != "0" {
			unmerged[path] = true
		}
		if path == excluded {
			continue
		}
		_, _ = digest.Write([]byte(record))
		_, _ = digest.Write([]byte{0})
	}
	flags, err := s.cmd.New([]string{"git", "ls-files", "-v", "-z"}).RunWithOutput()
	if err != nil {
		return "", nil, fmt.Errorf("read merge index flags: %w", err)
	}
	for _, record := range strings.Split(flags, "\x00") {
		if record == "" {
			continue
		}
		if len(record) < 3 || record[1] != ' ' {
			return "", nil, fmt.Errorf("read merge index: malformed flag record")
		}
		if record[2:] != excluded {
			_, _ = digest.Write([]byte(record))
			_, _ = digest.Write([]byte{0})
		}
	}
	return hex.EncodeToString(digest.Sum(nil)), unmerged, nil
}

func (s *gitSession) resolvedMergeAutoBefore(ctx context.Context, file File) (resolvedMergeAutoBefore, bool, error) {
	if !file.HasMergeConflicts || file.Path == "" {
		return resolvedMergeAutoBefore{}, false, nil
	}
	state, err := s.OperationState(ctx)
	if err != nil {
		return resolvedMergeAutoBefore{}, false, err
	}
	if state.Type != OperationTypeMerge || !validMergeAutoObject(state.OntoSHA) ||
		!validMergeAutoObject(state.IncomingSHA) {
		return resolvedMergeAutoBefore{}, false, nil
	}
	head, err := s.gitText("rev-parse", "--verify", "HEAD")
	if err != nil {
		return resolvedMergeAutoBefore{}, false, err
	}
	mergeHead, err := s.gitText("rev-parse", "--verify", "MERGE_HEAD")
	if err != nil {
		return resolvedMergeAutoBefore{}, false, err
	}
	head = strings.TrimSpace(head)
	mergeHead = strings.TrimSpace(mergeHead)
	if head != state.OntoSHA || mergeHead != state.IncomingSHA {
		return resolvedMergeAutoBefore{}, false, nil
	}
	otherDigest, unmerged, err := s.resolvedMergeIndexDigest(ctx, file.Path)
	if err != nil {
		return resolvedMergeAutoBefore{}, false, err
	}
	if len(unmerged) != 1 || !unmerged[file.Path] {
		return resolvedMergeAutoBefore{}, false, nil
	}
	return resolvedMergeAutoBefore{
		headSHA: head, mergeHeadSHA: mergeHead, otherIndexDigest: otherDigest,
	}, true, nil
}

func (s *gitSession) resolvedMergeAutoAfter(ctx context.Context, before resolvedMergeAutoBefore, path string) (ResolvedMergeAutoCommit, error) {
	state, err := s.OperationState(ctx)
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	if state.Type != OperationTypeMerge || state.OntoSHA != before.headSHA ||
		state.IncomingSHA != before.mergeHeadSHA || state.Fingerprint == "" {
		return ResolvedMergeAutoCommit{}, mergeAutoUnavailable("merge state changed while resolving")
	}
	head, err := s.gitText("rev-parse", "--verify", "HEAD")
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	mergeHead, err := s.gitText("rev-parse", "--verify", "MERGE_HEAD")
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	if strings.TrimSpace(head) != before.headSHA || strings.TrimSpace(mergeHead) != before.mergeHeadSHA {
		return ResolvedMergeAutoCommit{}, mergeAutoUnavailable("HEAD or MERGE_HEAD changed while resolving")
	}
	otherDigest, unmerged, err := s.resolvedMergeIndexDigest(ctx, path)
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	if otherDigest != before.otherIndexDigest {
		return ResolvedMergeAutoCommit{}, mergeAutoUnavailable("other staged entries changed while resolving")
	}
	if len(unmerged) != 0 {
		return ResolvedMergeAutoCommit{}, mergeAutoUnavailable("conflicts remain")
	}
	tree, err := s.indexTree()
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	indexDigest, _, err := s.resolvedMergeIndexDigest(ctx, "")
	if err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	expected := ResolvedMergeAutoCommit{
		HeadSHA:              before.headSHA,
		MergeHeadSHA:         before.mergeHeadSHA,
		OperationFingerprint: state.Fingerprint,
		IndexTree:            strings.TrimSpace(tree),
		IndexDigest:          indexDigest,
		ResolvedPath:         path,
	}
	if !expected.Valid() {
		return ResolvedMergeAutoCommit{}, mergeAutoUnavailable("incomplete captured merge state")
	}
	return expected, nil
}

// StageResolvedMerge stages file exactly as ordinary Stage does, while
// returning a guarded token only when it resolved the merge's last conflict.
func (s *gitSession) StageResolvedMerge(ctx context.Context, file File) (ResolvedMergeAutoCommit, error) {
	return s.stageResolvedMerge(ctx, file, nil)
}

func (s *gitSession) StageResolvedMergeChecked(ctx context.Context, file File, baseline ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error) {
	return s.stageResolvedMerge(ctx, file, &baseline)
}

func (s *gitSession) stageResolvedMerge(ctx context.Context, file File, baseline *ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error) {
	var expected ResolvedMergeAutoCommit
	err := s.mutateIndex(ctx, OperationStage, "Stage "+file.Path, func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		before, armed, captureErr := s.resolvedMergeAutoBefore(ctx, file)
		if err := ctx.Err(); err != nil {
			return err
		}
		armed = armed && captureErr == nil
		if baseline != nil && (!armed || baseline.HeadSHA != before.headSHA || baseline.MergeHeadSHA != before.mergeHeadSHA || baseline.OtherIndex[file.Path] == "" || baseline.OtherIndex[file.Path] != before.otherIndexDigest) {
			armed = false
			expected.Unavailable = "index or merge changed since opt-in"
		}
		if err := s.git.WorkingTree.StageFiles(stageNames(file), nil); err != nil {
			return fmt.Errorf("stage file: %w", err)
		}
		if !armed || ctx.Err() != nil {
			return nil
		}
		if token, err := s.resolvedMergeAutoAfter(ctx, before, file.Path); err == nil {
			expected = token
		}
		return nil
	})
	return expected, err
}

// ResolveConflictAndStage resolves one side and captures the same guarded
// token when that side removed the merge's last conflict.
func (s *gitSession) ResolveConflictAndStage(ctx context.Context, file File, current bool) (ResolvedMergeAutoCommit, error) {
	return s.resolveConflictAndStage(ctx, file, current, nil)
}

func (s *gitSession) ResolveConflictAndStageChecked(ctx context.Context, file File, current bool, baseline ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error) {
	return s.resolveConflictAndStage(ctx, file, current, &baseline)
}

func (s *gitSession) resolveConflictAndStage(ctx context.Context, file File, current bool, baseline *ResolvedMergeBaseline) (ResolvedMergeAutoCommit, error) {
	if err := ctx.Err(); err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	if !file.HasMergeConflicts {
		return ResolvedMergeAutoCommit{}, fmt.Errorf("resolve conflict: %s is not conflicted", file.Path)
	}
	unlock := s.lockWorktreeMutation()
	defer unlock()
	before, armed, captureErr := s.resolvedMergeAutoBefore(ctx, file)
	baselineChanged := baseline != nil && (!armed || captureErr != nil || baseline.HeadSHA != before.headSHA || baseline.MergeHeadSHA != before.mergeHeadSHA || baseline.OtherIndex[file.Path] == "" || baseline.OtherIndex[file.Path] != before.otherIndexDigest)
	if err := ctx.Err(); err != nil {
		return ResolvedMergeAutoCommit{}, err
	}
	if err := s.resolveFileConflict(file.Path, current); err != nil {
		return ResolvedMergeAutoCommit{}, fmt.Errorf("resolve conflict: %w", err)
	}
	if baselineChanged {
		return ResolvedMergeAutoCommit{Unavailable: "index or merge changed since opt-in"}, nil
	}
	if captureErr != nil || !armed || ctx.Err() != nil {
		return ResolvedMergeAutoCommit{}, nil
	}
	token, err := s.resolvedMergeAutoAfter(ctx, before, file.Path)
	if err != nil {
		return ResolvedMergeAutoCommit{}, nil
	}
	return token, nil
}

func (s *gitSession) verifyResolvedMergeAuto(ctx context.Context, expected ResolvedMergeAutoCommit) error {
	if !expected.Valid() {
		return mergeAutoUnavailable("incomplete captured merge state")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	state, err := s.OperationState(ctx)
	if err != nil {
		return err
	}
	if state.Type != OperationTypeMerge || state.OntoSHA != expected.HeadSHA ||
		state.IncomingSHA != expected.MergeHeadSHA {
		return mergeAutoUnavailable("merge state changed")
	}
	if state.Fingerprint == "" || state.Fingerprint != expected.OperationFingerprint {
		return mergeAutoUnavailable("operation metadata changed")
	}
	head, err := s.gitText("rev-parse", "--verify", "HEAD")
	if err != nil {
		return err
	}
	mergeHead, err := s.gitText("rev-parse", "--verify", "MERGE_HEAD")
	if err != nil {
		return err
	}
	if strings.TrimSpace(head) != expected.HeadSHA || strings.TrimSpace(mergeHead) != expected.MergeHeadSHA {
		return mergeAutoUnavailable("HEAD or MERGE_HEAD changed")
	}
	digest, unmerged, err := s.resolvedMergeIndexDigest(ctx, "")
	if err != nil {
		return err
	}
	if len(unmerged) != 0 {
		return mergeAutoUnavailable("conflicts remain")
	}
	if digest != expected.IndexDigest {
		return mergeAutoUnavailable("the index changed after the last resolution")
	}
	tree, err := s.indexTree()
	if err != nil {
		return err
	}
	if strings.TrimSpace(tree) != expected.IndexTree {
		return mergeAutoUnavailable("the index changed after the last resolution")
	}
	return nil
}

func (s *gitSession) verifyResolvedMergeAutoResult(expected ResolvedMergeAutoCommit) error {
	head, err := s.gitText("rev-parse", "--verify", "HEAD")
	if err != nil {
		return err
	}
	head = strings.TrimSpace(head)
	if head == expected.HeadSHA || !validMergeAutoObject(head) {
		return mergeAutoUnavailable("HEAD did not advance to a new merge commit")
	}
	parents, err := s.gitText("rev-list", "--parents", "-n", "1", head)
	if err != nil {
		return err
	}
	fields := strings.Fields(parents)
	if len(fields) != 3 || fields[0] != head ||
		fields[1] != expected.HeadSHA || fields[2] != expected.MergeHeadSHA {
		return mergeAutoUnavailable("the new commit does not join the expected HEAD and MERGE_HEAD")
	}
	if _, err := s.cmd.New([]string{"git", "rev-parse", "--verify", "--quiet", "MERGE_HEAD"}).
		DontLog().RunWithOutput(); err == nil {
		return mergeAutoUnavailable("MERGE_HEAD remains after the merge commit")
	}
	unmerged, err := s.unmergedStages()
	if err != nil {
		return err
	}
	if unmerged != "" {
		return mergeAutoUnavailable("unmerged index entries remain after the merge commit")
	}
	return nil
}

func (s *gitSession) CommitResolvedMerge(ctx context.Context, expected ResolvedMergeAutoCommit, summary, description string) error {
	return s.commitResolvedMergeIsolated(ctx, expected, summary, description)
}
