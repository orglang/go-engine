package core

import (
	"context"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/symbol"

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
	var structExprs map[symbol.ADT]typedef.ExprRec
	var linearExprs map[symbol.ADT]typedef.ExprRec
	getErr2 := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		structExprs, err = s.typeDefRepo.GetTypeMap(txCtx, conn, ExtractExprCKs(evalSnap.StructVars))
		if err != nil {
			return err
		}
		linearExprs, err = s.typeDefRepo.GetTypeMap(txCtx, conn, ExtractExprCKs(evalSnap.LinearVars))
		return err
	})
	if getErr2 != nil {
		return EvalSnap3{}, getErr2
	}
	return EvalSnap3{
		RootRef:     evalSnap.RootRef,
		StructVars:  execvar.ConvertRecsToRecMap(evalSnap.StructVars),
		StructExprs: structExprs,
		LinearVars:  execvar.ConvertRecsToRecMap(evalSnap.LinearVars),
		LinearExprs: linearExprs,
	}, nil
}
