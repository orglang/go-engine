package db

import (
	"context"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/lib/tx"
)

func QueryOne[T any](ctx context.Context, conn tx.Conn, query string, args ...any) (T, error) {
	var zero T

	rows, err := conn.Pgx.Query(ctx, query, args...)
	if err != nil {
		return zero, err
	}
	defer rows.Close()

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[T])
}
