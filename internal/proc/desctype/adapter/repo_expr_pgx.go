package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func (r *repoPgx) AddExpr(ctx context.Context, conn tx.Conn, spec desctype.ExprSpec) error {
	rec, err := desctype.ConvertSpecToRec(spec)
	if err != nil {
		return err
	}
	dto := dataFromExprRec(rec)
	batch := &pgx.Batch{}
	for _, state := range dto.States {
		payload, err := json.Marshal(state.Spec)
		if err != nil {
			return err
		}
		batch.Queue(insertTypeExprState, state.ExprCK, state.SupExprCK, int16(state.K), string(payload))
	}
	results := conn.Pgx.SendBatch(ctx, batch)
	var batchErr error
	for range dto.States {
		if _, err := results.Exec(); err != nil {
			batchErr = errors.Join(batchErr, err)
			break
		}
	}
	return errors.Join(batchErr, results.Close())
}

func (r *repoPgx) GetExprByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (desctype.ExprSpec, error) {
	rows, err := conn.Pgx.Query(ctx, selectTypeExprTree, int64(key))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	states, err := pgx.CollectRows(rows, pgx.RowToStructByName[ExprStateRow])
	if err != nil {
		return nil, err
	}
	if len(states) == 0 {
		return nil, fmt.Errorf("type Definition expression %d does not exist", key)
	}
	rec, err := dataToExprRec(ExprRec{ExprCK: int64(key), States: states})
	if err != nil {
		return nil, err
	}
	return desctype.ConvertRecToSpec(rec), nil
}

var _ desctype.ExprRepo = (*repoPgx)(nil)
