package entpgx

import (
	"context"
	"testing"
	"time"

	"orglang/go-engine/internal/pool/ent"
	"orglang/go-engine/internal/pool/ent/schema"
	"orglang/go-engine/internal/testutil/pgxtest"
)

func TestIntegrationEntPGXUsesCallbackTransaction(t *testing.T) {
	pool := pgxtest.NewPostgresPool(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cleanupCtx := context.WithoutCancel(ctx)

	for _, test := range []struct {
		name    string
		commit  bool
		wantRow int
	}{
		{name: "rollback", commit: false, wantRow: 0},
		{name: "commit", commit: true, wantRow: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			conn, err := pool.Acquire(ctx)
			if err != nil {
				t.Fatalf("acquire PostgreSQL connection: %v", err)
			}
			t.Cleanup(conn.Release)

			_, err = conn.Exec(ctx, "CREATE TEMP TABLE pool_type_exprs (expr_ck bigint UNIQUE, sup_expr_ck bigint NOT NULL, kind smallint NOT NULL, spec jsonb) ON COMMIT PRESERVE ROWS")
			if err != nil {
				t.Fatalf("create temporary table: %v", err)
			}
			t.Cleanup(func() {
				_, dropErr := conn.Exec(cleanupCtx, "DROP TABLE IF EXISTS pool_type_exprs")
				if dropErr != nil {
					t.Errorf("drop temporary table: %v", dropErr)
				}
			})

			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatalf("begin transaction: %v", err)
			}
			defer func() {
				_ = tx.Rollback(cleanupCtx)
			}()

			client := ent.NewClient(ent.Driver(New()))
			t.Cleanup(func() {
				if err := client.Close(); err != nil {
					t.Errorf("close Ent client: %v", err)
				}
			})

			const id int64 = 11
			entCtx := WithConn(ctx, tx)
			created, err := client.TypeExpr.Create().
				SetID(id).
				SetSupExprCk(7).
				SetKind(1).
				SetSpec(schema.ExprSpec{Link: "callback-transaction"}).
				Save(entCtx)
			if err != nil {
				t.Fatalf("create entity through Ent: %v", err)
			}
			if created.ID != id {
				t.Fatalf("created ID = %d, want %d", created.ID, id)
			}

			loaded, err := client.TypeExpr.Get(entCtx, id)
			if err != nil {
				t.Fatalf("read entity through Ent in callback transaction: %v", err)
			}
			if loaded.SupExprCk != 7 || loaded.Kind != 1 || loaded.Spec.Link != "callback-transaction" {
				t.Fatalf("loaded entity = %#v, want sup_expr_ck=7 kind=1 spec.link=callback-transaction", loaded)
			}

			var visibleID int64
			err = tx.QueryRow(ctx, "SELECT expr_ck FROM pool_type_exprs WHERE expr_ck = $1", id).Scan(&visibleID)
			if err != nil {
				t.Fatalf("read Ent insert through native pgx transaction: %v", err)
			}
			if visibleID != id {
				t.Fatalf("pgx read ID = %d, want %d", visibleID, id)
			}

			if test.commit {
				if err := tx.Commit(ctx); err != nil {
					t.Fatalf("commit transaction: %v", err)
				}
			} else {
				if err := tx.Rollback(ctx); err != nil {
					t.Fatalf("rollback transaction: %v", err)
				}
			}

			var count int
			err = conn.QueryRow(ctx, "SELECT count(*) FROM pool_type_exprs WHERE expr_ck = $1", id).Scan(&count)
			if err != nil {
				t.Fatalf("count rows after transaction: %v", err)
			}
			if count != test.wantRow {
				t.Fatalf("row count after %s = %d, want %d", test.name, count, test.wantRow)
			}
		})
	}
}
