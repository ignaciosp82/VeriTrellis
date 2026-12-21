package project

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// ReadOnlyStatusToken fingerprints the inputs of ReadOnlyStatus without evaluating it:
// the clean Git revision, the configuration and mapping files, the imported
// requirements and criteria, the amount of recorded evidence, the resolved profile
// executables and the verification environment. Two equal tokens mean a status
// evaluated after the first one is still current, so callers that page through one
// status can reuse it. The token is empty when status cannot be current, such as in a
// dirty worktree; callers then evaluate status each time.
//
// Specification files are covered by the clean revision. Evidence is append-only, so
// its row count and highest ID change with every new record.
func ReadOnlyStatusToken(ctx context.Context, root string) (string, error) {
	root, cfg, err := verificationConfiguration(root)
	if err != nil {
		return "", err
	}
	revision, err := cleanRevision(ctx, root, cfg.Storage.Database)
	if err != nil || revision == "" {
		return "", nil
	}
	hash := sha256.New()
	write := func(parts ...any) {
		for _, part := range parts {
			fmt.Fprintf(hash, "%v\x00", part)
		}
	}
	write("v1", revision)
	files := append([]string{ConfigFile}, cfg.Paths.Mappings...)
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.Clean(name)))
		if err != nil {
			return "", err
		}
		write(name, len(data), fmt.Sprintf("%x", sha256.Sum256(data)))
	}
	names := make([]string, 0, len(cfg.Profiles))
	for name := range cfg.Profiles {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		profile, err := resolveProfile(ctx, cfg, name)
		write(name, profile.command, profile.binaryHash, err)
	}
	write(verificationEnvironment())
	watermark, err := databaseWatermark(ctx, root, cfg.Storage.Database)
	if err != nil {
		return "", err
	}
	write(watermark)
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// databaseWatermark summarizes what status reads from the database. Requirements and
// criteria change in place on reimport and retirement, so their rows are hashed;
// evidence and import membership only grow, so their size is enough.
func databaseWatermark(ctx context.Context, root, database string) (string, error) {
	db, err := openReadOnlyDatabase(root, database)
	if err != nil {
		return "", err
	}
	defer db.Close()
	hash := sha256.New()
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		fmt.Fprintln(hash, version)
		var queries []string
		if version >= 2 {
			retired := "0"
			if version >= 6 {
				retired = "retired"
			}
			queries = append(queries,
				`SELECT id, source, source_key, coalesce(external_id, ''), title, body, line, `+retired+` FROM requirement ORDER BY id`,
				`SELECT id, requirement_id, source_key, coalesce(external_id, ''), title, body, line, `+retired+` FROM criterion ORDER BY id`)
		}
		if version >= 3 {
			queries = append(queries, "SELECT count(*), coalesce(max(id), 0) FROM verification_evidence")
		}
		if version >= 4 {
			queries = append(queries, "SELECT count(*), coalesce(max(id), 0) FROM manual_evidence")
		}
		if version >= 6 {
			queries = append(queries, "SELECT count(*), count(DISTINCT revision) FROM import_membership")
		}
		for _, query := range queries {
			if err := hashRows(ctx, conn, hash, query); err != nil {
				return err
			}
		}
		return nil
	})
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}

func hashRows(ctx context.Context, conn *sql.Conn, hash io.Writer, query string) error {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return err
	}
	values := make([]sql.RawBytes, len(columns))
	pointers := make([]any, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(pointers...); err != nil {
			return err
		}
		for _, value := range values {
			fmt.Fprintf(hash, "%d:%s", len(value), value)
		}
		hash.Write([]byte{'\n'})
	}
	return rows.Err()
}
