package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"time"
	"unicode/utf8"
)

const historyDDL = `
CREATE TABLE history_run (
 project TEXT NOT NULL, run TEXT NOT NULL, current_scope TEXT NOT NULL,
 metadata BLOB NOT NULL, checksum BLOB NOT NULL, manifest BLOB NOT NULL, records INTEGER NOT NULL, bytes INTEGER NOT NULL,
 PRIMARY KEY(project,run)
) WITHOUT ROWID;
CREATE TABLE history_definition (
 project TEXT NOT NULL, kind TEXT NOT NULL, id TEXT NOT NULL, payload BLOB NOT NULL,
 PRIMARY KEY(project,kind,id)
) WITHOUT ROWID;
CREATE TABLE history_run_definition (
 project TEXT NOT NULL, run TEXT NOT NULL, kind TEXT NOT NULL, id TEXT NOT NULL,
 PRIMARY KEY(project,run,kind,id),
 FOREIGN KEY(project,run) REFERENCES history_run,
 FOREIGN KEY(project,kind,id) REFERENCES history_definition
) WITHOUT ROWID;
CREATE TABLE history_fact (
 project TEXT NOT NULL, run TEXT NOT NULL, kind TEXT NOT NULL, id TEXT NOT NULL, payload BLOB NOT NULL, checksum BLOB NOT NULL,
 PRIMARY KEY(project,run,kind,id),
 FOREIGN KEY(project,run) REFERENCES history_run
) WITHOUT ROWID;
CREATE INDEX history_fact_lookup ON history_fact(project,kind,id,run);
CREATE TABLE history_assignment (
 project TEXT NOT NULL, run TEXT NOT NULL, mapping TEXT NOT NULL,
 PRIMARY KEY(project,run,mapping),
 FOREIGN KEY(project,run) REFERENCES history_run
) WITHOUT ROWID;
`

const historyDropDDL = `
DROP TABLE history_assignment;
DROP TABLE history_fact;
DROP TABLE history_run_definition;
DROP TABLE history_definition;
DROP TABLE history_run;`

const (
	historyMaxRecords = 250000
	historyMaxBytes   = 64 << 20
	historyMaxPayload = 16 << 20
	historyMaxKey     = 4096
)

var errHistoryLimit = errors.New("history snapshot exceeds SQLite limits")

type sqliteHistory struct{ root, database string }

func (sqliteHistory) capabilities() historyCapabilities {
	return snapshotReads | atomicPublication | projectIsolation
}

func (s sqliteHistory) publishRun(ctx context.Context, key historyKey, h historyModel) error {
	db, err := openDatabase(s.root, s.database, false)
	if err != nil {
		return err
	}
	defer db.Close()
	return databaseTransaction(ctx, db, true, func(conn *sql.Conn) error {
		if err := migrate(ctx, conn, key.Project); err != nil {
			return err
		}
		return storeHistoryRun(ctx, conn, key, h, false)
	})
}

func (s sqliteHistory) readRun(ctx context.Context, key historyKey) (historyModel, error) {
	db, err := openReadOnlyDatabase(s.root, s.database)
	if err != nil {
		return historyModel{}, err
	}
	defer db.Close()
	var h historyModel
	err = visitHistoryRuns(ctx, db, []historyKey{key}, func(_ int, snapshot historyModel) error {
		h = snapshot
		return nil
	})
	if err != nil {
		return historyModel{}, err
	}
	return h, nil
}

// Codec per record kind. Immutable definitions are shared between runs.
// Scopes have caller-supplied names, so their contents stay run-local.
type historyCodec struct {
	shared bool
	write  func(func(string, any) error) error
	read   func(string, []byte) error
}

func historyRows[T any, M ~map[string]T](rows *M, shared bool) historyCodec {
	return historyCodec{shared, func(emit func(string, any) error) error {
		for id, value := range *rows {
			if err := emit(id, value); err != nil {
				return err
			}
		}
		return nil
	}, func(id string, data []byte) error {
		var value T
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		if *rows == nil {
			*rows = make(M)
		}
		(*rows)[id] = value
		return nil
	}}
}

