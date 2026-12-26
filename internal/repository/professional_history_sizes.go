package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// CommitFileSizesSession reads blob sizes from a commit tree, never the worktree.
// Absent paths, deleted files, and submodules have no size in the result.
type CommitFileSizesSession interface {
	CommitFileSizes(context.Context, string, []string) (map[string]int64, error)
}

func (s *gitSession) CommitFileSizes(ctx context.Context, hash string, paths []string) (map[string]int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(hash) != 40 && len(hash) != 64 {
		return nil, fmt.Errorf("invalid commit hash")
	}
	for _, c := range hash {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return nil, fmt.Errorf("invalid commit hash")
		}
	}
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		if path != "" && !strings.ContainsRune(path, 0) {
			wanted[path] = true
		}
	}
	result := make(map[string]int64)
	if len(wanted) == 0 {
		return result, nil
	}
	command, err := s.commandContext(ctx, []string{"git", "ls-tree", "-r", "-l", "-z", hash})
	if err != nil {
		return nil, err
	}
	output, err := s.runWithOutputContext(ctx, command)
	if err != nil {
		return nil, fmt.Errorf("read commit file sizes: %w", err)
	}
	return parseProfessionalHistorySizes(output, wanted)
}

func parseProfessionalHistorySizes(output string, wanted map[string]bool) (map[string]int64, error) {
	result := make(map[string]int64)
	if output != "" && !strings.HasSuffix(output, "\x00") {
		return nil, fmt.Errorf("truncated tree listing")
	}
	for _, record := range strings.Split(output, "\x00") {
		if record == "" {
			continue
		}
		header, path, ok := strings.Cut(record, "\t")
		if !ok {
			return nil, fmt.Errorf("invalid tree listing")
		}
		fields := strings.Fields(header)
		if len(fields) != 4 {
			return nil, fmt.Errorf("invalid tree listing")
		}
		if !wanted[path] || fields[1] != "blob" {
			continue
		}
		size, err := strconv.ParseInt(fields[3], 10, 64)
		if err != nil || size < 0 {
			return nil, fmt.Errorf("invalid blob size")
		}
		result[path] = size
	}
	return result, nil
}
