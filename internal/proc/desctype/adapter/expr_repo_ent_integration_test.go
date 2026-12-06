package adapter

import (
	"context"
	"errors"
	"log/slog"
	"reflect"
	"testing"
	"time"

	dbadapter "orglang/go-engine/internal/lib/db/adapter"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	"orglang/go-engine/internal/proc/ent"
	"orglang/go-engine/internal/testutil/pgxtest"
)

func TestIntegrationProcTypeExprRepoAddExprIsIdempotent(t *testing.T) {
	pool := pgxtest.NewPostgresPool(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire PostgreSQL connection: %v", err)
	}
	_, err = conn.Exec(ctx, `CREATE TEMP TABLE proc_type_exprs (expr_ck bigint UNIQUE,sup_expr_ck bigint,kind smallint,spec jsonb);`)
	if err != nil {
		conn.Release()
		t.Fatalf("create temporary integration schema: %v", err)
	}
	conn.Release()
	client := ent.NewClient(ent.Driver(entpgx.New()))
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Ent client: %v", err)
		}
	})
	repo := NewRepoEnt(client, slog.Default())
	transactor := dbadapter.NewTransactorPgx(pool)
	want := desctype.TensorSpec{Val: desctype.OneSpec{}, Cont: desctype.OneSpec{}}
	wantRec, err := desctype.ConvertSpecToRec(want)
	if err != nil {
		t.Fatal(err)
	}
	key := wantRec.Key()
	for range 2 {
		err := transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error { return repo.AddExpr(txCtx, conn, want) })
		if err != nil {
			t.Fatalf("AddExpr() error = %v, want nil on repeated insert", err)
		}
	}
	err = transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		got, err := repo.GetExprByCK(txCtx, conn, key)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GetExprByCK() = %#v, want %#v", got, want)
		}
		rows, err := conn.Pgx.Query(txCtx, "SELECT count(*) FROM proc_type_exprs")
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			if err := rows.Err(); err != nil {
				return err
			}
			return errors.New("count query returned no rows")
		}
		var count int
		if err := rows.Scan(&count); err != nil {
			return err
		}
		if count != 2 {
			t.Errorf("stored state count = %d, want 2 after duplicate insert", count)
		}
		rows.Close()
		return rows.Err()
	})
	if err != nil {
		t.Fatalf("verify persisted type expression: %v", err)
	}
}