func historyCodecs(h *historyModel) map[string]historyCodec {
	return map[string]historyCodec{
		"scope":       historyRows(&h.Scopes, false),
		"requirement": historyRows(&h.Requirements, true),
		"criterion":   historyRows(&h.Criteria, true),
		"profile":     historyRows(&h.Profiles, true),
		"mapping":     historyRows(&h.Mappings, true),
		"context":     historyRows(&h.Contexts, true),
		"process":     historyRows(&h.Processes, false),
		"result":      historyRows(&h.Results, false),
		"evidence":    historyRows(&h.Evidence, false),
		"review":      historyRows(&h.Reviews, false),
	}
}

func historyKeys(ids ...string) error {
	for _, id := range ids {
		if len(id) == 0 || len(id) > historyMaxKey || !utf8.ValidString(id) {
			return errHistoryLimit
		}
	}
	return nil
}

// Membership is a set. Normalize a private copy before comparing a replay.
func canonicalHistory(h historyModel) historyModel {
	h.Scopes = maps.Clone(h.Scopes)
	for id, s := range h.Scopes {
		s.Members = slices.Clone(s.Members)
		slices.Sort(s.Members)
		h.Scopes[id] = s
	}
	return h
}

// Recompute on each launch because callers supply mutable maps. This costs
// work proportional to the selection but avoids scanning earlier process facts.
// The invocation's definitions, scope and ordered selection are fixed before
// the first launch. A later launch can add contexts but cannot retarget it.
func historyManifest(h historyModel, key historyKey) ([32]byte, error) {
	r := h.Runs[key.Run]
	// Version IDs already authenticate their definition contents. Include
	// their sorted sets, avoiding a second serialization of every definition.
	if len(h.Reviews) == 0 {
		h.Reviews = nil
	}
	data, err := json.Marshal(struct {
		Key                                        historyKey
		Scope, Current                             string
		Scopes                                     map[string]historyScope
		Reviews                                    map[string]historyReview
		Requirements, Criteria, Profiles, Mappings []string
		Attempt                                    int
		Started                                    time.Time
		Selection                                  []historyCheck
	}{key, r.Scope, h.CurrentScope, h.Scopes, h.Reviews,
		slices.Sorted(maps.Keys(h.Requirements)), slices.Sorted(maps.Keys(h.Criteria)),
		slices.Sorted(maps.Keys(h.Profiles)), slices.Sorted(maps.Keys(h.Mappings)), r.Attempt, r.Started.UTC(), r.Selection})
	return sha256.Sum256(data), err
}

type historyHeader struct {
	scope          string
	run            historyRun
	manifest       []byte
	records, bytes int
}

func readHistoryHeader(ctx context.Context, conn *sql.Conn, key historyKey) (historyHeader, error) {
	var header historyHeader
	if err := historyKeys(key.Project, key.Run); err != nil {
		return header, err
	}
	var raw, checksum []byte
	err := conn.QueryRowContext(ctx, `SELECT
 CASE WHEN length(CAST(current_scope AS BLOB))<=? THEN current_scope END,
 CASE WHEN length(CAST(metadata AS BLOB))<=? THEN metadata END,
 CASE WHEN length(CAST(checksum AS BLOB))=32 THEN checksum END,
 CASE WHEN length(CAST(manifest AS BLOB))=32 THEN manifest END,records,bytes
 FROM history_run WHERE project=? AND run=?`, historyMaxKey, historyMaxPayload, key.Project, key.Run).Scan(&header.scope, &raw, &checksum, &header.manifest, &header.records, &header.bytes)
	if err != nil {
		return header, err
	}
	if header.records < 0 || header.records > historyMaxRecords || header.bytes < len(raw) || header.bytes > historyMaxBytes || len(raw) == 0 || len(header.manifest) != 32 {
		return header, errHistoryLimit
	}
	if !bytes.Equal(checksum, historyChecksum(key, "header", string(header.manifest), raw)) {
		return header, errors.New("history metadata checksum mismatch")
	}
	header.bytes -= len(raw)
	return header, json.Unmarshal(raw, &header.run)
}

// Bind the checksum to its row to detect accidental swaps as well as bit
// errors. It is not a signature and does not establish trust.
func historyChecksum(key historyKey, kind, id string, payload []byte) []byte {
	sum := sha256.New()
	var header []byte
	for _, field := range []string{key.Project, key.Run, kind, id} {
		header = frameText(header, field)
	}
	sum.Write(header)
	sum.Write(payload)
	return sum.Sum(nil)
}

