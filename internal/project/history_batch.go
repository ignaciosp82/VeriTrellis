package project

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

const (
	historyBatchRows  = 128
	historyBatchBytes = 1 << 20
)

// A batch only groups unconditional inserts within the caller's transaction.
// Each row has up to six variables, keeping statements below 999 parameters.
type historyInsertBatch struct {
	table, tuple       string
	args               []any
	rows, payloadBytes int
}

func (b *historyInsertBatch) add(ctx context.Context, conn *sql.Conn, size int, args ...any) error {
	if b.rows == historyBatchRows || b.payloadBytes+size > historyBatchBytes {
		if err := b.flush(ctx, conn); err != nil {
			return err
		}
	}
	b.args = append(b.args, args...)
	b.rows++
	b.payloadBytes += size
	return nil
}

func (b *historyInsertBatch) flush(ctx context.Context, conn *sql.Conn) error {
	if b.rows == 0 {
		return nil
	}
	statement := "INSERT INTO " + b.table + " VALUES" + strings.Repeat(b.tuple+",", b.rows-1) + b.tuple
	result, err := conn.ExecContext(ctx, statement, b.args...)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != int64(b.rows) {
		return errors.New("incomplete history batch")
	}
	clear(b.args)
	b.args = b.args[:0]
	b.rows, b.payloadBytes = 0, 0
	return nil
}
