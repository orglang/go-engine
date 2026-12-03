package adapter

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	procent "orglang/go-engine/internal/proc/ent"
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

func TestGetRecsReturnsQueryError(t *testing.T) {
	queryErr := errors.New("query failed")
	repo := &repoEnt{client: procent.NewClient(procent.Driver(entpgx.New()))}
	conn := tx.Conn{Pgx: queryErrorPgx{queryErr: queryErr}}
	_, err := repo.GetDecsByIDs(context.Background(), conn, []identity.ADT{identity.New()})
	if !errors.Is(err, queryErr) {
		t.Fatalf("GetRecs() error = %v, want %v", err, queryErr)
	}
}
