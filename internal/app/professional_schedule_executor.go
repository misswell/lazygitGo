package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/FleetingEcho/lazygitGo/internal/executil"
	"github.com/FleetingEcho/lazygitGo/internal/repository"
)

type professionalScheduleExecutor struct{}

func defaultProfessionalScheduleExecutor() professionalScheduleExecutor {
	return professionalScheduleExecutor{}
}

func executeProfessionalScheduleTask(ctx context.Context, task professionalScheduleTask,
	executor professionalScheduleExecutor) (professionalScheduleExecutionResult, error) {
	if err := ctx.Err(); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	normalized, err := normalizeProfessionalScheduleTask(task, true)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if err := professionalScheduleRejectJJ(normalized.Repository); err != nil {
		return professionalScheduleExecutionResult{}, err
	}

	root, err := professionalScheduleGit(ctx, normalized.Repository, "rev-parse", "--show-toplevel")
	if err != nil {
		return professionalScheduleExecutionResult{}, professionalScheduleOpenError(err)
	}
	root = strings.TrimSpace(root)
	if !professionalScheduleLocalPath(root) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleOpenRepository
	}
	if err := professionalScheduleRejectJJ(root); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	inside, err := professionalScheduleGit(ctx, root, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return professionalScheduleExecutionResult{}, professionalScheduleOpenError(err)
	}
	if strings.TrimSpace(inside) != "true" {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleOpenRepository
	}
	gitDir, err := professionalScheduleGit(ctx, root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return professionalScheduleExecutionResult{}, professionalScheduleOpenError(err)
	}
	gitDir = strings.TrimSpace(gitDir)
	if !professionalScheduleLocalPath(gitDir) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleOpenRepository
	}
	if err := professionalScheduleBusy(root, gitDir); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	remotes, err := professionalScheduleRemotes(ctx, root)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	branch, attached, err := professionalScheduleCurrentBranch(ctx, root)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}

	if normalized.Strategy == professionalScheduleStrategySyncOnly {
		remote, err := professionalScheduleSyncRemote(ctx, root, branch, attached, remotes, normalized.Remote)
		if err != nil {
			return professionalScheduleExecutionResult{}, err
		}
		address, err := professionalScheduleRemoteAddress(ctx, root, remote)
		if err != nil {
			return professionalScheduleExecutionResult{}, err
		}
		if err := professionalScheduleFetch(ctx, root, remote); err != nil {
			return professionalScheduleExecutionResult{}, err
		}
		if err := professionalScheduleBusy(root, gitDir); err != nil {
			return professionalScheduleExecutionResult{}, err
		}
		result := professionalScheduleExecutionResult{Remote: remote, Address: address}
		if attached && validProfessionalScheduleBranch(branch) {
			result.Branch = branch
		}
		return result, nil
	}

	if !attached || !validProfessionalScheduleBranch(branch) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleDetached
	}
	head, err := professionalScheduleGit(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleDetached
	}
	head = strings.TrimSpace(head)
	if !professionalScheduleCommitID(head) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleDetached
	}
	upstreamRemote, upstreamBranch, err := professionalScheduleUpstream(ctx, root, branch)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if !professionalScheduleContains(remotes, upstreamRemote) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleRemoteChoice
	}
	address, err := professionalScheduleRemoteAddress(ctx, root, upstreamRemote)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if err := professionalScheduleRequireClean(ctx, root); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	trackingRef := "refs/remotes/" + upstreamRemote + "/" + upstreamBranch
	refspec := "refs/heads/" + upstreamBranch + ":" + trackingRef
	if _, err := professionalScheduleGit(ctx, root,
		"-c", "submodule.recurse=false",
		"-c", "fetch.recurseSubmodules=false",
		"fetch", "--no-tags", "--no-write-fetch-head", "--no-recurse-submodules",
		upstreamRemote, refspec); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if err := professionalScheduleBusy(root, gitDir); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if err := professionalScheduleRequireClean(ctx, root); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	branchAfter, attachedAfter, err := professionalScheduleCurrentBranch(ctx, root)
	if err != nil || !attachedAfter || branchAfter != branch {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleChanged
	}
	remoteAfter, branchAfterUpstream, err := professionalScheduleUpstream(ctx, root, branch)
	if err != nil || remoteAfter != upstreamRemote || branchAfterUpstream != upstreamBranch {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleChanged
	}
	headAfterFetch, err := professionalScheduleGit(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || strings.TrimSpace(headAfterFetch) != head {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleChanged
	}
	upstreamHead, err := professionalScheduleGit(ctx, root, "rev-parse", "--verify", trackingRef+"^{commit}")
	if err != nil {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleUpstreamGone
	}
	upstreamHead = strings.TrimSpace(upstreamHead)
	if !professionalScheduleCommitID(upstreamHead) {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleUpstreamGone
	}
	ahead, behind, err := professionalScheduleAheadBehind(ctx, root, head, upstreamHead)
	if err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if ahead > 0 && behind > 0 {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleDiverged
	}
	if behind == 0 {
		return professionalScheduleExecutionResult{
			Remote:  upstreamRemote,
			Address: address,
			Branch:  branch,
		}, nil
	}
	if err := professionalScheduleBusy(root, gitDir); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	if _, err := professionalScheduleGit(ctx, root,
		"-c", "merge.autoStash=false",
		"-c", "submodule.recurse=false",
		"merge", "--ff-only", "--no-autostash", "--no-overwrite-ignore", "--no-edit",
		upstreamHead); err != nil {
		return professionalScheduleExecutionResult{}, err
	}
	branchFinal, attachedFinal, branchErr := professionalScheduleCurrentBranch(ctx, root)
	if branchErr != nil || !attachedFinal || branchFinal != branch {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleChanged
	}
	finalHead, err := professionalScheduleGit(ctx, root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || strings.TrimSpace(finalHead) != upstreamHead {
		return professionalScheduleExecutionResult{}, errProfessionalScheduleChanged
	}
	return professionalScheduleExecutionResult{
		Remote:  upstreamRemote,
		Address: address,
		Branch:  branch,
	}, nil
}

func professionalScheduleOpenError(err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return fmt.Errorf("%w: %v", errProfessionalScheduleOpenRepository, err)
}

func professionalScheduleLocalPath(path string) bool {
	if path == "" || len(path) > professionalScheduleMaxPathBytes ||
		strings.Contains(path, "://") ||
		strings.IndexFunc(path, func(r rune) bool { return r == 0 || r == '\n' || r == '\r' }) >= 0 {
		return false
	}
	return filepath.IsAbs(path)
}

func professionalScheduleRejectJJ(path string) error {
	dir := filepath.Clean(path)
	for {
		if _, err := os.Lstat(filepath.Join(dir, ".jj")); err == nil {
			return errProfessionalScheduleJJ
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil {
			return nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

func professionalScheduleBusy(root, gitDir string) error {
	for _, name := range []string{
		"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD", "BISECT_START",
		"index.lock", "HEAD.lock",
	} {
		if _, err := os.Lstat(filepath.Join(gitDir, name)); err == nil {
			return errProfessionalScheduleBusy
		}
	}
	for _, name := range []string{"rebase-merge", "rebase-apply", "sequencer"} {
		if _, err := os.Lstat(filepath.Join(gitDir, name)); err == nil {
			return errProfessionalScheduleBusy
		}
	}
	_ = root
	return nil
}

func professionalScheduleCurrentBranch(ctx context.Context, root string) (string, bool, error) {
	out, err := professionalScheduleGit(ctx, root, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		return "", false, nil
	}
	branch := strings.TrimSpace(out)
	if branch == "" {
		return "", false, nil
	}
	return branch, true, nil
}

func professionalScheduleRemotes(ctx context.Context, root string) ([]string, error) {
	out, err := professionalScheduleGit(ctx, root, "remote")
	if err != nil {
		return nil, err
	}
	var remotes []string
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name != "" {
			remotes = append(remotes, name)
		}
	}
	return remotes, nil
}

func professionalScheduleContains(items []string, wanted string) bool {
	for _, item := range items {
		if item == wanted {
			return true
		}
	}
	return false
}

func professionalScheduleSyncRemote(ctx context.Context, root, branch string, attached bool,
	remotes []string, configured string) (string, error) {
	if configured != "" {
		if !validProfessionalScheduleRemote(configured) {
			return "", errProfessionalScheduleUnsafeRemote
		}
		if !professionalScheduleContains(remotes, configured) {
			return "", errProfessionalScheduleRemoteChoice
		}
		return configured, nil
	}
	if attached && validProfessionalScheduleBranch(branch) {
		remote, _, upstreamErr := professionalScheduleUpstream(ctx, root, branch)
		if upstreamErr == nil && remote != "" {
			if !validProfessionalScheduleRemote(remote) {
				return "", errProfessionalScheduleUnsafeRemote
			}
			if professionalScheduleContains(remotes, remote) {
				return remote, nil
			}
		} else if errors.Is(upstreamErr, errProfessionalScheduleUnsafeRemote) ||
			errors.Is(upstreamErr, errProfessionalScheduleUnsafeBranch) {
			return "", upstreamErr
		} else if upstreamErr != nil && ctx.Err() != nil {
			return "", upstreamErr
		}
	}
	if len(remotes) != 1 {
		return "", errProfessionalScheduleRemoteChoice
	}
	remote := remotes[0]
	if !validProfessionalScheduleRemote(remote) {
		return "", errProfessionalScheduleUnsafeRemote
	}
	return remote, nil
}

func professionalScheduleUpstream(ctx context.Context, root, branch string) (string, string, error) {
	out, err := professionalScheduleGit(ctx, root, "for-each-ref",
		"--format=%(upstream:remotename)%09%(upstream:remoteref)", "refs/heads/"+branch)
	if err != nil {
		return "", "", err
	}
	line := strings.TrimRight(out, "\r\n")
	fields := strings.Split(line, "\t")
	if len(fields) < 2 || fields[0] == "" || fields[1] == "" {
		return "", "", errProfessionalScheduleNoUpstream
	}
	remote := strings.TrimSpace(fields[0])
	remoteRef := strings.TrimSpace(fields[1])
	if !validProfessionalScheduleRemote(remote) {
		return "", "", errProfessionalScheduleUnsafeRemote
	}
	if !strings.HasPrefix(remoteRef, "refs/heads/") {
		return "", "", errProfessionalScheduleNoUpstream
	}
	remoteBranch := strings.TrimPrefix(remoteRef, "refs/heads/")
	if !validProfessionalScheduleBranch(remoteBranch) {
		return "", "", errProfessionalScheduleUnsafeBranch
	}
	return remote, remoteBranch, nil
}

func professionalScheduleRemoteAddress(ctx context.Context, root, remote string) (string, error) {
	out, err := professionalScheduleGit(ctx, root, "remote", "get-url", remote)
	if err != nil {
		return "", errProfessionalScheduleRemoteChoice
	}
	return professionalScheduleSafeDetail(strings.TrimSpace(out)), nil
}

func professionalScheduleRequireClean(ctx context.Context, root string) error {
	out, err := professionalScheduleGit(ctx, root,
		"--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all",
		"--ignore-submodules=none")
	if err != nil {
		return err
	}
	if out != "" {
		return errProfessionalScheduleDirty
	}
	return nil
}

func professionalScheduleFetch(ctx context.Context, root, remote string) error {
	_, err := professionalScheduleGit(ctx, root,
		"-c", "submodule.recurse=false",
		"-c", "fetch.recurseSubmodules=false",
		"fetch", "--no-tags", "--no-write-fetch-head", "--no-recurse-submodules", remote)
	return err
}

func professionalScheduleCommitID(value string) bool {
	if len(value) < 7 || len(value) > 64 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' {
			continue
		}
		return false
	}
	return true
}

func professionalScheduleAheadBehind(ctx context.Context, root, head, upstream string) (int, int, error) {
	out, err := professionalScheduleGit(ctx, root, "rev-list", "--left-right", "--count", head+"..."+upstream)
	if err != nil {
		return 0, 0, errProfessionalScheduleUnknownStatus
	}
	fields := strings.Fields(out)
	if len(fields) != 2 {
		return 0, 0, errProfessionalScheduleUnknownStatus
	}
	ahead, aheadErr := strconv.Atoi(fields[0])
	behind, behindErr := strconv.Atoi(fields[1])
	if aheadErr != nil || behindErr != nil || ahead < 0 || behind < 0 {
		return 0, 0, errProfessionalScheduleUnknownStatus
	}
	return ahead, behind, nil
}

func professionalScheduleGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := repository.GitCommand(ctx, dir, args...)
	base := cmd.Env
	if base == nil {
		base = os.Environ()
	}
	cmd.Env = professionalScheduleGitEnvironment(base)
	var output executil.BoundedOutput
	output.Limit = 16 << 10
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return output.String(), ctxErr
	}
	if err == nil {
		return output.String(), nil
	}
	return output.String(), professionalScheduleClassifyGitFailure(output.String(), err)
}

