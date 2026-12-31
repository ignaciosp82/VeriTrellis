package project

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGitEnvironmentKeepsOnlyChosenSettings(t *testing.T) {
	root := t.TempDir()
	global := filepath.Join(t.TempDir(), "config")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"config", "--global", "--add", "safe.directory", "/first"},
		{"config", "--global", "--add", "safe.directory", "/second"},
		{"config", "--global", "core.autocrlf", "true"},
		{"config", "--global", "core.fsmonitor", "/bin/hook"},
		{"config", "--global", "core.eol", "crlf"},
		{"config", "core.eol", "lf"},
		{"config", "safe.directory", "*"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, output)
		}
	}
	settings := func(env []string) (values []string) {
		for _, entry := range env {
			if strings.HasPrefix(entry, "GIT_CONFIG_KEY_") || strings.HasPrefix(entry, "GIT_CONFIG_VALUE_") {
				_, value, _ := strings.Cut(entry, "=")
				values = append(values, value)
			}
		}
		return values
	}
	safe := []string{"safe.directory", "/first", "safe.directory", "/second"}
	if got := settings(gitReadEnvironment(t.Context(), root)); !slices.Equal(got, safe) {
		t.Fatalf("unexpected settings: %q", got)
	}
	if got := settings(gitWorktreeEnvironment(t.Context(), root)); !slices.Equal(got, append(safe, "core.autocrlf", "true")) {
		t.Fatalf("unexpected worktree settings: %q", got)
	}
}

func TestDatabaseURI(t *testing.T) {
	for path, want := range map[string]string{
		"/home/me/what?/state.db": "file:///home/me/what%3F/state.db?mode=ro",
		"/home/50% #1/state.db":   "file:///home/50%25%20%231/state.db?mode=ro",
		"C:/work/state.db":        "file:///C:/work/state.db?mode=ro",
		"//server/share/state.db": "file:////server/share/state.db?mode=ro",
	} {
		if got := databaseURI(path, "ro"); got != want {
			t.Errorf("databaseURI(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestReadAfterInterruptedWrite(t *testing.T) {
	root := t.TempDir()
	if _, err := Initialize(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	db, err := openDatabase(root, defaultDatabase, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	crashed := t.TempDir()
	state := filepath.Dir(defaultDatabase)
	err = databaseTransaction(t.Context(), db, true, func(conn *sql.Conn) error {
		// A small cache writes the unfinished transaction to the database file.
		if _, err := conn.ExecContext(t.Context(), `PRAGMA cache_size = 1;
			CREATE TABLE unfinished (value TEXT);
			WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 2000)
			INSERT INTO unfinished SELECT hex(randomblob(200)) FROM n`); err != nil {
			return err
		}
		if _, err := os.Stat(filepath.Join(root, defaultDatabase+"-journal")); err != nil {
			t.Fatalf("the fixture has no journal: %v", err)
		}
		if err := os.CopyFS(filepath.Join(crashed, state), os.DirFS(filepath.Join(root, state))); err != nil {
			return err
		}
		return context.Canceled
	})
	if err != context.Canceled {
		t.Fatal(err)
	}
	reader, err := openReadOnlyDatabase(crashed, defaultDatabase)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	err = databaseTransaction(t.Context(), reader, false, func(conn *sql.Conn) error {
		_, err := databaseVersion(t.Context(), conn, false)
		if err != nil {
			return err
		}
		var tables int
		if err := conn.QueryRowContext(t.Context(), "SELECT count(*) FROM sqlite_schema WHERE name = 'unfinished'").Scan(&tables); err != nil {
			return err
		}
		if tables != 0 {
			t.Error("the unfinished transaction is visible")
		}
		if _, err := conn.ExecContext(t.Context(), "CREATE TABLE other (value TEXT)"); err == nil {
			t.Error("a read transaction changed the database")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGitCredentialIsolation(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "trace.json")
	t.Setenv(DefaultSigningKey, "vt-sentinel-private")
	t.Setenv("GIT_TRACE2_EVENT", trace)
	t.Setenv("GIT_TRACE2_ENV_VARS", DefaultSigningKey)
	t.Setenv("VT_TEST_CUSTOM_KEY", "vt-sentinel-private")
	for _, entry := range gitSettingsEnvironment() {
		if strings.Contains(entry, "vt-sentinel-private") {
			t.Fatal("Git settings probe inherited a credential")
		}
	}
	gitReadEnvironment(t.Context(), t.TempDir())
	if _, err := os.Stat(trace); !os.IsNotExist(err) {
		t.Fatal("Git settings probe inherited trace configuration")
	}
}
