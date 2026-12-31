package project

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"time"
	"unicode/utf8"
)

// A sealed group has no future assignments. Store its immutable shape once
// and address the per-attempt observations by position in process order.
const compactMin = 8
const compactFact = "group-v1"
const compactDefinition = "template-v1"

type groupTemplate struct {
	Members           []string
	Requirements      versions[requirementVersion]
	Criteria          versions[criterionVersion]
	Profiles          versions[historyProfile]
	Mappings          versions[historyMapping]
	Contexts          versions[historyContext]
	Selection, Checks []historyCheck
	ContextIDs        []string
}

type groupAttempts struct {
	Revision       string
	Duration       time.Duration
	ExitCode       int
	UIDs, Outcomes []string
}

var errCompact = errors.New("inconsistent compact history group")

// Return false only before writing anything, when the normal graph encoding
// is needed for an unusually large template.
func writeCompact(ctx context.Context, conn *sql.Conn, key historyKey, h historyModel, launch historyProcess, results []VerificationResult, facts []capturedEvidence) (bool, error) {
	if len(results) != len(facts) || len(facts) != len(launch.Checks) || len(facts) == 0 {
		return false, errCompact
	}
	if err := validateSnapshot(key, h); err != nil {
		return false, err
	}
	scope := h.Scopes[key.Run]
	run := h.Runs[key.Run]
	if snapshotRecords(h) > historyMaxRecords {
		return false, errHistoryLimit
	}
	t := groupTemplate{scope.Members, h.Requirements, h.Criteria, h.Profiles, h.Mappings, h.Contexts, run.Selection, launch.Checks, make([]string, len(facts))}
	a := groupAttempts{scope.Revision, launch.Duration, launch.ExitCode, make([]string, len(facts)), make([]string, len(facts))}
	links := make([]compactLink, 0, len(facts))
	ids := make(map[string]int64, len(facts))
	for i, f := range facts {
		if err := historyKeys(f.uid); err != nil {
			return false, err
		}
		if ids[f.uid] != 0 || results[i].ID <= 0 {
			return false, errCompact
		}
		ids[f.uid] = results[i].ID
		a.UIDs[i] = f.uid
		if e, ok := h.Evidence[f.uid]; ok {
			t.ContextIDs[i] = e.ContextVersion
			a.Outcomes[i] = h.Results[e.ResultID].Outcome
			links = append(links, compactLink{id: results[i].ID, result: ids[e.ResultID]})
		}
	}
	template, err := encodeGroupTemplate(t)
	if errors.Is(err, errHistoryLimit) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	payload, err := json.Marshal(a)
	if err != nil {
		return false, err
	}
	if len(template) > historyMaxPayload || len(payload) > historyMaxPayload {
		return false, nil
	}
	block, err := encodeHistoryBlock(payload)
	if err != nil {
		return false, err
	}
	run.Selection = nil
	raw, err := json.Marshal(run)
	if err != nil {
		return false, err
	}
	digest := sha256.Sum256(template)
	id := hex.EncodeToString(digest[:])
	process := facts[0].uid
	size := len(raw) + len(id) + len(template) + len(process) + len(payload)
	checksum := historyChecksum(key, "header", string(digest[:]), raw)
	if err := historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_run VALUES(?,?,?,?,?,?,2,?)", key.Project, key.Run, key.Run, raw, checksum, digest[:], size)); err != nil {
		return false, err
	}
	// Compare in SQLite. Avoid writing (and journaling) the large shared
	// template on every run, and never accept a corrupted existing definition.
	var same bool
	err = conn.QueryRowContext(ctx, "SELECT payload=? FROM history_definition WHERE project=? AND kind=? AND id=?", template, key.Project, compactDefinition, id).Scan(&same)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_definition VALUES(?,?,?,?)", key.Project, compactDefinition, id, template)); err != nil {
			return false, err
		}
	case err != nil:
		return false, err
	case !same:
		return false, errCompact
	}
	if err := historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_run_definition VALUES(?,?,?,?)", key.Project, key.Run, compactDefinition, id)); err != nil {
		return false, err
	}
	if err := historyWriteOne(conn.ExecContext(ctx, "INSERT INTO history_fact VALUES(?,?,?,?,?,?)", key.Project, key.Run, compactFact, process, block, historyChecksum(key, compactFact, process, block))); err != nil {
		return false, err
	}
	return true, storeCompactLinks(ctx, conn, key, results[0].ID, links)
}

