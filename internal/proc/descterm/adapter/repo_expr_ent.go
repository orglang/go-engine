package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	termexprent "orglang/go-engine/internal/proc/ent/termexpr"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func (r *repoEnt) AddExpr(ctx context.Context, conn tx.Conn, spec descterm.ExprSpec) error {
	rec, err := descterm.ConvertSpecToRec(spec)
	if err != nil { return err }
	dto, err := dataFromExprRec(rec)
	if err != nil { return err }
	batch := pgx.Batch{}
	for _, state := range dto.States {
		raw, err := json.Marshal(state.Spec)
		if err != nil { return err }
		batch.Queue(insertTermExprState, state.ExprCK, state.SupExprCK, state.K, raw)
	}
	if batch.Len() == 0 { return nil }
	br := conn.Pgx.SendBatch(ctx, &batch)
	var execErr error
	for range dto.States {
		if _, err := br.Exec(); err != nil {
			execErr = errors.Join(execErr, err)
			break
		}
	}
	execErr = errors.Join(execErr, br.Close())
	if execErr != nil {
		r.log.Error("proc term Definition insertion failed", slog.Any("error", execErr))
		return execErr
	}
	r.log.Log(ctx, lf.LevelTrace, "term Definition insertion succeeded", slog.Int("states", len(dto.States)))
	return nil
}

func (r *repoEnt) GetExprByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (descterm.ExprSpec, error) {
	rows, err := conn.Pgx.Query(ctx, selectTermExprTree, int64(key))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states, err := pgx.CollectRows(rows, pgx.RowToStructByName[ExprState])
	if err != nil {
		return nil, err
	}
	if len(states) == 0 {
		return nil, fmt.Errorf("proc term Definition %d does not exist", key)
	}
	rec, err := dataToExprRec(ExprData{ExprCK: int64(key), States: states})
	if err != nil {
		return nil, err
	}
	return descterm.ConvertRecToSpec(rec), nil
}

const selectTermExprTree = `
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
`

var _ descterm.ExprRepo = (*repoEnt)(nil)
