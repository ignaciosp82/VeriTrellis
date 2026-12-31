package project

import (
	"context"
	"fmt"
)

type historyCapabilities uint32

const (
	snapshotReads historyCapabilities = 1 << iota
	atomicPublication
	projectIsolation
	authenticatedTransport
	authorizedWrites
	signedManifests
	rollbackDetection
	authorizedReads
)

type historyKey struct{ Project, Run string }

// A snapshot is detached and contains exactly one invocation and its facts.
// Implementations must scope the lookup before resolving any references.
type historyReader interface {
	capabilities() historyCapabilities
	readRun(context.Context, historyKey) (historyModel, error)
}

// publishRun must commit all facts or none. Exact replay succeeds and
// conflicting reuse fails. The backend must enforce permissions at commit.
type historyPublisher interface {
	historyReader
	publishRun(context.Context, historyKey, historyModel) error
}

// An optional transport transfers missing immutable objects independently of
// the transaction that makes a complete run visible.
type historySync interface {
	transferMissing(context.Context, string, []string) error
}

func requireHistory(ctx context.Context, p historyReader, required historyCapabilities) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	const known = snapshotReads | atomicPublication | projectIsolation | authenticatedTransport | authorizedWrites | signedManifests | rollbackDetection | authorizedReads
	required |= snapshotReads | projectIsolation
	if required&^known != 0 || p.capabilities()&required != required {
		return fmt.Errorf("unsupported history guarantees")
	}
	return nil
}

func validateSnapshot(key historyKey, h historyModel) error {
	if _, ok := h.Runs[key.Run]; !ok || key.Project != h.ProjectID || len(h.Runs) != 1 {
		return fmt.Errorf("history snapshot identity mismatch")
	}
	return h.validate()
}

func queryHistory(ctx context.Context, p historyReader, key historyKey, required historyCapabilities) (historyModel, error) {
	if key.Project == "" || key.Run == "" {
		return historyModel{}, fmt.Errorf("missing history key")
	}
	if err := requireHistory(ctx, p, required); err != nil {
		return historyModel{}, err
	}
	h, err := p.readRun(ctx, key)
	if err != nil {
		return historyModel{}, err
	}
	if err := validateSnapshot(key, h); err != nil {
		return historyModel{}, err
	}
	return h, nil
}

func publishHistory(ctx context.Context, p historyReader, key historyKey, h historyModel, required historyCapabilities) error {
	writer, ok := p.(historyPublisher)
	if !ok {
		return fmt.Errorf("read-only history provider")
	}
	if err := requireHistory(ctx, p, required|atomicPublication); err != nil {
		return err
	}
	if err := validateSnapshot(key, h); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return writer.publishRun(ctx, key, h)
}
