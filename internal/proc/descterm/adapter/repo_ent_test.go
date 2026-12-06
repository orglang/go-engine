package adapter

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type queryErrorPgx struct{ queryErr error }

func (p queryErrorPgx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	panic("unexpected Exec")
}
func (p queryErrorPgx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, p.queryErr
}
func (p queryErrorPgx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults {
	panic("unexpected SendBatch")
}

func TestGetTermByRefReturnsQueryError(t *testing.T) {
	queryErr := errors.New("query failed")
	repo := NewRepoPgx(slog.Default())
	conn := tx.Conn{Pgx: queryErrorPgx{queryErr: queryErr}}
	_, err := repo.GetTermByRef(context.Background(), conn, descterm.TermRef{TermID: identity.New()})
	if !errors.Is(err, queryErr) {
		t.Fatalf("GetTermByRef() error = %v, want %v", err, queryErr)
	}
}
