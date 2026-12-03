package adapter

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/lib/tx"
)

type Table uint8

const (
	ProcTable Table = iota + 1
	PoolTable
)

type State struct {
	ExprCK    int64
	SupExprCK int64
	Kind      int16
	Spec      []byte
}

func selectTreeQuery(table Table) (string, error) {
	switch table {
	case ProcTable:
		return `
WITH RECURSIVE expr_tree AS (
    SELECT top.*
    FROM proc_term_exprs AS top
    WHERE top.expr_ck = $1
    UNION
    SELECT sub.*
    FROM proc_term_exprs AS sub
    JOIN expr_tree AS sup ON sub.sup_expr_ck = sup.expr_ck
)
SELECT expr_ck, sup_expr_ck, kind, spec
FROM expr_tree
`, nil
	case PoolTable:
		return `
WITH RECURSIVE expr_tree AS (
    SELECT top.*
    FROM pool_term_exprs AS top
    WHERE top.expr_ck = $1
    UNION
    SELECT sub.*
    FROM pool_term_exprs AS sub
    JOIN expr_tree AS sup ON sub.sup_expr_ck = sup.expr_ck
)
SELECT expr_ck, sup_expr_ck, kind, spec
FROM expr_tree
`, nil
	default:
		return "", fmt.Errorf("unknown term expression table %d", table)
	}
}

func SelectTree(ctx context.Context, conn tx.Conn, table Table, key int64) ([]State, error) {
	query, err := selectTreeQuery(table)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Pgx.Query(ctx, query, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (State, error) {
		var state State
		err := row.Scan(&state.ExprCK, &state.SupExprCK, &state.Kind, &state.Spec)
		return state, err
	})
}
