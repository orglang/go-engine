package core

import (
	"context"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
)

func (s *service) retrieveSnap(ctx context.Context, ref execroot.RootPtr) (_ EvalSnap3, err error) {
	var evalSnap EvalSnap2
	err = s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		evalSnap, err = s.execEvalRepo.GetSnapByRootPtr(txCtx, conn, ref)
		return err
	})
	if err != nil {
		return EvalSnap3{}, err
	}
	structExprs := make(map[symbol.ADT]desctype.ExprRec, len(evalSnap.StructVars))
	linearExprs := make(map[symbol.ADT]desctype.ExprRec, len(evalSnap.LinearVars))
	err = s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		for _, v := range evalSnap.StructVars {
			spec, e := s.exprRepo.GetExprByCK(txCtx, conn, v.ExprCK)
			if e != nil {
				return e
			}
			rec, e := desctype.ConvertSpecToRec(spec)
			if e != nil {
				return e
			}
			structExprs[v.ChnlPH] = rec
		}
		for _, v := range evalSnap.LinearVars {
			spec, e := s.exprRepo.GetExprByCK(txCtx, conn, v.ExprCK)
			if e != nil {
				return e
			}
			rec, e := desctype.ConvertSpecToRec(spec)
			if e != nil {
				return e
			}
			linearExprs[v.ChnlPH] = rec
		}
		return nil
	})
	if err != nil {
		return EvalSnap3{}, err
	}
	return EvalSnap3{EvalID: evalSnap.EvalID, RootPtr: evalSnap.RootPtr, StructVars: execvar.ConvertRecsToRecMap(evalSnap.StructVars), StructExprs: structExprs, LinearVars: execvar.ConvertRecsToRecMap(evalSnap.LinearVars), LinearExprs: linearExprs}, nil
}