func professionalScheduleGitEnvironment(base []string) []string {
	overridden := map[string]bool{
		"GIT_TERMINAL_PROMPT": true, "GCM_INTERACTIVE": true, "SSH_ASKPASS_REQUIRE": true,
		"SSH_ASKPASS": true, "GIT_ASKPASS": true, "GIT_SSH": true, "GIT_SSH_COMMAND": true,
		"GIT_PAGER": true, "GIT_EDITOR": true, "GIT_SEQUENCE_EDITOR": true,
		"GIT_MERGE_AUTOEDIT": true, "GIT_OPTIONAL_LOCKS": true, "LC_ALL": true,
	}
	env := make([]string, 0, len(base)+10)
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		if overridden[key] {
			continue
		}
		env = append(env, entry)
	}
	return append(env,
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
		"SSH_ASKPASS_REQUIRE=never",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes -o ConnectTimeout=15",
		"GIT_PAGER=cat",
		"GIT_EDITOR=:",
		"GIT_SEQUENCE_EDITOR=:",
		"GIT_MERGE_AUTOEDIT=no",
		"GIT_OPTIONAL_LOCKS=0",
		"LC_ALL=C",
	)
}

func professionalScheduleClassifyGitFailure(output string, err error) error {
	safe := professionalScheduleSafeDetail(output)
	if safe == "" {
		safe = professionalScheduleSafeDetail(err.Error())
	}
	lower := strings.ToLower(safe)
	contains := func(fragments ...string) bool {
		for _, fragment := range fragments {
			if strings.Contains(lower, fragment) {
				return true
			}
		}
		return false
	}
	switch {
	case contains("would be overwritten by merge", "untracked working tree files would be overwritten",
		"local changes to the following files would be overwritten",
		"your local changes to the following files would be overwritten",
		"please commit your changes or stash them"):
		return fmt.Errorf("%w: %s", errProfessionalScheduleDirty, safe)
	case contains("not possible to fast-forward", "not a fast-forward"):
		return fmt.Errorf("%w: %s", errProfessionalScheduleDiverged, safe)
	case contains("couldn't find remote ref", "remote ref does not exist"):
		return fmt.Errorf("%w: %s", errProfessionalScheduleUpstreamGone, safe)
	case contains("host key verification failed", "remote host identification has changed",
		"the authenticity of host", "changed host key"):
		return fmt.Errorf("%w: %s", repository.ErrHostKeyVerification, safe)
	case contains("credential prompt cancelled", "credential prompt canceled",
		"authentication prompt cancelled", "authentication prompt canceled", "prompt was cancelled"):
		return fmt.Errorf("%w: %s", repository.ErrPromptCancelled, safe)
	case contains("authentication failed", "authentication required", "could not read username",
		"could not read password", "invalid username or password", "invalid username or token",
		"permission denied (publickey", "terminal prompts disabled", "http basic: access denied",
		"batchmode"):
		return fmt.Errorf("%w: %s", repository.ErrAuthentication, safe)
	case contains("repository not found", "does not appear to be a git repository",
		"could not be found or you don't have permission", "the requested url returned error: 404"):
		return fmt.Errorf("%w: %s", repository.ErrRemoteNotFound, safe)
	case contains("could not resolve host", "connection timed out", "connection refused",
		"network is unreachable", "failed to connect to", "operation timed out",
		"temporary failure in name resolution", "could not resolve hostname", "no route to host"):
		return fmt.Errorf("%w: %s", repository.ErrRemoteUnreachable, safe)
	case contains("another git process seems to be running", "unable to create") && strings.Contains(lower, ".lock"):
		return errProfessionalScheduleBusy
	case safe != "":
		return errors.New(safe)
	default:
		return errProfessionalScheduleGit
	}
}