// A sequential reader retains just the last decoded template, never a run.
// Verify bytes before reuse within an isolated read. Values are strings
// or structs containing strings. The caller owns its maps and slices.
type templateCache struct {
	isolated    bool
	size        int
	project, id string
	value       groupTemplate
	positions   []int
	links       []linkShape
}

func (t groupTemplate) clone() groupTemplate {
	t.Members = slices.Clone(t.Members)
	t.Requirements = maps.Clone(t.Requirements)
	t.Criteria = maps.Clone(t.Criteria)
	t.Profiles = maps.Clone(t.Profiles)
	t.Mappings = maps.Clone(t.Mappings)
	t.Contexts = maps.Clone(t.Contexts)
	t.Selection = slices.Clone(t.Selection)
	t.Checks = slices.Clone(t.Checks)
	t.ContextIDs = slices.Clone(t.ContextIDs)
	return t
}

type compactRead struct {
	size       int
	template   groupTemplate
	attempts   groupAttempts
	process    string
	loaded     bool
	templateID string
	positions  []int
	links      []linkShape
}

func (c *compactRead) use(cache *templateCache) {
	c.loaded = true
	c.templateID = cache.id
	c.template = cache.value.clone()
	c.positions = cache.positions
	c.links = cache.links
}

func (c *compactRead) codecs(codecs map[string]historyCodec, manifest []byte, project string, cache *templateCache) {
	codecs[compactDefinition] = historyCodec{shared: true, read: func(id string, b []byte) error {
		sum := sha256.Sum256(b)
		if c.loaded || !bytes.Equal(sum[:], manifest) || id != hex.EncodeToString(sum[:]) {
			return errCompact
		}
		c.loaded = true
		c.templateID = id
		c.size = len(b)
		if cache != nil && cache.project == project && cache.id == id {
			c.use(cache)
			return nil
		}
		return json.Unmarshal(b, &c.template)
	}}
	codecs[compactFact] = historyCodec{read: func(id string, b []byte) error {
		if id == "" || c.process != "" {
			return errCompact
		}
		c.process = id
		return json.Unmarshal(b, &c.attempts)
	}}
}

// Only remember a template after the complete snapshot and links passed.
// Selection and all definitions are covered by the project-scoped digest
// checked on every read. No run-specific facts enter this cache.
func (c *compactRead) remember(cache *templateCache, project string) {
	if cache == nil || c.positions != nil {
		return
	}
	// A validated single process owns every check exactly once. Repeated
	// selectors share the first observation, or are all unobserved.
	first := make(map[string]int, len(c.template.Checks))
	positions := make([]int, len(c.template.Checks))
	for i, check := range c.template.Checks {
		pos, ok := first[check.CaseID]
		if !ok {
			pos = i
			first[check.CaseID] = i
		}
		positions[i] = pos
	}
	// Prepare one batch of immutable attribution fields. Missing cases
	// have no SQL link. Result positions index the full attempt arrays.
	links := make([]linkShape, 0, len(positions))
	for i, check := range c.template.Checks {
		contextID := c.template.ContextIDs[i]
		if contextID == "" {
			continue
		}
		criterion := c.template.Criteria[check.CriterionVersion]
		mapping := c.template.Mappings[check.MappingVersion]
		links = append(links, linkShape{index: i, result: positions[i], selector: check.CaseID,
			requirement: criterion.RequirementID, criterion: criterion.CriterionID,
			profile: c.template.Profiles[mapping.ProfileVersion].Name, hashes: c.template.Contexts[contextID]})
	}
	*cache = templateCache{links: links, isolated: cache.isolated, size: c.size, project: project, id: c.templateID, value: c.template.clone(), positions: positions}
}

