package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"
)

func openDatabase(root, relative string, create bool) (*sql.DB, error) {
	return openSQLite(root, relative, create, false)
}

func openReadOnlyDatabase(root, relative string) (*sql.DB, error) {
	return openSQLite(root, relative, false, true)
}

func openSQLite(root, relative string, create, readOnly bool) (*sql.DB, error) {
	if !filepath.IsLocal(relative) || filepath.Clean(relative) == "." || strings.ContainsAny(relative, "?#") {
		return nil, errors.New("storage.database must name a local file inside the project")
	}
	path := filepath.Join(root, relative)
	if strings.EqualFold(path, filepath.Join(root, ConfigFile)) {
		return nil, errors.New("database path conflicts with the configuration file")
	}
	parent, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	dir := root
	if parent != "." {
		for _, component := range strings.Split(parent, string(filepath.Separator)) {
			dir = filepath.Join(dir, component)
			if create {
				if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
					return nil, err
				}
			}
			if err := checkLocation(dir, true); err != nil {
				return nil, missingDatabase(err, relative)
			}
		}
	}
	for _, suffix := range []string{"", "-journal", "-wal", "-shm"} {
		if err := checkLocation(path+suffix, false); err != nil && (!errors.Is(err, os.ErrNotExist) || suffix == "" && !create) {
			return nil, missingDatabase(err, relative)
		}
	}

	mode := "rwc"
	if readOnly {
		mode = "ro"
		// An interrupted write leaves a journal, and only a connection that can
		// write restores the last complete state. Transactions still only read.
		if _, err := os.Lstat(path + "-journal"); err == nil {
			mode = "rw"
		}
	}
	return sql.Open("sqlite", databaseURI(filepath.ToSlash(path), mode))
}

// databaseURI escapes the characters of a path that SQLite reads as syntax. The
// empty authority keeps the server of a Windows network path in the path.
func databaseURI(path, mode string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	location := url.URL{Path: path}
	return "file://" + location.EscapedPath() + "?mode=" + mode
}

// missingDatabase explains the usual cause of a missing file: Git does not
// carry the database, so a new clone has none.
func missingDatabase(err error, relative string) error {
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s does not exist here; run vt init to create it: %w", filepath.ToSlash(relative), err)
	}
	return err
}

func initializeDatabase(ctx context.Context, root, relative, name string) error {
	db, err := openDatabase(root, relative, true)
	if err != nil {
		return err
	}
	defer db.Close()
	return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		return migrate(ctx, conn, name)
	})
}

// errDatabaseBusy reports that another process holds the database. A
// verification holds it while its command runs, so that can last minutes.
var errDatabaseBusy = errors.New("BLOCKED: another vt command is using the project database")

// databaseBusyTimeout is how long a transaction waits for another process.
var databaseBusyTimeout = 5 * time.Second

func isBusy(err error) bool {
	var failure *sqlite.Error
	const sqliteBusy = 5
	return errors.As(err, &failure) && failure.Code()&0xff == sqliteBusy
}

func databaseTransaction(ctx context.Context, db *sql.DB, write bool, work func(*sql.Conn) error) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, fmt.Sprintf("PRAGMA busy_timeout = %d", databaseBusyTimeout.Milliseconds())); err != nil {
		return err
	}
	begin := "BEGIN IMMEDIATE"
	// query_only survives COMMIT on pooled connections. Set it for both
	// modes before BEGIN. SQLite still enforces a read-only file handle.
	queryMode := "PRAGMA query_only = OFF"
	if !write {
		queryMode = "PRAGMA query_only = ON"
		begin = "BEGIN"
	}
	if _, err := conn.ExecContext(ctx, queryMode); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, begin); err != nil {
		if isBusy(err) {
			return fmt.Errorf("%w; try again when it ends", errDatabaseBusy)
		}
		return err
	}
	defer conn.ExecContext(context.Background(), "ROLLBACK")

	if err := work(conn); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "COMMIT")
	return err
}

// The local-only ID is longer than user-configured project IDs and survives
// renames. Two independent databases with the same project name stay isolated.
const localHistoryDDL = `
CREATE TABLE history_local_project (
 id INTEGER PRIMARY KEY CHECK(id=1),
 uid TEXT NOT NULL UNIQUE
);
INSERT INTO history_local_project VALUES(1,'local:'||lower(hex(randomblob(64))));`

