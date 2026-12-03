package adapter

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	termexprent "orglang/go-engine/internal/proc/ent/termexpr"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	"orglang/go-engine/internal/proc/ent"
)

func (r *repoEnt) AddExpr(ctx context.Context, conn tx.Conn, spec descterm.ExprSpec) error {
	rec, err := descterm.ConvertSpecToRec(spec)
	if err != nil {
		return err
	}
	dto, err := dataFromExprRec(rec)
	if err != nil {
		return err
	}
	builders := make([]*ent.TermExprCreate, 0, len(dto.States))
	for _, state := range dto.States {
		raw, err := json.Marshal(state.Spec)
		if err != nil {
			return err
		}
		builders = append(builders, r.client.TermExpr.Create().SetID(state.ExprCK).SetSupExprCk(state.SupExprCK).SetKind(state.K).SetSpec(jsontext.Value(raw)))
	}
	err = r.client.TermExpr.CreateBulk(builders...).OnConflictColumns(termexprent.FieldID).DoNothing().Exec(entpgx.WithConn(ctx, conn.Pgx))
	if err != nil {
		r.log.Error("proc term Definition insertion failed", slog.Any("error", err))
		return err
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
