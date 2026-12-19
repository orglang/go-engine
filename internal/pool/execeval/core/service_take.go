package core

import (
	"context"
	"log/slog"
	"slices"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"

	commact "orglang/go-engine/internal/pool/commact/core"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
	procterm "orglang/go-engine/internal/proc/descterm/core"
)

func (s *service) Take(ctx context.Context, spec execstep.StepSpec) (err error) {
	rootPtrAttr := slog.Any("ref", spec.ExecPtr)
	s.log.Debug("step taking started", rootPtrAttr, slog.Any("expr", spec.PoolExpr))
	evalSnap, retErr := s.retrieveSnap(ctx, execroot.EvalPtr{EvalID: spec.EvalID, RootPtr: spec.ExecPtr})
	if retErr != nil {
		s.log.Error("step taking failed", rootPtrAttr)
		return retErr
	}
	evalMod, evalEff, commMod, takeErr := s.takeStep(ctx, evalSnap, spec.PoolExpr)
	if takeErr == nil {
		for i := range evalMod.Vars {
			if evalMod.Vars[i].GetRootPtr().ExecID == evalSnap.EvalPtr.ExecID {
				switch variable := evalMod.Vars[i].(type) {
				case execvar.StructRec:
					variable.EvalPtr.EvalID = evalSnap.EvalPtr.EvalID
					evalMod.Vars[i] = variable
				case execvar.LinearRec:
					variable.EvalPtr.EvalID = evalSnap.EvalPtr.EvalID
					evalMod.Vars[i] = variable
				default:
					continue
				}
			}
		}
	}
	if takeErr != nil {
		s.log.Error("step taking failed", rootPtrAttr)
		return takeErr
	}
	// Every changed execution root is guarded by its observed root revision.
	// Communication changes always include the provider execution root, regardless of
	// which endpoint initiated the step.
	execPtrs := map[string]execroot.RootPtr{}
	if commMod.ProviderExecID.IsEmpty() {
		// Non-communication steps still mutate the active Execution root.
		execPtrs[evalSnap.EvalPtr.ExecID.String()] = execroot.RootPtr{ExecID: evalSnap.EvalPtr.ExecID, ExecRN: evalSnap.EvalPtr.ExecRN}
	} else {
		// A communication step always mutates the provider execution root. The
		// initiating client root is added only if its own variables change.
		providerRootPtr := execroot.RootPtr{
			ExecID: commMod.ProviderExecID,
			ExecRN: commMod.ProviderExecRN,
		}
		execPtrs[providerRootPtr.ExecID.String()] = providerRootPtr
	}
	for _, variable := range evalMod.Vars {
		ref := variable.GetRootPtr()
		// The Act's RootPtr records the revision that produced the Act. For
		// provider-side writes, use the live provider revision captured with
		// the Communication snapshot instead of that historical Act revision.
		if !commMod.ProviderExecID.IsEmpty() && ref.ExecID == commMod.ProviderExecID {
			continue
		}
		if !ref.ExecID.IsEmpty() {
			execPtrs[ref.ExecID.String()] = ref
		}
	}
	execKeys := make([]string, 0, len(execPtrs))
	for key := range execPtrs {
		execKeys = append(execKeys, key)
	}
	slices.Sort(execKeys)

	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		// CAS all affected aggregate roots before writing any child state.
		for _, key := range execKeys {
			if touchErr := s.execRootRepo.TouchRec(txCtx, conn, execPtrs[key]); touchErr != nil {
				return touchErr
			}
		}
		if err = s.commRepo.ModifyRec(txCtx, conn, commMod); err != nil {
			return err
		}
		return s.execVarRepo.AddRecs(txCtx, conn, evalMod.Vars)
	})
	if transactErr != nil {
		s.log.Error("step taking failed", rootPtrAttr)
		return transactErr
	}
	for _, step := range evalEff.Steps {
		sendErr := s.execEvalBroker.SendSpec(step)
		if sendErr != nil {
			s.log.Error("step taking failed", rootPtrAttr)
			return sendErr
		}
	}
	return nil
}

