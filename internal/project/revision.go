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
	env := gitWorktreeEnvironment(ctx, root)
	git := func(args ...string) ([]byte, error) {
		base := []string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false"}
		cmd := exec.CommandContext(ctx, "git", append(base, args...)...)
		cmd.Dir = root
		cmd.Env = env
		return cmd.Output()
	}
	top, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("a Git worktree with a commit is required: %w", gitFailure(err))
	}
	if worktree := filepath.FromSlash(strings.TrimRight(string(top), "\r\n")); !sameDirectory(worktree, root) {
		return "", fmt.Errorf("the project must be the Git worktree root, which is %s", worktree)
	}
	// Git status may invoke configured clean filters to compare worktree files.
	_, err = git("config", "--get-regexp", `^filter\..*\.(clean|process)$`)
	var exit *exec.ExitError
	if err == nil {
		return "", errors.New("verification does not support Git worktrees with external clean or process filters")
	}
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", fmt.Errorf("inspect Git filters: %w", gitFailure(err))
	}
	index, err := git("ls-files", "-v", "--stage", "-z")
	if err != nil {
		return "", fmt.Errorf("inspect Git index: %w", gitFailure(err))
	}
	for entry := range strings.SplitSeq(string(index), "\x00") {
		if len(entry) > 2 && (entry[0] == 'S' || entry[0] >= 'a' && entry[0] <= 'z' || strings.HasPrefix(entry[2:], "160000 ")) {
			return "", errors.New("verification requires a worktree without submodules or hidden index entries")
		}
	}
	status, err := git("status", "--porcelain=v1", "--no-renames", "--untracked-files=all", "-z")
	if err != nil {
		return "", fmt.Errorf("inspect Git worktree: %w", gitFailure(err))
	}
	state := filepath.ToSlash(filepath.Clean(database))
	var changes []string
	for entry := range strings.SplitSeq(string(status), "\x00") {
		switch entry {
		case "", "?? " + state, "?? " + state + "-journal", "?? " + state + "-wal", "?? " + state + "-shm":
		default:
			changes = append(changes, entry)
		}
	}
	if len(changes) > 0 {
		return "", dirtyWorktree(changes)
	}
	head, err := git("rev-parse", "--verify", "HEAD")
	if err != nil {
		return "", fmt.Errorf("resolve Git commit: %w", gitFailure(err))
	}
	return strings.TrimSpace(string(head)), nil
}

// dirtyWorktree names what makes the worktree dirty: a check often leaves files
// that the user did not expect.
func dirtyWorktree(changes []string) error {
	const shown = 3
	names := make([]string, 0, shown)
	for _, entry := range changes[:min(shown, len(changes))] {
		kind := "changed"
		if strings.HasPrefix(entry, "??") {
			kind = "untracked"
		}
		names = append(names, fmt.Sprintf("%s (%s)", entry[min(3, len(entry)):], kind))
	}
	more := ""
	if len(changes) > shown {
		more = fmt.Sprintf(" and %d more", len(changes)-shown)
	}
	return fmt.Errorf("verification requires a clean Git worktree; commit or ignore %s%s", strings.Join(names, ", "), more)
}

// sameDirectory also accepts another spelling of a path, such as another case
// on file systems that ignore it.
func sameDirectory(a, b string) bool {
	first, err := os.Stat(a)
	if err != nil {
		return false
	}
	second, err := os.Stat(b)
	return err == nil && os.SameFile(first, second)
}

// gitFailure adds the reason that Git gave to its exit status.
func gitFailure(err error) error {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return err
	}
	reason, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n")
	if reason == "" {
		return err
	}
	return fmt.Errorf("%w: %s", err, strings.TrimPrefix(strings.TrimSpace(reason), "fatal: "))
}

// shallowHint explains the usual reason for a missing commit in CI, where the
// checkout often brings only the last one.
func shallowHint(ctx context.Context, root string) string {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-shallow-repository")
	cmd.Dir, cmd.Env = root, gitReadEnvironment(ctx, root)
	if output, err := cmd.Output(); err != nil || strings.TrimSpace(string(output)) != "true" {
		return ""
	}
	return "; this is a shallow clone, so fetch the full history first (fetch-depth: 0 in actions/checkout, or git fetch --unshallow)"
}

// gitReadEnvironment ignores the user's Git configuration, which can run
// programs, except for the directories that the user declared safe.
func gitReadEnvironment(ctx context.Context, root string) []string {
	return gitEnvironment(ctx, root, "safe.directory")
}

// gitWorktreeEnvironment also keeps the settings that decide which files Git
// reports as changed, so vt agrees with the user's git status.
func gitWorktreeEnvironment(ctx context.Context, root string) []string {
	return gitEnvironment(ctx, root, "safe.directory", "core.autocrlf", "core.eol", "core.excludesfile")
}

// The settings probe runs before the isolated Git commands. Give it
// configuration file locations, never the entire parent environment.
func gitSettingsEnvironment() []string {
	env := verificationEnvironment()
	for _, name := range []string{"XDG_CONFIG_HOME", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG_NOSYSTEM"} {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}

func gitEnvironment(ctx context.Context, root string, keys ...string) []string {
	env := append(verificationEnvironment(),
		"GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+os.DevNull)
	cmd := exec.CommandContext(ctx, "git", "config", "--show-scope", "--null", "--get-regexp",
		"^("+strings.ReplaceAll(strings.Join(keys, "|"), ".", `\.`)+")$")
	cmd.Dir = root
	cmd.Env = gitSettingsEnvironment()
	// Git exits with 1 when nothing is set. Without an answer, no setting is kept.
	output, _ := cmd.Output()
	fields := strings.Split(string(output), "\x00")
	repository := map[string]bool{}
	for i := 0; i+1 < len(fields); i += 2 {
		if fields[i] == "local" || fields[i] == "worktree" {
			key, _, _ := strings.Cut(fields[i+1], "\n")
			repository[key] = true
		}
	}
	count := 0
	for i := 0; i+1 < len(fields); i += 2 {
		key, value, ok := strings.Cut(fields[i+1], "\n")
		// Git reads the repository's own settings by itself, and they win. A
		// repository cannot declare itself safe.
		if !ok || repository[key] && (key != "safe.directory" || fields[i] == "local" || fields[i] == "worktree") {
			continue
		}
		env = append(env, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", count, key), fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", count, value))
		count++
	}
	if count > 0 {
		env = append(env, fmt.Sprintf("GIT_CONFIG_COUNT=%d", count))
	}
	return env
}
