package adapter

import (
	"context"
	"errors"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"

	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	adtexecvar "orglang/go-engine/internal/adt/execvar/core"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

type varDaoPgx struct {
	log *slog.Logger
}

func NewVarDaoPgx(log *slog.Logger) execeval.VarRepo {
	name := slog.String("name", reflect.TypeFor[varDaoPgx]().Name())
	return &varDaoPgx{log.With(name)}
}

// for compilation purposes
func newVarRepo() execeval.VarRepo {
	return new(varDaoPgx)
}

func (dao *varDaoPgx) AddRecs(ctx context.Context, conn tx.Conn, recs []adtexecvar.VarRec) (err error) {
	batch := pgx.Batch{}
	for _, rec := range recs {
		dto := execvaradapter.DataFromVarRec(rec)
		batch.Queue(varInsertSQL(varTableName(rec)), dto.EvalID, dto.ExecID, dto.ExecRN, dto.CommID, dto.ChnlID, dto.ChnlPH, dto.ExprCK, dto.ChnlSide)
	}
	br := conn.Pgx.SendBatch(ctx, &batch)
	defer func() {
		err = errors.Join(err, br.Close())
	}()
	for _, rec := range recs {
		_, readErr := br.Exec()
		if readErr != nil {
			dao.log.Error("query execution failed", slog.Any("rec", rec))
			return readErr
		}
	}
	dao.log.Log(ctx, lf.LevelTrace, "insertion succeed")
	return nil
}

func varTableName(rec adtexecvar.VarRec) string {
	switch rec.(type) {
	case adtexecvar.StructRec:
		return poolStructVars
	case adtexecvar.LinearRec:
		return poolLinearVars
	default:
		panic(adtexecvar.ErrUnexpectedVarRecType(rec))
	}
}

func varInsertSQL(table string) string {
	switch table {
	case poolStructVars:
		return insertStructVar
	case poolLinearVars:
		return insertLinearVar
	default:
		panic("unexpected execution-variable table")
	}
}

const (
	poolStructVars = "pool_struct_vars"
	poolLinearVars = "pool_linear_vars"

	insertStructVar = `INSERT INTO pool_struct_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	insertLinearVar = `INSERT INTO pool_linear_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
)
