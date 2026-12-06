package entpgx

import (
	"context"
	"testing"
	"time"

	"orglang/go-engine/internal/pool/ent"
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

			_, err = conn.Exec(ctx, "CREATE TEMP TABLE pool_desc_types (type_id varchar UNIQUE, desc_id varchar NOT NULL, sig_ck bigint, expr_ck bigint) ON COMMIT PRESERVE ROWS")
			if err != nil {
				t.Fatalf("create temporary table: %v", err)
			}
			t.Cleanup(func() {
				_, dropErr := conn.Exec(cleanupCtx, "DROP TABLE IF EXISTS pool_desc_types")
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

			id := "entpgx-" + test.name
			entCtx := WithConn(ctx, tx)
			created, err := client.TypeDef.Create().
				SetID(id).
				SetDescID(id).
				SetExprCk(11).
				Save(entCtx)
			if err != nil {
				t.Fatalf("create entity through Ent: %v", err)
			}
			if created.ID != id {
				t.Fatalf("created ID = %q, want %q", created.ID, id)
			}

			loaded, err := client.TypeDef.Get(entCtx, id)
			if err != nil {
				t.Fatalf("read entity through Ent in callback transaction: %v", err)
			}
			if loaded.DescID != id || loaded.ExprCk != 11 {
				t.Fatalf("loaded entity = %#v, want desc_id=%q expr_ck=11", loaded, id)
			}

			var visibleID string
			err = tx.QueryRow(ctx, "SELECT type_id FROM pool_desc_types WHERE type_id = $1", id).Scan(&visibleID)
			if err != nil {
				t.Fatalf("read Ent insert through native pgx transaction: %v", err)
			}
			if visibleID != id {
				t.Fatalf("pgx read ID = %q, want %q", visibleID, id)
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
			err = conn.QueryRow(ctx, "SELECT count(*) FROM pool_desc_types WHERE type_id = $1", id).Scan(&count)
			if err != nil {
				t.Fatalf("count rows after transaction: %v", err)
			}
			if count != test.wantRow {
				t.Fatalf("row count after %s = %d, want %d", test.name, count, test.wantRow)
			}
		})
	}
}