func (s *service) takeStep(
	ctx context.Context,
	evalSnap EvalSnap3,
	expr ExprSpec,
) (
	evalMod EvalMod,
	evalEff EvalEff,
	commMod execcomm.CommMod,
	err error,
) {
	execAttr := slog.Any("rootPtr", evalSnap.EvalPtr.RootPtr)
	switch termExpr := expr.(type) {
	case AcceptSpec:
		commChnl, ok := evalSnap.StructVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.StructExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот соединения
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку доступодателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: AcceptRec{
					ContChnlPH: commChnl.ChnlPH,
					ContExpr:   termExpr.ContExpr,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		acquisition, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение доступодателя
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		if termExpr.ContExpr != nil {
			// шедулим продолжение доступодателя
			evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
				EvalPtr: execroot.EvalPtr{EvalID: evalSnap.EvalPtr.EvalID, RootPtr: evalSnap.EvalPtr.RootPtr},
				PoolExpr: termExpr.ContExpr,
			})
		}
		switch exprRec := acquisition.ContExpr.(type) {
		case AcquireRec:
			// сдвигаем офсет коммуникации
			// вяжем продолжение доступополучателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: acquisition.EvalPtr.EvalID, RootPtr: acquisition.EvalPtr.RootPtr},
				CommID:   acquisition.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if exprRec.ContExpr != nil {
				// шедулим продолжение доступополучателя
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					EvalPtr: execroot.EvalPtr{EvalID: acquisition.EvalPtr.EvalID, RootPtr: acquisition.EvalPtr.RootPtr},
					PoolExpr: exprRec.ContExpr,
				})
			}
		default:
			panic(ErrUnexpectedExprRecType(acquisition.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	case AcquireSpec:
		commChnl, ok := evalSnap.StructVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.StructExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот коммуникации
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку доступополучателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: AcquireRec{
					ContChnlPH: commChnl.ChnlPH,
					ContExpr:   termExpr.ContExpr,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		acception, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение доступополучателя
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		if termExpr.ContExpr != nil {
			// шедулим продолжение доступополучателя
			evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
				EvalPtr: execroot.EvalPtr{EvalID: evalSnap.EvalPtr.EvalID, RootPtr: evalSnap.EvalPtr.RootPtr},
				PoolExpr: termExpr.ContExpr,
			})
		}
		switch exprRec := acception.ContExpr.(type) {
		case AcceptRec:
			// сдвигаем офсет коммуникации
			// вяжем продолжение доступодателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: acception.EvalPtr.EvalID, RootPtr: acception.EvalPtr.RootPtr},
				CommID:   acception.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if exprRec.ContExpr != nil {
				// шедулим продолжение доступодателя
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					EvalPtr: execroot.EvalPtr{EvalID: acception.EvalPtr.EvalID, RootPtr: acception.EvalPtr.RootPtr},
					PoolExpr: exprRec.ContExpr,
				})
			}
		default:
			panic(ErrUnexpectedExprRecType(acception.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	case ApplySpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.LinearExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот коммуникации
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку соискателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: ApplyRec{
					ContChnlPH: commChnl.ChnlPH,
					ProcTermQN: termExpr.ProcTermQN,
					ContExpr:   termExpr.ContExpr,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		hiring, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение соискателя
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		if termExpr.ContExpr != nil {
			// шедулим продолжение соискателя
			evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
				EvalPtr: execroot.EvalPtr{EvalID: evalSnap.EvalPtr.EvalID, RootPtr: evalSnap.EvalPtr.RootPtr},
				PoolExpr: termExpr.ContExpr,
			})
		}
		switch exprRec := hiring.ContExpr.(type) {
		case HireRec:
			// вяжем продолжение нанимателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: hiring.EvalPtr.EvalID, RootPtr: hiring.EvalPtr.RootPtr},
				CommID:   hiring.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if exprRec.ContExpr != nil {
				// шедулим продолжение нанимателя
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					EvalPtr: execroot.EvalPtr{EvalID: hiring.EvalPtr.EvalID, RootPtr: hiring.EvalPtr.RootPtr},
					PoolExpr: exprRec.ContExpr,
				})
			}
		default:
			panic(ErrUnexpectedExprRecType(hiring.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	case HireSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.LinearExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот коммуникации
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку нанимателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: HireRec{
					ContChnlPH: commChnl.ChnlPH,
					ProcTermQN: termExpr.ProcTermQN,
					ContExpr:   termExpr.ContExpr,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		application, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение нанимателя
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		if termExpr.ContExpr != nil {
			// шедулим продолжение нанимателя
			evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
				EvalPtr: execroot.EvalPtr{EvalID: evalSnap.EvalPtr.EvalID, RootPtr: evalSnap.EvalPtr.RootPtr},
				PoolExpr: termExpr.ContExpr,
			})
		}
		switch exprRec := application.ContExpr.(type) {
		case ApplyRec:
			// вяжем продолжение соискателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: application.EvalPtr.EvalID, RootPtr: application.EvalPtr.RootPtr},
				CommID:   application.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if exprRec.ContExpr != nil {
				// запускаем продолжение соискателя
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					EvalPtr: execroot.EvalPtr{EvalID: application.EvalPtr.EvalID, RootPtr: application.EvalPtr.RootPtr},
					PoolExpr: exprRec.ContExpr,
				})
			}
		default:
			panic(ErrUnexpectedExprRecType(application.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	case ReleaseSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.LinearExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот коммуникации
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку доступовозвращателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: ReleaseRec{
					ContChnlPH: commChnl.ChnlPH,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		detaching, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение доступовозвращателя
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		switch exprRec := detaching.ContExpr.(type) {
		case DetachRec:
			// вяжем продолжение доступопринимателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: detaching.EvalPtr.EvalID, RootPtr: detaching.EvalPtr.RootPtr},
				CommID:   detaching.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
		default:
			panic(ErrUnexpectedExprRecType(detaching.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	case DetachSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		// вычисляем следующее состояние
		typeExpr, ok := evalSnap.LinearExprs[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, procterm.ErrMissingInCtx(termExpr.CommChnlPH)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		// получаем снепшот коммуникации
		var commSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			commSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return evalMod, evalEff, commMod, getErr
		}
		commMod.CommID = commSnap.CommID
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		commAttr := slog.Any("commID", commSnap.CommID)
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку доступопринимателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: DetachRec{
					ContChnlPH: commChnl.ChnlPH,
				},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return evalMod, evalEff, commMod, nil
		}
		releasing, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		switch exprRec := releasing.ContExpr.(type) {
		case ReleaseRec:
			// вяжем продолжение доступовозвращателя
			evalMod.Vars = append(evalMod.Vars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: releasing.EvalPtr.EvalID, RootPtr: releasing.EvalPtr.RootPtr},
				CommID:   releasing.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
		default:
			panic(ErrUnexpectedExprRecType(releasing.ContExpr))
		}
		s.log.Debug("step taking succeed", execAttr, commAttr)
		return evalMod, evalEff, commMod, nil
	default:
		panic(ErrUnexpectedExprSpecType(expr))
	}
}
