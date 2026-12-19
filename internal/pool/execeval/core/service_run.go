package core

import (
	"context"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	evalptr "orglang/go-engine/internal/adt/evalptr/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"

	descterm "orglang/go-engine/internal/pool/descterm/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
)

func (s *service) Run(ctx context.Context, spec EvalSpec) (_ EvalPtr, err error) {
	specAttr := slog.Any("spec", spec)
	s.log.Debug("creation started", specAttr)
	var termPtr descterm.TermPtr
	var termDec descterm.DecRec
	var liabExprCK contkey.ADT
	getErr1 := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		term, termErr := s.termRepo.GetTermByQN(txCtx, conn, spec.TermQN)
		if termErr != nil {
			return termErr
		}
		termPtr = term.TermPtr
		termDec, err = s.decRepo.GetDecByPtr(txCtx, conn, termPtr)
		if err != nil {
			return err
		}
		sig, sigErr := s.sigRepo.GetSigByCK(txCtx, conn, termDec.SigCK)
		if sigErr != nil {
			return sigErr
		}
		liabExprCK = sig.ContExpr.ExprCK
		return nil
	})
	if getErr1 != nil {
		s.log.Error("creation failed", specAttr)
		return EvalPtr{}, getErr1
	}
	assetQNs := make([]uniqsym.ADT, 0, len(spec.AssetVars))
	for _, assetVar := range spec.AssetVars {
		if assetVar.TermQN == spec.LiabVar.TermQN {
			continue
		}
		assetQNs = append(assetQNs, assetVar.TermQN)
	}
	var assetEvals map[uniqsym.ADT]EvalSnap1
	getErr2 := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		assetEvals, err = s.execEvalRepo.GetSnapMapByQNs(txCtx, conn, assetQNs)
		return err
	})
	if getErr2 != nil {
		s.log.Error("creation failed", specAttr)
		return EvalPtr{}, getErr2
	}
	newEval := EvalRec{EvalPtr: EvalPtr{EvalID: identity.New(), RootPtr: execroot.New()}, TermPtr: termPtr, LiabMode: execvar.StructMode}
	// Reserve the provider-side communication identity in its liability variable.
	// The Communication record itself is created when a client execution attaches.
	newCommID := identity.New()
	newLiabVar := execvar.StructRec{
		EvalID:   newEval.EvalPtr.EvalID,
		ExecPtr:  newEval.EvalPtr.RootPtr,
		CommID:   newCommID,
		ChnlID:   identity.New(),
		ChnlPH:   spec.LiabVar.ChnlPH,
		ChnlSide: execvar.LiabSide,
		ExprCK:   liabExprCK,
	}
	newAssetVars := make([]execvar.VarRec, 0, len(spec.AssetVars)+1)
	// Materialize a Communication row for each attached asset endpoint.
	// A self-reference uses the new liability endpoint, so both endpoints and
	// its Communication are created atomically with this execution.
	newConns := make([]execcomm.CommRec, 0, len(assetEvals)+1)
	for _, assetVar := range spec.AssetVars {
		var commID identity.ADT
		var chnlID identity.ADT
		var exprCK contkey.ADT
		var providerEvalPtr evalptr.Ptr
		assetExec, ok := assetEvals[assetVar.TermQN]
		if !ok && assetVar.TermQN == spec.LiabVar.TermQN {
			commID = newCommID
			chnlID = newLiabVar.ChnlID
			exprCK = newLiabVar.ExprCK
			providerEvalPtr = evalptr.Ptr{EvalID: newEval.EvalPtr.EvalID, RootPtr: newEval.EvalPtr.RootPtr}
		} else {
			commID = assetExec.LiabVar.GetCommID()
			providerEvalPtr = evalptr.Ptr{EvalID: assetExec.LiabVar.GetEvalID(), RootPtr: assetExec.ExecPtr}
			chnlID = assetExec.LiabVar.GetChnlID()
			exprCK = assetExec.LiabVar.GetExprCK()
		}
		if ok || assetVar.TermQN == spec.LiabVar.TermQN {
			newConns = append(newConns, execcomm.CommRec{
				CommID:          commID,
				ProviderEvalPtr: providerEvalPtr,
				ClientEvalPtr:   evalptr.Ptr{EvalID: newEval.EvalPtr.EvalID, RootPtr: newEval.EvalPtr.RootPtr},
				OffsetNr:        seqnum.Zero,
			})
		}
		newAssetVars = append(newAssetVars, execvar.StructRec{
			EvalID:   newEval.EvalPtr.EvalID,
			ExecPtr:  newEval.EvalPtr.RootPtr,
			CommID:   commID,
			ChnlID:   chnlID,
			ChnlPH:   assetVar.ChnlPH,
			ChnlSide: execvar.AssetSide,
			ExprCK:   exprCK,
		})
	}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		if err = s.execRootRepo.AddRec(txCtx, conn, execroot.RootRec{RootPtr: newEval.EvalPtr.RootPtr}); err != nil {
			return err
		}
		err = s.execEvalRepo.AddRec(txCtx, conn, newEval)
		if err != nil {
			return err
		}
		err = s.execVarRepo.AddRecs(txCtx, conn, append(newAssetVars, newLiabVar))
		if err != nil {
			return err
		}
		for _, newConn := range newConns {
			if err = s.commRepo.AddRec(txCtx, conn, newConn); err != nil {
				return err
			}
		}
		return nil
	})
	if transactErr != nil {
		s.log.Error("creation failed", specAttr)
		return EvalPtr{}, transactErr
	}
	s.log.Debug("creation succeed", slog.Any("ref", newEval.EvalPtr.RootPtr))
	return EvalPtr{EvalID: newEval.EvalPtr.EvalID, ExecID: newEval.EvalPtr.ExecID, ExecRN: newEval.EvalPtr.ExecRN}, nil
}
