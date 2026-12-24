package project

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"

	"veritrellis/internal/requirements"
)

type ImportEntry struct {
	Requirement requirements.Requirement
	Action      string
	Conflict    string
	// MovedFrom is the previous source of a requirement whose ID left that file.
	MovedFrom string
	movedKey  string
}

// ImportRequirements reports the plan before applying it in the same transaction.
func ImportRequirements(ctx context.Context, root string, apply bool, report func([]ImportEntry) error) error {
	cfg, exists, err := loadConfiguration(filepath.Join(root, ConfigFile), filepath.Base(root))
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("initialize the project with vt init first")
	}
	items, err := scanRequirements(root, cfg.Paths.Specifications, cfg.Paths.Importer)
	if err != nil {
		return err
	}
	db, err := openDatabase(root, cfg.Storage.Database, false)
	if err != nil {
		return fmt.Errorf("open project database: %w", err)
	}
	defer db.Close()
	return databaseTransaction(ctx, db, apply, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		plan, err := buildPlan(ctx, conn, items, version)
		if err != nil {
			return err
		}
		if err := report(plan); err != nil || !apply {
			return err
		}
		for _, entry := range plan {
			if entry.Conflict != "" {
				return errors.New("resolve the import conflicts before applying")
			}
		}
		if version < schemaVersion {
			if err := migrate(ctx, conn, cfg.Project.Name); err != nil {
				return err
			}
		}
		for _, entry := range plan {
			if entry.Action == "retire" || entry.Action == "retire-criteria" {
				if err := retire(ctx, conn, entry); err != nil {
					return err
				}
			} else if entry.Action != "unchanged" {
				if entry.MovedFrom != "" {
					// Keep the row, and with it the recorded evidence.
					if _, err := conn.ExecContext(ctx, "UPDATE requirement SET source=?, source_key=? WHERE external_id=?",
						entry.Requirement.Source, entry.Requirement.Key, entry.Requirement.ExternalID); err != nil {
						return err
					}
				}
				if err := upsertRequirement(ctx, conn, entry.Requirement); err != nil {
					return err
				}
			}
		}
		// Git reports the resolved worktree root, so compare against the resolved project root
		// (short Windows paths and macOS /var symlinks otherwise skip the snapshot).
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			if abs, err := filepath.Abs(resolved); err == nil {
				if revision, err := cleanRevision(ctx, abs, cfg.Storage.Database); err == nil {
					return recordMembership(ctx, conn, revision)
				}
			}
		}
		return ctx.Err()
	})
}

func buildPlan(ctx context.Context, conn *sql.Conn, items []requirements.Requirement, version int) ([]ImportEntry, error) {
	incoming := map[identity]map[string]bool{}
	seenKeys := make(map[identity]bool)
	seenIDs := make(map[string]string)
	moved := map[identity]identity{}
	present := make(map[identity]bool, len(items))
	for _, item := range items {
		present[identity{item.Source, item.Key}] = true
	}
	plan := make([]ImportEntry, 0, len(items))
	for _, item := range items {
		entry := ImportEntry{Requirement: item, Action: "add"}
		key := identity{item.Source, item.Key}
		switch {
		case item.Title == "":
			entry.Conflict = "requirement heading is empty"
		case seenKeys[key]:
			entry.Conflict = "duplicate requirement in the same document"
		case item.ExternalID != "" && seenIDs[item.ExternalID] != "":
			entry.Conflict = "requirement ID already used by " + seenIDs[item.ExternalID]
		}
		seenKeys[key] = true
		if item.ExternalID != "" {
			seenIDs[item.ExternalID] = item.Source
		}
		seenCriteria := make(map[string]bool)
		for _, criterion := range item.Criteria {
			if criterion.Title == "" || seenCriteria[criterion.Key] {
				entry.Conflict = "empty or duplicate scenario heading"
				break
			}
			seenCriteria[criterion.Key] = true
		}
		incoming[key] = seenCriteria
		if entry.Conflict == "" && version >= 2 {
			if err := compareExisting(ctx, conn, &entry, version, present); err != nil {
				return nil, err
			}
			if entry.MovedFrom != "" {
				moved[identity{entry.MovedFrom, entry.movedKey}] = key
			}
		}
		if entry.Conflict != "" {
			entry.Action = "conflict"
		}
		plan = append(plan, entry)
	}
	if version < 2 {
		return plan, nil
	}
	return planRetirements(ctx, conn, version, incoming, moved, plan)
}

func compareExisting(ctx context.Context, conn *sql.Conn, entry *ImportEntry, version int, present map[identity]bool) error {
	retiredColumn := "0"
	if version >= 6 {
		retiredColumn = "retired"
	}
	var retired bool
	item := entry.Requirement
	var source string
	var rowID int64
	var stored requirements.Item
	err := conn.QueryRowContext(ctx, `
		SELECT id, source, source_key, coalesce(external_id, ''), title, body, line, `+retiredColumn+`
		FROM requirement WHERE (source = ? AND source_key = ?) OR external_id = nullif(?, '')`,
		item.Source, item.Key, item.ExternalID).
		Scan(&rowID, &source, &stored.Key, &stored.ExternalID, &stored.Title, &stored.Body, &stored.Line, &retired)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if source != item.Source {
		if present[identity{source, stored.Key}] {
			entry.Conflict = "requirement ID already stored from " + source
			return nil
		}
		entry.Action, entry.MovedFrom, entry.movedKey = "move", source, stored.Key
		return nil
	}
	if retired {
		entry.Action = "restore"
		return nil
	}
	entry.Action = "update"
	if stored != item.Item {
		return nil
	}
	for _, criterion := range item.Criteria {
		var existing requirements.Item
		existing.Key = criterion.Key
		err := conn.QueryRowContext(ctx, `
			SELECT coalesce(external_id, ''), title, body, line FROM criterion
			WHERE requirement_id = ? AND source_key = ?`+activeFilter(version >= 6), rowID, criterion.Key).
			Scan(&existing.ExternalID, &existing.Title, &existing.Body, &existing.Line)
		if errors.Is(err, sql.ErrNoRows) || err == nil && existing != criterion {
			return nil
		}
		if err != nil {
			return err
		}
	}
	entry.Action = "unchanged"
	return nil
}

func upsertRequirement(ctx context.Context, conn *sql.Conn, item requirements.Requirement) error {
	var rowID int64
	if err := conn.QueryRowContext(ctx, `
		INSERT INTO requirement (source, source_key, external_id, title, body, line)
		VALUES (?, ?, nullif(?, ''), ?, ?, ?)
		ON CONFLICT (source, source_key) DO UPDATE SET retired=0, title=excluded.title, body=excluded.body, line=excluded.line
		RETURNING id`, item.Source, item.Key, item.ExternalID, item.Title, item.Body, item.Line).Scan(&rowID); err != nil {
		return err
	}
	for _, c := range item.Criteria {
		if _, err := conn.ExecContext(ctx, `
			INSERT INTO criterion (requirement_id, source_key, external_id, title, body, line)
			VALUES (?, ?, nullif(?, ''), ?, ?, ?)
			ON CONFLICT (requirement_id, source_key) DO UPDATE SET retired=0, title=excluded.title, body=excluded.body, line=excluded.line`,
			rowID, c.Key, c.ExternalID, c.Title, c.Body, c.Line); err != nil {
			return err
		}
	}
	return nil
}
