package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"

	execeval "orglang/go-engine/internal/pool/execeval/core"
)

type daoPgx struct{ log *slog.Logger }

func NewDaoPgx(log *slog.Logger) execeval.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

// for compilation purposes
func newRepo() execeval.Repo { return new(daoPgx) }

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec execeval.EvalRec) error {
	dto := DataFromEvalRec(rec)
	dto.EvalID = rec.EvalPtr.EvalID.String()
	rootPtrAttr := slog.Any("rootPtr", rec.EvalPtr.RootPtr)
	_, err := conn.Pgx.Exec(ctx, insertExecEval, dto.EvalID, dto.ExecID, dto.TermID, dto.LiabMode)
	if err != nil {
		dao.log.Error("query execution failed", rootPtrAttr)
		return err
	}
	vars := make([]execvar.VarRec, 0, len(rec.AssetVars)+1)
	vars = append(vars, rec.AssetVars...)
	vars = append(vars, rec.LiabVar)
	if err := dao.AddVars(ctx, conn, vars); err != nil {
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "addition succeed", slog.Any("dto", dto))
	return nil
}

func (dao *daoPgx) AddVars(ctx context.Context, conn tx.Conn, recs []execvar.VarRec) (err error) {
	batch := pgx.Batch{}
	for _, rec := range recs {
		dto := execvaradapter.DataFromVarRec(rec)
		batch.Queue(varInsertSQL(varTableName(rec)), dto.EvalID, dto.ExecID, dto.ExecRN, dto.CommID, dto.ChnlID, dto.ChnlPH, dto.ExprCK, dto.ChnlSide)
	}
	if batch.Len() == 0 {
		return nil
	}
	br := conn.Pgx.SendBatch(ctx, &batch)
	defer func() { err = errors.Join(err, br.Close()) }()
	for _, rec := range recs {
		if _, err = br.Exec(); err != nil {
			dao.log.Error("execution-variable insertion failed", slog.Any("rec", rec))
			return err
		}
	}
	dao.log.Log(ctx, lf.LevelTrace, "execution-variable insertion succeed")
	return nil
}

func varTableName(rec execvar.VarRec) string {
	switch rec.(type) {
	case execvar.StructRec:
		return poolStructVars
	case execvar.LinearRec:
		return poolLinearVars
	default:
		panic(execvar.ErrUnexpectedVarRecType(rec))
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
	poolStructVars  = "pool_struct_vars"
	poolLinearVars  = "pool_linear_vars"
	insertStructVar = `INSERT INTO pool_struct_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	insertLinearVar = `INSERT INTO pool_linear_vars (eval_id, exec_id, exec_rn, comm_id, chnl_id, chnl_ph, expr_ck, side) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
)

func (dao *daoPgx) GetSnapByEvalPtr(ctx context.Context, conn tx.Conn, ref execroot.EvalPtr) (execeval.EvalSnap2, error) {
	rootPtrAttr := slog.Any("rootPtr", ref)
	rows, err := conn.Pgx.Query(ctx, selectSnapByEvalPtr, ref.ExecID.String(), ref.EvalID.String())
	if err != nil {
		dao.log.Error("query execution failed", rootPtrAttr, slog.String("sql", selectSnapByEvalPtr))
		return execeval.EvalSnap2{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[EvalSnap2])
	if err != nil {
		dao.log.Error("rows scanning failed", rootPtrAttr, slog.Any("error", err))
		if errors.Is(err, pgx.ErrNoRows) {
			return execeval.EvalSnap2{}, fmt.Errorf("%w: %v", execeval.ErrExecutionMissing, ref)
		}
		return execeval.EvalSnap2{}, err
	}
	rec, err := DataToEvalSnap2(dto)
	if err != nil {
		dao.log.Error("model conversion failed", rootPtrAttr)
		return execeval.EvalSnap2{}, err
	}
	rec.EvalPtr.EvalID, err = identity.ConvertFromString(dto.EvalID)
	if err != nil {
		return execeval.EvalSnap2{}, err
	}
	dao.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("dto", dto))
	return rec, nil
}

func (dao *daoPgx) GetSnapMapByQNs(ctx context.Context, conn tx.Conn, termQNs []uniqsym.ADT) (_ map[uniqsym.ADT]execeval.EvalSnap1, err error) {
	dao.log.Log(ctx, lf.LevelTrace, "getting started", slog.Any("qns", termQNs))
	if len(termQNs) == 0 {
		return map[uniqsym.ADT]execeval.EvalSnap1{}, nil
	}
	batch := pgx.Batch{}
	for _, termQN := range termQNs {
		batch.Queue(selectSnapByQN, uniqsym.ConvertToString(termQN))
	}
	br := conn.Pgx.SendBatch(ctx, &batch)
	defer func() {
		err = errors.Join(err, br.Close())
	}()
	dtos := make(map[uniqsym.ADT]EvalSnap1, len(termQNs))
	for _, termQN := range termQNs {
		qnAttr := slog.Any("qn", termQN)
		rows, readErr := br.Query()
		if readErr != nil {
			dao.log.Error("query execution failed", qnAttr)
			return nil, readErr
		}
		var dto EvalSnap1
		scanErr := pgxscan.ScanOne(&dto, rows)
		if scanErr != nil {
			dao.log.Error("row scanning failed", qnAttr)
			return nil, scanErr
		}
		dtos[termQN] = dto
	}
	dao.log.Log(ctx, lf.LevelTrace, "getting succeed", slog.Any("dtos", dtos))
	return DataToSnapMap(dtos)
}

func (dao *daoPgx) ListEvalPtrsByTermID(ctx context.Context, conn tx.Conn, termID identity.ADT) ([]execroot.EvalPtr, error) {
	rows, err := conn.Pgx.Query(ctx, selectEvalPtrsByTermID, termID.String())
	if err != nil {
		dao.log.ErrorContext(ctx, "execution evaluation pointer query failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	defer rows.Close()

	dtos, err := pgx.CollectRows(rows, pgx.RowToStructByName[execEvalPtrRow])
	if err != nil {
		dao.log.ErrorContext(ctx, "execution evaluation pointer scan failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}

	evalPtrs := make([]execroot.EvalPtr, 0, len(dtos))
	for _, dto := range dtos {
		execID, convertErr := identity.ConvertFromString(dto.ExecID)
		if convertErr != nil {
			return nil, convertErr
		}
		evalID, convertErr := identity.ConvertFromString(dto.EvalID)
		if convertErr != nil {
			return nil, convertErr
		}
		evalPtrs = append(evalPtrs, execroot.EvalPtr{EvalID: evalID, RootPtr: execroot.RootPtr{ExecID: execID, ExecRN: seqnum.ADT(dto.ExecRN)}})
	}
	return evalPtrs, nil
}