func (c *compactRead) restore(key historyKey, h *historyModel) error {
	t, a := c.template, c.attempts
	n := len(t.Checks)
	run := h.Runs[key.Run]
	if !c.loaded || n < compactMin || n > historyMaxRecords || len(t.Selection) != n || len(a.UIDs) != n || len(a.Outcomes) != n || len(t.ContextIDs) != n || a.UIDs[0] != c.process || run.Scope != key.Run || h.CurrentScope != key.Run || run.Partial || len(run.Selection) != 0 {
		return errCompact
	}
	run.Selection = t.Selection
	h.Runs[key.Run] = run
	h.Scopes = map[string]historyScope{key.Run: {Revision: a.Revision, Members: t.Members}}
	h.Criteria, h.Requirements, h.Profiles, h.Mappings, h.Contexts = t.Criteria, t.Requirements, t.Profiles, t.Mappings, t.Contexts
	h.Processes = map[string]historyProcess{c.process: {RunID: key.Run, Duration: a.Duration, ExitCode: a.ExitCode, Checks: t.Checks}}
	h.Results = make(map[string]caseObservation, n)
	h.Evidence = make(map[string]evidenceLink, n)
	seen := make(map[string]bool, n)
	var observed map[string]string
	if c.positions == nil {
		observed = make(map[string]string, n)
	} else if a.Revision == "" || !utf8.ValidString(a.Revision) || !run.validTiming() || a.Duration < 0 {
		return errCompact
	}
	for i, check := range t.Checks {
		uid := a.UIDs[i]
		if historyKeys(uid) != nil || seen[uid] {
			return errCompact
		}
		seen[uid] = true
		if a.Outcomes[i] == "" {
			if t.ContextIDs[i] != "" {
				return errCompact
			}
			continue
		}
		var result string
		if c.positions != nil {
			// A validated template has a nonempty context exactly where
			// there was an observation. Neither presence nor ownership
			// can change without changing its digest.
			if t.ContextIDs[i] == "" || !validHistoryOutcome(a.Outcomes[i]) {
				return errCompact
			}
			result = a.UIDs[c.positions[i]]
		} else {
			result = observed[check.CaseID]
			if result == "" {
				result = uid
				observed[check.CaseID] = uid
			}
		}
		if result == uid {
			h.Results[uid] = caseObservation{ProcessID: c.process, CaseID: check.CaseID, Outcome: a.Outcomes[i]}
		} else if h.Results[result].Outcome != a.Outcomes[i] {
			return errCompact
		}
		h.Evidence[uid] = evidenceLink{ResultID: result, CriterionVersion: check.CriterionVersion, MappingVersion: check.MappingVersion, ContextVersion: t.ContextIDs[i]}
	}
	if snapshotRecords(*h) > historyMaxRecords {
		return errHistoryLimit
	}
	if c.positions == nil {
		return validateSnapshot(key, *h)
	}
	return nil
}

// Incremental captures cannot seal their observations up front. Share the
// immutable catalog across runs, but continue storing new contexts per group.
const catalogKind = "catalog-v1"
const bindingsKind = "bindings-v1"

type historyCatalog struct {
	Requirements versions[requirementVersion]
	Criteria     versions[criterionVersion]
}
type historyBindings struct {
	Profiles versions[historyProfile]
	Mappings versions[historyMapping]
}

func catalogCodecs(h historyModel) (map[string]historyCodec, error) {
	codecs := historyCodecs(&h)
	if len(h.Criteria) < compactMin {
		return codecs, nil
	}
	// Selecting a different test must not duplicate the active scope.
	for kind, value := range map[string]any{
		catalogKind:  historyCatalog{h.Requirements, h.Criteria},
		bindingsKind: historyBindings{h.Profiles, h.Mappings},
	} {
		data, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		if len(data) > historyMaxPayload {
			return historyCodecs(&h), nil
		}
		id := objectID(h.ProjectID, kind, 1, data)
		codecs[kind] = historyCodec{shared: true, write: func(emit func(string, any) error) error {
			return emit(id, json.RawMessage(data))
		}}
	}
	for _, kind := range []string{"requirement", "criterion", "profile", "mapping"} {
		delete(codecs, kind)
	}
	return codecs, nil
}

func sharedHistoryCodec[T any](project, kind string, target **T) historyCodec {
	return historyCodec{shared: true, read: func(id string, b []byte) error {
		if *target != nil || objectID(project, kind, 1, b) != id {
			return errCompact
		}
		*target = new(T)
		return json.Unmarshal(b, *target)
	}}
}

func (c *historyCatalog) restore(h *historyModel, bindings *historyBindings) error {
	if c == nil || bindings == nil || len(c.Criteria) < compactMin || h.Requirements != nil || h.Criteria != nil || h.Profiles != nil || h.Mappings != nil {
		return errCompact
	}
	h.Requirements, h.Criteria, h.Profiles, h.Mappings = c.Requirements, c.Criteria, bindings.Profiles, bindings.Mappings
	return nil
}

func catalogRecords(h historyModel) int {
	return len(h.Criteria) + len(h.Requirements) + len(h.Profiles) + len(h.Mappings)
}

func snapshotRecords(h historyModel) int {
	return catalogRecords(h) + len(h.Contexts) + len(h.Results) + len(h.Evidence) + len(h.Scopes) + len(h.Processes) + len(h.Reviews)
}
