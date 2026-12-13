package adapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"

	"github.com/jackc/pgx/v5"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvaradapter "orglang/go-engine/internal/adt/execvar/adapter"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/lib/tx"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

type daoPgx struct{ log *slog.Logger }

func newRepo() execeval.Repo { return new(daoPgx) }

func NewDaoPgx(log *slog.Logger) execeval.Repo {
	name := slog.String("name", reflect.TypeFor[daoPgx]().Name())
	return &daoPgx{log: log.With(name)}
}

func (dao *daoPgx) AddRec(ctx context.Context, conn tx.Conn, rec execeval.EvalRec) error {
	dto := DataFromEvalRec(rec)
	dto.TermQN = uniqsym.ConvertToString(rec.TermQN)
	refAttr := slog.Any("ref", rec.RootRef)
	_, err := conn.Pgx.Exec(ctx, insertExecEval, dto.ExecID, dto.ExecRN, dto.LiabMode)
	if err != nil {
		dao.log.Error("query execution failed", refAttr)
		return err
	}
	if _, err := conn.Pgx.Exec(ctx, insertImplBind, dto.TermQN, dto.ExecID); err != nil {
		dao.log.Error("implementation binding insertion failed", refAttr, slog.String("sql", insertImplBind), slog.Any("error", err))
		return err
	}
	dao.log.Log(ctx, lf.LevelTrace, "insertion succeed", slog.Any("dto", dto))
	return nil
}

func (dao *daoPgx) GetSnapByRef(ctx context.Context, conn tx.Conn, ref execroot.RootRef) (execeval.EvalVarsSnapRec, error) {
	refAttr := slog.Any("ref", ref)
	rows, err := conn.Pgx.Query(ctx, selectSnapByRef, ref.ExecID.String(), int64(ref.ExecRN))
	if err != nil {
		dao.log.Error("query execution failed", refAttr)
		return execeval.EvalVarsSnapRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[EvalSnap])
	if err != nil {
		dao.log.Error("snapshot scanning failed", refAttr, slog.Any("error", err))
		if errors.Is(err, pgx.ErrNoRows) {
			return execeval.EvalVarsSnapRec{}, fmt.Errorf("%w: %v", execeval.ErrExecutionMissing, ref)
		}
		return execeval.EvalVarsSnapRec{}, err
	}
	linearVars, err := execvaradapter.DataToLinearRecs(dto.LinearVars)
	if err != nil {
		dao.log.Error("snapshot conversion failed", refAttr, slog.Any("error", err))
		return execeval.EvalVarsSnapRec{}, err
	}
	execID, err := identity.ConvertFromString(dto.ExecID)
	if err != nil {
		return execeval.EvalVarsSnapRec{}, err
	}
	return execeval.EvalVarsSnapRec{
		RootRef:    execroot.RootRef{ExecID: execID, ExecRN: seqnum.ADT(dto.ExecRN)},
		LinearVars: linearVars,
	}, nil
}

func (dao *daoPgx) ModifyRec(ctx context.Context, conn tx.Conn, mod execeval.EvalMod) (err error) {
	if len(mod.ExecRootRefs) == 0 {
		panic("empty locks")
	}
	dto, err := DataFromMod(mod)
	if err != nil {
		dao.log.Error("conversion failed")
		return err
	}
	varReq := pgx.Batch{}
	for _, variable := range dto.LinearVars {
		if !variable.ExecRN.Valid {
			return fmt.Errorf("execution variable revision missing for execution %q", variable.ExecID.String)
		}
		varReq.Queue(insertLinearVar, variable.ExecID, variable.ExecRN.Int64+1, variable.CommID, variable.ChnlID, variable.ChnlPH, variable.ExprCK, variable.ChnlSide)
	}
	if varReq.Len() > 0 {
		varRes := conn.Pgx.SendBatch(ctx, &varReq)
		defer func() { err = errors.Join(err, varRes.Close()) }()
		for _, variable := range dto.LinearVars {
			if _, err = varRes.Exec(); err != nil {
				dao.log.Error("execution-variable insertion failed", slog.Any("dto", variable))
				return err
			}
		}
	}
	execReq := pgx.Batch{}
	for _, dto := range dto.ExecRootRefs {
		args := pgx.NamedArgs{"exec_id": dto.ExecID, "exec_rn": dto.ExecRN}
		execReq.Queue(updateExec, args)
	}
	execRes := conn.Pgx.SendBatch(ctx, &execReq)
	defer func() { err = errors.Join(err, execRes.Close()) }()
	for _, dto := range dto.ExecRootRefs {
		ct, execErr := execRes.Exec()
		if execErr != nil {
			dao.log.Error("execution failed", slog.Any("dto", dto))
			return execErr
		}
		if ct.RowsAffected() == 0 {
			dao.log.Error("update failed", slog.Any("dto", dto))
			return errOptimisticUpdate(seqnum.ADT(dto.ExecRN))
		}
	}
	dao.log.Debug("update succeed")
	return nil
}

func (dao *daoPgx) ListRefsByTermID(ctx context.Context, conn tx.Conn, termID identity.ADT) ([]execroot.RootRef, error) {
	rows, err := conn.Pgx.Query(ctx, selectExecRootRefsByTermID, termID.String())
	if err != nil {
		dao.log.ErrorContext(ctx, "execution reference query failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	defer rows.Close()
	dtos, err := pgx.CollectRows(rows, pgx.RowToStructByName[execRootRefRow])
	if err != nil {
		dao.log.ErrorContext(ctx, "execution reference scan failed", slog.Any("term_id", termID), slog.Any("error", err))
		return nil, err
	}
	refs := make([]execroot.RootRef, 0, len(dtos))
	for _, dto := range dtos {
		execID, convertErr := identity.ConvertFromString(dto.ExecID)
		if convertErr != nil {
			return nil, convertErr
		}
		refs = append(refs, execroot.RootRef{ExecID: execID, ExecRN: seqnum.ADT(dto.ExecRN)})
	}
	return refs, nil
}

var _ execeval.Repo = (*daoPgx)(nil)

func errOptimisticUpdate(got seqnum.ADT) error {
	return fmt.Errorf("%w: got revision %v", execeval.ErrConcurrentModification, got)
}
