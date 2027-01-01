package project

import (
	"crypto/sha256"
	"errors"
	"time"
)

type historyKeyState uint8

const (
	keyActive historyKeyState = iota + 1
	keyRetired
	keyRevoked
)

type historyKeyEvent struct {
	state historyKeyState
	at    time.Time
}

type historyFingerprint [sha256.Size]byte

// The trusted provider supplies a consistent snapshot, independent of the
// signer. Receipts record first publication, never a later replay.
type historyTiming struct {
	asOf     time.Time
	events   map[historyFingerprint][]historyKeyEvent
	receipts map[[sha256.Size]byte]time.Time
}

// Called only after verification, so the signature has a fixed 64-byte width.
// Include it to prevent transferring an old receipt to a re-signed manifest.
func (e historyEnvelope) receiptID() [sha256.Size]byte {
	h := sha256.New()
	h.Write(e.Signature)
	h.Write(e.Manifest)
	var id [sha256.Size]byte
	h.Sum(id[:0])
	return id
}

var errHistoryQuarantined = errors.New("shared history quarantined")

// Evaluate without modifying the audit record. Activation is inclusive,
// retirement exclusive, and revocation invalidates even earlier publications.
func (t historyTiming) check(key historyFingerprint, e *historyEnvelope) error {
	events := t.events[key]
	if t.asOf.IsZero() || len(events) == 0 || len(events) > 3 {
		return errHistoryQuarantined
	}
	var previous historyKeyEvent
	for _, event := range events {
		if event.at.IsZero() || event.at.After(t.asOf) || !event.at.After(previous.at) {
			return errHistoryQuarantined
		}
		switch event.state {
		case keyActive:
			if previous.state != 0 {
				return errHistoryQuarantined
			}
		case keyRetired:
			if previous.state != keyActive {
				return errHistoryQuarantined
			}
		case keyRevoked:
			return errHistoryQuarantined
		default:
			return errHistoryQuarantined
		}
		previous = event
	}
	published := t.receipts[e.receiptID()]
	if published.IsZero() || published.Before(events[0].at) || published.After(t.asOf) ||
		(previous.state == keyRetired && !published.Before(previous.at)) {
		return errHistoryQuarantined
	}
	return nil
}