func databaseVersion(ctx context.Context, conn *sql.Conn, allowEmpty bool) (int, error) {
	var version, owner int
	if err := conn.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return 0, err
	}
	if err := conn.QueryRowContext(ctx, "PRAGMA application_id").Scan(&owner); err != nil {
		return 0, err
	}
	if owner != applicationID {
		if !allowEmpty {
			return 0, errors.New("database does not belong to VeriTrellis")
		}
		var objects int
		if err := conn.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema").Scan(&objects); err != nil {
			return 0, err
		}
		if owner != 0 || version != 0 || objects != 0 {
			return 0, errors.New("database does not belong to VeriTrellis")
		}
	}
	if version > schemaVersion || version < 0 || (shortHistoryKey && owner == applicationID && version != schemaVersion) {
		return 0, fmt.Errorf("unsupported schema version %d", version)
	}
	return version, nil
}

func migrate(ctx context.Context, conn *sql.Conn, name string) error {
	version, err := databaseVersion(ctx, conn, true)
	if err != nil {
		return err
	}
	if version == 0 {
		if _, err := conn.ExecContext(ctx, `
			CREATE TABLE project (
				id INTEGER PRIMARY KEY CHECK (id = 1),
				name TEXT NOT NULL,
				initialized_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
			)`); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "INSERT INTO project (id, name) VALUES (1, ?)", name); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("PRAGMA application_id = %d", applicationID)); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "PRAGMA user_version = 1"); err != nil {
			return err
		}
	}
	var storedName string
	if err := conn.QueryRowContext(ctx, "SELECT name FROM project WHERE id = 1").Scan(&storedName); err != nil {
		return err
	}
	if version < 2 {
		if _, err := conn.ExecContext(ctx, `
			CREATE TABLE requirement (
				id INTEGER PRIMARY KEY,
				source TEXT NOT NULL,
				source_key TEXT NOT NULL,
				external_id TEXT,
				title TEXT NOT NULL,
				body TEXT NOT NULL,
				line INTEGER NOT NULL,
				UNIQUE (source, source_key)
			);
			CREATE UNIQUE INDEX requirement_external_id ON requirement(external_id);
			CREATE TABLE criterion (
				id INTEGER PRIMARY KEY,
				requirement_id INTEGER NOT NULL REFERENCES requirement(id),
				source_key TEXT NOT NULL,
				external_id TEXT,
				title TEXT NOT NULL,
				body TEXT NOT NULL,
				line INTEGER NOT NULL,
				UNIQUE (requirement_id, source_key)
			);
			PRAGMA user_version = 2`); err != nil {
			return err
		}
	}
	if version < 3 {
		if _, err := conn.ExecContext(ctx, `
			CREATE TABLE verification_evidence (
				id `+automatedID+`,
				criterion_id INTEGER NOT NULL REFERENCES criterion(id),
				revision TEXT NOT NULL,
				selector TEXT NOT NULL,
				profile TEXT NOT NULL,
				plan_hash TEXT NOT NULL,
				environment_hash TEXT NOT NULL,
				command_json TEXT NOT NULL,
				result TEXT NOT NULL CHECK (result IN ('PASSED', 'FAILED', 'SKIPPED', 'TIMEOUT', 'ERROR')),
				exit_code INTEGER,
				duration_ms INTEGER NOT NULL,
				recorded_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
			`+automatedKey+`;
			PRAGMA user_version = 3`); err != nil {
			return err
		}
	}
	if version < 4 {
		if _, err := conn.ExecContext(ctx, `
			CREATE TABLE manual_evidence (
				id INTEGER PRIMARY KEY,
				criterion_id INTEGER NOT NULL REFERENCES criterion(id),
				revision TEXT NOT NULL,
				context_hash TEXT NOT NULL,
				author TEXT NOT NULL,
				description TEXT NOT NULL,
				result TEXT NOT NULL CHECK (result IN ('PASSED', 'FAILED')),
				recorded_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
			);
			PRAGMA user_version = 4`); err != nil {
			return err
		}
	}
	if version < 5 {
		_, err := conn.ExecContext(ctx, `
			ALTER TABLE verification_evidence ADD COLUMN evidence_type TEXT NOT NULL DEFAULT 'unclassified';
			ALTER TABLE verification_evidence ADD COLUMN evidence_origin TEXT NOT NULL DEFAULT 'unknown';
			PRAGMA user_version = 5`)
		if err != nil {
			return err
		}
	}
	if version < 6 {
		_, err := conn.ExecContext(ctx, `
        ALTER TABLE requirement ADD COLUMN retired INTEGER NOT NULL DEFAULT 0;
        ALTER TABLE criterion ADD COLUMN retired INTEGER NOT NULL DEFAULT 0;
        CREATE TABLE import_membership (
            revision TEXT NOT NULL, requirement_id INTEGER NOT NULL, criterion_id INTEGER NOT NULL,
            PRIMARY KEY (revision, requirement_id, criterion_id)
        );
        PRAGMA user_version = 6`)
		if err != nil {
			return err
		}
	}
	if version < 7 {
		// Stable identifiers let bundles be reimported without duplicates. Context hashes
		// let imported evidence be compared with a workspace that has other paths.
		_, err := conn.ExecContext(ctx, `
        ALTER TABLE verification_evidence ADD COLUMN evidence_uid TEXT;
        ALTER TABLE verification_evidence ADD COLUMN context_portable TEXT NOT NULL DEFAULT '';
        ALTER TABLE verification_evidence ADD COLUMN context_strict TEXT NOT NULL DEFAULT '';
        ALTER TABLE verification_evidence ADD COLUMN imported_from TEXT NOT NULL DEFAULT '';
        ALTER TABLE manual_evidence ADD COLUMN evidence_uid TEXT;
        ALTER TABLE manual_evidence ADD COLUMN imported_from TEXT NOT NULL DEFAULT '';
        UPDATE verification_evidence SET evidence_uid = lower(hex(randomblob(16))) WHERE evidence_uid IS NULL;
        UPDATE manual_evidence SET evidence_uid = lower(hex(randomblob(16))) WHERE evidence_uid IS NULL;
        CREATE UNIQUE INDEX verification_evidence_uid ON verification_evidence(evidence_uid);
        CREATE UNIQUE INDEX manual_evidence_uid ON manual_evidence(evidence_uid);
        PRAGMA user_version = 7`)
		if err != nil {
			return err
		}
	}
	if version < 8 {
		// Older evidence keeps an empty failure kind: the element was not recorded.
		if _, err := conn.ExecContext(ctx, `
        ALTER TABLE verification_evidence ADD COLUMN failure_kind TEXT NOT NULL DEFAULT ''
            CHECK (failure_kind IN ('', 'failure', 'error'));
        PRAGMA user_version = 8`); err != nil {
			return err
		}
	}
	if version < 9 {
		// Evidence without a dependency scan keeps an empty summary.
		_, err := conn.ExecContext(ctx, `
        ALTER TABLE verification_evidence ADD COLUMN scan_json TEXT NOT NULL DEFAULT '';
        PRAGMA user_version = 9`)
		if err != nil {
			return err
		}
	}
	if version < 10 {
		// Readers list each criterion's evidence newest first. These indexes serve that
		// order directly instead of scanning the table and sorting it per criterion.
		_, err := conn.ExecContext(ctx, `
        CREATE INDEX IF NOT EXISTS verification_evidence_criterion_time ON verification_evidence(criterion_id, recorded_at DESC, id DESC);
        CREATE INDEX IF NOT EXISTS manual_evidence_criterion_time ON manual_evidence(criterion_id, recorded_at DESC, id DESC);
        PRAGMA user_version = 10`)
		if err != nil {
			return err
		}
	}
	if version < 11 {
		// Evidence without a mutation report keeps an empty summary.
		_, err := conn.ExecContext(ctx, `
        ALTER TABLE verification_evidence ADD COLUMN mutation_json TEXT NOT NULL DEFAULT '';
        PRAGMA user_version = 11`)
		if err != nil {
			return err
		}
	}
	if version < 12 {
		// Requests that agents make through MCP wait here for a person's decision.
		_, err := conn.ExecContext(ctx, `
        CREATE TABLE agent_request (
            id INTEGER PRIMARY KEY,
            request_uid TEXT NOT NULL UNIQUE,
            kind TEXT NOT NULL,
            state TEXT NOT NULL,
            revision TEXT NOT NULL,
            requirement TEXT NOT NULL,
            criterion TEXT NOT NULL DEFAULT '',
            profile TEXT NOT NULL DEFAULT '',
            reason TEXT NOT NULL,
            client TEXT NOT NULL DEFAULT '',
            requested_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
            decided_at TEXT NOT NULL DEFAULT '',
            note TEXT NOT NULL DEFAULT '',
            payload_json TEXT NOT NULL
        );
        PRAGMA user_version = 12`)
		if err != nil {
			return err
		}
	}
	if version < 13 {
		if _, err := conn.ExecContext(ctx, localHistoryDDL+historyDDL); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, "PRAGMA user_version = 13"); err != nil {
			return err
		}
	}
	if version < 14 {
		if err := migrateHistoryLinks(ctx, conn, version); err != nil {
			return err
		}
	}
	if version < 16 {
		// Version 15 added a block codec without changing tables.
		if _, err := conn.ExecContext(ctx, compactLinkDDL); err != nil {
			return err
		}
		if shortHistoryKey {
			_, err := conn.ExecContext(ctx, "DROP INDEX verification_evidence_criterion_time; PRAGMA user_version=17")
			return err
		}
	}
	return nil
}

func checkLocation(path string, directory bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if isLink(info) || (directory && !info.IsDir()) || (!directory && !info.Mode().IsRegular()) {
		return fmt.Errorf("unexpected file type at %s", path)
	}
	return nil
}