func professionalScheduleErrorText(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return tr("The scheduled Git operation timed out and was stopped.")
	case errors.Is(err, context.Canceled):
		return tr("The scheduled Git operation was cancelled.")
	case errors.Is(err, repository.ErrAuthentication):
		return tr("Git authentication failed in the background. Check your credentials or SSH agent, then start the task again.")
	case errors.Is(err, repository.ErrPromptCancelled):
		return tr("Git needs credentials, but scheduled tasks cannot open a sign-in prompt. Check your credentials or SSH agent, then start the task again.")
	case errors.Is(err, repository.ErrHostKeyVerification):
		return tr("SSH host key verification failed for this scheduled task.")
	case errors.Is(err, repository.ErrRemoteUnreachable):
		return tr("The remote repository could not be reached.")
	case errors.Is(err, repository.ErrRemoteNotFound):
		return tr("The remote repository was not found or is not accessible.")
	case errors.Is(err, errProfessionalScheduleName):
		return tr("Enter a task name.")
	case errors.Is(err, errProfessionalScheduleRepository):
		return tr("Choose an existing local Git repository folder.")
	case errors.Is(err, errProfessionalScheduleTriggersEmpty):
		return tr("Enter at least one trigger time.")
	case errors.Is(err, errProfessionalScheduleTriggerFormat):
		return tr("Use 24-hour HH:MM times separated by semicolons, for example 09:00; 18:30.")
	case errors.Is(err, errProfessionalScheduleTriggerRange):
		return tr("Each trigger time must be between 00:00 and 23:59.")
	case errors.Is(err, errProfessionalScheduleTriggerCount):
		return tr("Use at most 32 trigger times.")
	case errors.Is(err, errProfessionalScheduleBranchLock):
		return tr("Scheduled branch locking is not supported yet.")
	case errors.Is(err, errProfessionalScheduleStrategy):
		return tr("Choose the sync data only or normal update strategy.")
	case errors.Is(err, errProfessionalScheduleMaxTasks):
		return tr("This list already has the maximum number of scheduled tasks.")
	case errors.Is(err, errProfessionalScheduleStorage):
		return tr("Scheduled task storage is unavailable in this window.")
	case errors.Is(err, errProfessionalScheduleLoad):
		return tr("Could not load scheduled tasks.")
	case errors.Is(err, errProfessionalScheduleSave):
		return tr("Could not save scheduled tasks.")
	case errors.Is(err, errProfessionalScheduleDamaged):
		return tr("The scheduled task file is damaged; it was left untouched.")
	case errors.Is(err, errProfessionalScheduleMissing):
		return tr("The scheduled task no longer exists.")
	case errors.Is(err, errProfessionalScheduleUnexpected):
		return tr("Scheduled task stopped unexpectedly.")
	case errors.Is(err, errProfessionalScheduleOpenRepository), errors.Is(err, repository.ErrNotRepository):
		return tr("Could not open the local Git repository.")
	case errors.Is(err, errProfessionalScheduleJJ):
		return tr("Scheduled Git updates are not supported for jj repositories.")
	case errors.Is(err, errProfessionalScheduleBusy):
		return tr("Update skipped while another Git operation is in progress.")
	case errors.Is(err, errProfessionalScheduleDirty):
		return tr("Update skipped because the repository has uncommitted changes.")
	case errors.Is(err, errProfessionalScheduleDetached):
		return tr("Update skipped because the repository is not on a local branch with commits.")
	case errors.Is(err, errProfessionalScheduleNoUpstream):
		return tr("Update skipped because the current branch has no upstream.")
	case errors.Is(err, errProfessionalScheduleUpstreamGone):
		return tr("Update skipped because the upstream branch is gone.")
	case errors.Is(err, errProfessionalScheduleDiverged):
		return tr("Update skipped because the branch has diverged from its upstream.")
	case errors.Is(err, errProfessionalScheduleUnknownStatus):
		return tr("Update skipped because the upstream tracking status could not be determined.")
	case errors.Is(err, errProfessionalScheduleChanged):
		return tr("Update skipped because the branch or upstream changed during the run.")
	case errors.Is(err, errProfessionalScheduleRemoteChoice):
		return tr("Could not determine which remote to sync for this branch.")
	case errors.Is(err, errProfessionalScheduleUnsafeRemote):
		return tr("The configured remote name is not safe for a scheduled task.")
	case errors.Is(err, errProfessionalScheduleUnsafeBranch):
		return tr("The configured branch name is not safe for a scheduled task.")
	case errors.Is(err, errProfessionalScheduleGit):
		return tr("The scheduled Git command failed.")
	}
	detail := professionalScheduleSafeDetail(err.Error())
	if detail == "" {
		return tr("Scheduled task failed.")
	}
	return trf("Scheduled task failed: %s", detail)
}