func storeHistoryRun(ctx context.Context, conn *sql.Conn, key historyKey, h historyModel, extend bool) error {
	if err := historyKeys(key.Project, key.Run, h.CurrentScope); err != nil {
		return err
	}
	if err := validateSnapshot(key, h); err != nil {
		return err
	}
	h = canonicalHistory(h)
	r := h.Runs[key.Run]
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if len(raw) > historyMaxPayload {
		return errHistoryLimit
	}
	manifest, err := historyManifest(h, key)
	if err != nil {
		return err
	}
	checksum := historyChecksum(key, "header", string(manifest[:]), raw)
	old, err := readHistoryHeader(ctx, conn, key)
	switch {
	case errors.Is(err, sql.ErrNoRows) && !extend:
		err = historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_run VALUES(?,?,?,?,?,?,0,0)", key.Project, key.Run, h.CurrentScope, raw, checksum, manifest[:]))
		if err != nil {
			return err
		}
	case err != nil:
		return err
	case !extend:
		previous, err := loadHistoryRun(ctx, conn, key)
		if err != nil {
			return err
		}
		if err := previous.admitRun(historyInvocation{key.Project, key.Run, r}); err != nil {
			return err
		}
		// Compare records by kind and ID, ignoring nil versus empty maps.
		priorRows := historyCodecs(&previous)
		for kind, codec := range historyCodecs(&h) {
			prior := priorRows[kind]
			if err := sameHistoryRows(codec, prior); err != nil {
				return err
			}
		}
		if previous.CurrentScope != h.CurrentScope {
			return errors.New("conflicting history scope")
		}
		return nil
	default:
		if !old.run.Partial || r.Ended.Before(old.run.Ended) || len(h.Processes) == 0 || !bytes.Equal(old.manifest, manifest[:]) {
			return errors.New("invalid history extension")
		}
	}
	facts := historyInsertBatch{table: "history_fact", tuple: "(?,?,?,?,?,?)"}
	records, size := old.records, old.bytes+len(raw)
	codecs := historyCodecs(&h)
	if !extend {
		codecs, err = catalogCodecs(h)
		if err != nil {
			return err
		}
	}
	// The header counts physical records. Enforce the logical limit as well
	// when definitions share a catalog and a separate bindings row.
	extra := 0
	if _, packed := codecs[catalogKind]; packed {
		extra = catalogRecords(h) - 2
	} else if extend && len(h.Criteria) >= compactMin {
		var packed bool
		if err := conn.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM history_run_definition WHERE project=? AND run=? AND kind=?)", key.Project, key.Run, catalogKind).Scan(&packed); err != nil {
			return err
		}
		if packed {
			extra = catalogRecords(h) - 2
		}
	}
	for kind, codec := range codecs {
		if extend && kind != "context" && kind != "process" && kind != "result" && kind != "evidence" {
			continue
		}
		err := codec.write(func(id string, value any) error {
			if err := historyKeys(id); err != nil {
				return err
			}
			payload, err := json.Marshal(value)
			if err != nil {
				return err
			}
			if len(payload) > historyMaxPayload {
				return errHistoryLimit
			}
			if codec.shared {
				insert, err := conn.ExecContext(ctx, `INSERT INTO history_definition VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, key.Project, kind, id, payload)
				if err != nil {
					return err
				}
				n, err := insert.RowsAffected()
				if err != nil {
					return err
				}
				if n == 0 {
					var same bool
					if err := conn.QueryRowContext(ctx, `SELECT payload=? FROM history_definition WHERE project=? AND kind=? AND id=?`, payload, key.Project, kind, id).Scan(&same); err != nil {
						return err
					}
					if !same {
						return errors.New("conflicting history definition")
					}
				}
				res, err := conn.ExecContext(ctx, `INSERT INTO history_run_definition VALUES(?,?,?,?) ON CONFLICT DO NOTHING`, key.Project, key.Run, kind, id)
				if err != nil {
					return err
				}
				n, err = res.RowsAffected()
				if err != nil {
					return err
				}
				if n == 0 {
					// Only an extension may reuse an existing context association.
					if !extend {
						return errors.New("missing history definition link")
					}
					var found int
					return conn.QueryRowContext(ctx, `SELECT 1 FROM history_run_definition WHERE project=? AND run=? AND kind=? AND id=?`, key.Project, key.Run, kind, id).Scan(&found)
				}
			} else {
				stored, err := encodeHistoryBlock(payload)
				if err != nil {
					return err
				}
				if err := facts.add(ctx, conn, len(stored), key.Project, key.Run, kind, id, stored, historyChecksum(key, kind, id, stored)); err != nil {
					return err
				}
			}
			records++
			size += len(payload) + len(id)
			if size > historyMaxBytes || records+extra > historyMaxRecords {
				return errHistoryLimit
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	if err := facts.flush(ctx, conn); err != nil {
		return err
	}
	assignments := historyInsertBatch{table: "history_assignment", tuple: "(?,?,?)"}
	// A mapping identifies exactly one selected (criterion, case) pair.
	// Its unique assignment prevents a later group from reusing a prior check.
	for _, p := range h.Processes {
		for _, c := range p.Checks {
			if err := assignments.add(ctx, conn, 0, key.Project, key.Run, c.MappingVersion); err != nil {
				return err
			}
		}
	}
	if err := assignments.flush(ctx, conn); err != nil {
		return err
	}
	return historyWriteOne(conn.ExecContext(ctx, `UPDATE history_run SET metadata=?,checksum=?,records=?,bytes=? WHERE project=? AND run=?`, raw, checksum, records, size, key.Project, key.Run))
}

func historyWriteOne(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("incomplete history write")
	}
	return nil
}

func sameHistoryRows(a, b historyCodec) error {
	values := make(map[string]any)
	if err := a.write(func(id string, v any) error { values[id] = v; return nil }); err != nil {
		return err
	}
	conflict := errors.New("conflicting history facts")
	err := b.write(func(id string, v any) error {
		if !reflect.DeepEqual(values[id], v) {
			return conflict
		}
		delete(values, id)
		return nil
	})
	if err != nil || len(values) > 0 {
		return conflict
	}
	return nil
}

// Own the SQLite snapshot. No connection or cache escapes to the visitor.
// A write transaction can change a definition between reads, so it must
// never opt into skipping the payload.
func visitHistoryRuns(ctx context.Context, db *sql.DB, keys []historyKey, visit func(int, historyModel) error) error {
	return databaseTransaction(ctx, db, false, func(conn *sql.Conn) error {
		version, err := databaseVersion(ctx, conn, false)
		if err != nil {
			return err
		}
		if version < 13 {
			return fmt.Errorf("history unavailable for schema %d", version)
		}
		var memo *templateCache
		if len(keys) > 1 {
			memo = &templateCache{isolated: true}
		}
		return visitSnapshots(ctx, conn, keys, memo, visit)
	})
}

func visitSnapshots(ctx context.Context, conn *sql.Conn, keys []historyKey, memo *templateCache, visit func(int, historyModel) error) error {
	for i, key := range keys {
		h, err := readSnapshot(ctx, conn, key, memo)
		if err != nil {
			return err
		}
		if err := visit(i, h); err != nil {
			return err
		}
	}
	return nil
}

func loadHistoryRun(ctx context.Context, conn *sql.Conn, key historyKey) (historyModel, error) {
	return readSnapshot(ctx, conn, key, nil)
}

// Bound each payload in its own SELECT. SQLite can determine the byte
// length from the stored column without first materializing a BLOB in
// the compound query. Both branches share limits and a single row cap.
const snapshotRecordsSQL = `
 SELECT 0,CASE WHEN typeof(kind)='text' AND length(CAST(kind AS BLOB))<=32 THEN kind END,
 CASE WHEN typeof(id)='text' AND length(CAST(id AS BLOB))<=?1 THEN id END,
 CASE WHEN octet_length(payload)<=?2 THEN payload END,
 CASE WHEN length(CAST(checksum AS BLOB))=32 THEN checksum END,0
 FROM history_fact WHERE project=?3 AND run=?4
 UNION ALL
 SELECT 1,CASE WHEN typeof(d.kind)='text' AND length(CAST(d.kind AS BLOB))<=32 THEN d.kind END,
 CASE WHEN typeof(d.id)='text' AND length(CAST(d.id AS BLOB))<=?1 THEN d.id END,
 CASE WHEN d.kind='` + compactDefinition + `' AND d.id=?6 THEN NULL
      WHEN octet_length(d.payload)<=?2 THEN d.payload END,NULL,octet_length(d.payload)
 FROM history_run_definition r LEFT JOIN history_definition d USING(project,kind,id)
 WHERE r.project=?3 AND r.run=?4 LIMIT ?5`

// Share a cache only within a single database transaction.
func readSnapshot(ctx context.Context, conn *sql.Conn, key historyKey, cache *templateCache) (historyModel, error) {
	header, err := readHistoryHeader(ctx, conn, key)
	if err != nil {
		return historyModel{}, err
	}
	h := historyModel{ProjectID: key.Project, CurrentScope: header.scope, Runs: map[string]historyRun{key.Run: header.run}}
	codecs := historyCodecs(&h)
	var catalog *historyCatalog
	var bindings *historyBindings
	codecs[catalogKind] = sharedHistoryCodec(key.Project, catalogKind, &catalog)
	codecs[bindingsKind] = sharedHistoryCodec(key.Project, bindingsKind, &bindings)
	var packed compactRead
	if header.records == 2 {
		packed.codecs(codecs, header.manifest, key.Project, cache)
	}
	var reuseID string
	if header.records == 2 && cache != nil && cache.isolated && cache.project == key.Project && cache.id == hex.EncodeToString(header.manifest) {
		reuseID = cache.id
	}
	rows, err := conn.QueryContext(ctx, snapshotRecordsSQL, historyMaxKey, historyMaxPayload, key.Project, key.Run, header.records+1, reuseID)
	if err != nil {
		return historyModel{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var kind, id string
		var shared bool
		// All codecs consume bytes before the next row. Retained templates
		// own decoded Go values, never the driver's buffer.
		var payload, checksum sql.RawBytes
		var stored int
		if err := rows.Scan(&shared, &kind, &id, &payload, &checksum, &stored); err != nil {
			return historyModel{}, err
		}
		header.records--
		header.bytes -= len(id)
		if shared && reuseID != "" && kind == compactDefinition && id == reuseID {
			if payload != nil || packed.loaded || stored != cache.size || stored <= 0 || header.records < 0 || stored > header.bytes {
				return historyModel{}, errCompact
			}
			header.bytes -= stored
			packed.use(cache)
			continue
		}
		if header.records < 0 || header.bytes < 0 || len(payload) == 0 {
			return historyModel{}, errHistoryLimit
		}
		codec, ok := codecs[kind]
		if !ok || shared != codec.shared {
			return historyModel{}, errors.New("unsupported history record")
		}
		if !shared && !bytes.Equal(checksum, historyChecksum(key, kind, id, payload)) {
			return historyModel{}, errors.New("history fact checksum mismatch")
		}
		if !shared {
			payload, err = decodeHistoryBlock(payload, header.bytes)
			if err != nil {
				return historyModel{}, err
			}
		}
		header.bytes -= len(payload)
		if header.bytes < 0 {
			return historyModel{}, errHistoryLimit
		}
		if err := codec.read(id, payload); err != nil {
			return historyModel{}, err
		}
	}
	if err := rows.Err(); err != nil {
		return historyModel{}, err
	}
	if header.records != 0 || header.bytes != 0 {
		return historyModel{}, errors.New("incomplete history snapshot")
	}
	if catalog != nil || bindings != nil {
		if err := catalog.restore(&h, bindings); err != nil {
			return historyModel{}, err
		}
		if snapshotRecords(h) > historyMaxRecords {
			return historyModel{}, errHistoryLimit
		}
	}
	if packed.loaded || packed.process != "" {
		if err := packed.restore(key, &h); err != nil {
			return historyModel{}, err
		}
		if err := validateCompactLinks(ctx, conn, key, h, &packed); err != nil {
			return historyModel{}, err
		}
		packed.remember(cache, key.Project)
		return h, nil
	}
	if err := validateSnapshot(key, h); err != nil {
		return historyModel{}, err
	}
	manifest, err := historyManifest(h, key)
	if err != nil || !bytes.Equal(manifest[:], header.manifest) {
		return historyModel{}, errors.New("history manifest mismatch")
	}
	return h, nil
}
