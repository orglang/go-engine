package adapter

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	"orglang/go-engine/internal/proc/ent"
	termexprent "orglang/go-engine/internal/proc/ent/termexpr"
	termdef "orglang/go-engine/internal/proc/termdef/core"
)

func (dao *daoEnt) InsertSpec(ctx context.Context, conn tx.Conn, spec termdef.ExprSpec) error {
	rec, err := termdef.ConvertSpecToRec(spec)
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
		builders = append(builders, dao.client.TermExpr.Create().
			SetID(state.ExprCK).
			SetSupExprCk(state.SupExprCK).
			SetKind(state.K).
			SetSpec(jsontext.Value(raw)))
	}

	txCtx := entpgx.WithConn(ctx, conn.Pgx)
	err = dao.client.TermExpr.CreateBulk(builders...).
		OnConflictColumns(termexprent.FieldID).
		DoNothing().
		Exec(txCtx)
	if err != nil {
		dao.log.Error("process term Definition insertion failed", slog.Any("error", err))
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "term Definition insertion succeeded", slog.Int("states", len(dto.States)))
	return nil
}

func (dao *daoEnt) SelectSpecByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termdef.ExprSpec, error) {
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
		return nil, fmt.Errorf("process term Definition %d does not exist", key)
	}
	rec, err := dataToExprRec(ExprData{ExprCK: int64(key), States: states})
	if err != nil {
		return nil, err
	}
	return termdef.ConvertRecToSpec(rec), nil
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
