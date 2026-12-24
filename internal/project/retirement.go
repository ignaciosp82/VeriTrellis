package project

import (
	"context"
	"database/sql"

	"veritrellis/internal/requirements"
)

type identity struct{ source, key string }

func activeFilter(enabled bool) string {
	if enabled {
		return " AND retired=0"
	}
	return ""
}

func planRetirements(ctx context.Context, conn *sql.Conn, version int, incoming map[identity]map[string]bool, moved map[identity]identity, plan []ImportEntry) ([]ImportEntry, error) {
	join, where := "", ""
	if version >= 6 {
		join = " AND c.retired=0"
		where = " WHERE r.retired=0"
	}
	rows, err := conn.QueryContext(ctx, `SELECT r.source,r.source_key,coalesce(r.external_id,''),r.title,r.line,
 coalesce(c.source_key,''),coalesce(c.external_id,''),coalesce(c.title,''),coalesce(c.line,0)
 FROM requirement r LEFT JOIN criterion c ON c.requirement_id=r.id`+join+where+` ORDER BY r.id,c.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var last identity
	for rows.Next() {
		var r requirements.Requirement
		var c requirements.Item
		if err := rows.Scan(&r.Source, &r.Key, &r.ExternalID, &r.Title, &r.Line, &c.Key, &c.ExternalID, &c.Title, &c.Line); err != nil {
			return nil, err
		}
		key := identity{r.Source, r.Key}
		if target, ok := moved[key]; ok {
			key = target
			r.Source, r.Key = key.source, key.key
		}
		criteria, exists := incoming[key]
		if exists && (c.Key == "" || criteria[c.Key]) {
			continue
		}
		if key != last {
			action := "retire"
			if exists {
				action = "retire-criteria"
			}
			plan = append(plan, ImportEntry{Requirement: r, Action: action})
			last = key
		}
		if c.Key != "" {
			item := &plan[len(plan)-1].Requirement
			item.Criteria = append(item.Criteria, c)
		}
	}
	return plan, rows.Err()
}

func retire(ctx context.Context, conn *sql.Conn, entry ImportEntry) error {
	r := entry.Requirement
	if entry.Action == "retire" {
		if _, err := conn.ExecContext(ctx, "UPDATE requirement SET retired=1 WHERE source=? AND source_key=?", r.Source, r.Key); err != nil {
			return err
		}
	}
	for _, c := range r.Criteria {
		if _, err := conn.ExecContext(ctx, `UPDATE criterion SET retired=1 WHERE requirement_id=(SELECT id FROM requirement WHERE source=? AND source_key=?) AND source_key=?`, r.Source, r.Key, c.Key); err != nil {
			return err
		}
	}
	return nil
}

// Criterion zero records the requirement itself, including requirements without scenarios.
func recordMembership(ctx context.Context, conn *sql.Conn, revision string) error {
	if _, err := conn.ExecContext(ctx, "DELETE FROM import_membership WHERE revision=?", revision); err != nil {
		return err
	}
	// Reserve (0,0) for an explicit empty import. Real row IDs start at one.
	_, err := conn.ExecContext(ctx, `INSERT INTO import_membership
 SELECT ?,id,0 FROM requirement WHERE retired=0 UNION ALL
 SELECT ?,requirement_id,id FROM criterion WHERE retired=0 UNION ALL
 SELECT ?,0,0 WHERE NOT EXISTS (SELECT 1 FROM requirement WHERE retired=0)`, revision, revision, revision)
	return err
}

type Removal struct {
	Requirement string `json:"requirement"`
	Criterion   string `json:"criterion,omitempty"`
}

func (r Removal) String() string {
	if r.Criterion == "" {
		return "Removed requirement: " + r.Requirement
	}
	return "Removed criterion: " + r.Requirement + " / " + r.Criterion
}

func readRemovals(ctx context.Context, root, database, base string, items []RequirementDetails) ([]Removal, error) {
	db, err := openDatabase(root, database, false)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	active := map[[2]int64]bool{}
	for _, r := range items {
		active[[2]int64{r.rowID, 0}] = true
		for _, c := range r.Criteria {
			active[[2]int64{r.rowID, c.rowID}] = true
		}
	}
	var removed []Removal
	err = databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil || version < 6 {
			return err
		}
		rows, err := conn.QueryContext(ctx, `SELECT m.requirement_id,m.criterion_id,coalesce(r.external_id,'local:'||r.id),coalesce(c.external_id,'local:'||c.id,'')
 FROM import_membership m JOIN requirement r ON r.id=m.requirement_id LEFT JOIN criterion c ON c.id=m.criterion_id
 WHERE revision=? ORDER BY m.requirement_id,m.criterion_id`, base)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var key [2]int64
			var r Removal
			if err := rows.Scan(&key[0], &key[1], &r.Requirement, &r.Criterion); err != nil {
				return err
			}
			if !active[key] {
				removed = append(removed, r)
			}
		}
		return rows.Err()
	})
	return removed, err
}
