package project

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func cleanRevision(ctx context.Context, root, database string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	git := func(args ...string) ([]byte, error) {
		base := []string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false"}
		cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
		cmd.Dir = root
		cmd.Env = gitReadEnvironment()
		return cmd.Output()
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("a Git worktree with a commit is required: %w", err)
	}
	topRoot, err := filepath.EvalSymlinks(filepath.FromSlash(strings.TrimSpace(string(top))))
	if err != nil || topRoot != root {
		return "", errors.New("run verification from the Git worktree root")
	}
	// Git status may invoke configured clean filters to compare worktree files.
	_, err = git("config", "--get-regexp", `^filter\..*\.(clean|process)$`)
	var exit *exec.ExitError
	if err == nil {
		return "", errors.New("verification does not support Git worktrees with external clean or process filters")
	}
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", fmt.Errorf("inspect Git filters: %w", err)
	}
	index, err := git("ls-files", "-v", "--stage", "-z")
	if err != nil {
		return "", fmt.Errorf("inspect Git index: %w", err)
	}
	for entry := range strings.SplitSeq(string(index), "\x00") {
		if len(entry) > 2 && (entry[0] == 'S' || entry[0] >= 'a' && entry[0] <= 'z' || strings.HasPrefix(entry[2:], "160000 ")) {
			return "", errors.New("verification requires a worktree without submodules or hidden index entries")
		}
	}
	status, err := git("status", "--porcelain=v1", "--untracked-files=all", "-z")
	if err != nil {
		return "", fmt.Errorf("inspect Git worktree: %w", err)
	}
	state := filepath.ToSlash(filepath.Clean(database))
	for entry := range strings.SplitSeq(string(status), "\x00") {
		switch entry {
		case "", "?? " + state, "?? " + state + "-journal", "?? " + state + "-wal", "?? " + state + "-shm":
		default:
			return "", errors.New("verification requires a clean Git worktree")
		}
	}
	head, err := git("rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("resolve Git commit: %w", err)
	}
	return strings.TrimSpace(string(head)), nil
}

func gitReadEnvironment() []string {
	return append(verificationEnvironment(),
		"GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
}
