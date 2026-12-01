package core

import (
	"context"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"

	execvar "orglang/go-engine/internal/pool/execvar/core"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

func (s *service) retrieveSnap(ctx context.Context, ref execroot.RootRef) (_ EvalSnap3, err error) {
	var evalSnap EvalSnap2
	getErr1 := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		evalSnap, err = s.execEvalRepo.GetSnapByRef(txCtx, conn, ref)
		return err
	})
	if getErr1 != nil {
		return EvalSnap3{}, getErr1
	}

	structExprCKs, err := ExtractExprCKs(evalSnap.StructVars)
	if err != nil {
		return EvalSnap3{}, err
	}
	linearExprCKs, err := ExtractExprCKs(evalSnap.LinearVars)
	if err != nil {
		return EvalSnap3{}, err
	}

	var structExprs map[symbol.ADT]typedef.ExprRec
	var linearExprs map[symbol.ADT]typedef.ExprRec
	getErr2 := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		structExprs, err = s.typeDefRepo.GetTypeMap(txCtx, conn, structExprCKs)
		if err != nil {
			return err
		}
		linearExprs, err = s.typeDefRepo.GetTypeMap(txCtx, conn, linearExprCKs)
		return err
	})
	if getErr2 != nil {
		return EvalSnap3{}, getErr2
	}

	structVars, err := execvar.ConvertRecsToRecMap(evalSnap.StructVars)
	if err != nil {
		return EvalSnap3{}, err
	}
	linearVars, err := execvar.ConvertRecsToRecMap(evalSnap.LinearVars)
	if err != nil {
		return EvalSnap3{}, err
	}

	return EvalSnap3{
		RootRef:     evalSnap.RootRef,
		StructVars:  structVars,
		StructExprs: structExprs,
		LinearVars:  linearVars,
		LinearExprs: linearExprs,
	}, nil
}
