package adapter

import (
	"context"
	"database/sql"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/lib/tx"
)

func queryOne[T any](ctx context.Context, conn tx.Conn, query string, args ...any) (T, error) {
	var zero T

	rows, err := conn.Pgx.Query(ctx, query, args...)
	if err != nil {
		return zero, err
	}
	defer rows.Close()

	result, _, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[T])
	if err != nil {
		return zero, err
	}
	return result, nil
}

type decRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	SigCK  sql.NullInt64 `db:"sig_ck"`
}

type defRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}

type termRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	SigCK  sql.NullInt64 `db:"sig_ck"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}
