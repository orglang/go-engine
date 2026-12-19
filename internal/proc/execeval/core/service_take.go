package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	polarity "orglang/go-engine/internal/adt/polarity/core"
	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

func (s *service) takeWith(
	ctx context.Context,
	procEnv TypeEnv,
	evalSnap EvalVarsSnap,
	expr descterm.ExprSpec,
) (takeResult, error) {
	var evalMod EvalMod
	var evalEff EvalEff
	var commMod execcomm.CommMod
	var err error
	execAttr := slog.Any("rootPtr", evalSnap.EvalPtr.RootPtr)
	evalMod.ExecPtrs = append(evalMod.ExecPtrs, evalSnap.EvalPtr.RootPtr)
	switch termExpr := expr.(type) {
	case descterm.ExprCloseSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.ContChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.ContChnlPH)
		}
		commAttr := slog.Any("commID", commChnl.CommID)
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
			s.log.Error("step taking failed", execAttr, commAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.CommID = commSnap.CommID
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку закрывателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:   evalSnap.EvalPtr.EvalID,
				CommID:   commSnap.CommID,
				ExecPtr:  evalSnap.EvalPtr.RootPtr,
				ChnlID:   commChnl.ChnlID,
				ContExpr: commact.CloseRec{ContChnlPH: termExpr.ContChnlPH},
			})
			s.log.Debug("taking half done", execAttr, commAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		observation, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		nextExprCK := contkey.One.Invert()
		switch exprRec := observation.ContExpr.(type) {
		case commact.WaitRec:
			// лишаем продолжения закрывателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// лишаем продолжения наблюдателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: observation.EvalPtr.EvalID, RootPtr: observation.EvalPtr.RootPtr},
				CommID:   observation.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if exprRec.ContExpr != nil {
				// шедулим продолжение наблюдателя
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  observation.EvalPtr.RootPtr,
					ProcExpr: exprRec.ContExpr,
				})
			}
			s.log.Debug("step taking succeed", execAttr, commAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(observation.ContExpr))
		}
	case descterm.ExprWaitSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.ContChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.ContChnlPH)
		}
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
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.CommID = commSnap.CommID
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку наблюдателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:   evalSnap.EvalPtr.EvalID,
				CommID:   commSnap.CommID,
				ExecPtr:  evalSnap.EvalPtr.RootPtr,
				ChnlID:   commChnl.ChnlID,
				ContExpr: commact.WaitRec(termExpr),
			})
			s.log.Debug("taking half done", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		closage, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		nextExprCK := contkey.One.Invert()
		switch exprRec := closage.ContExpr.(type) {
		case commact.CloseRec:
			// лишаем продолжения наблюдателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// лишаем продолжения закрывателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: closage.EvalPtr.EvalID, RootPtr: closage.EvalPtr.RootPtr},
				CommID:   closage.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.ContChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			if termExpr.ContExpr != nil {
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  evalSnap.EvalPtr.RootPtr,
					ProcExpr: termExpr.ContExpr,
				})
			}
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		case commact.FwdRec:
			// перенаправляем продолжение наблюдателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				ExecPtr:  evalSnap.EvalPtr.RootPtr,
				CommID:   commSnap.CommID,
				ChnlID:   exprRec.ContChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   commChnl.ExprCK,
			})
			evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
				ExecPtr:  evalSnap.EvalPtr.RootPtr,
				ProcExpr: termExpr,
			})
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(closage.ContExpr))
		}
	case descterm.ExprSendSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCfg(termExpr.CommChnlPH)
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, err
		}
		typeExpr, ok := procEnv.TypeExprs[commChnl.ExprCK]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, desctype.ErrMissingInEnv(commChnl.ExprCK)
		}
		nextExprCK := typeExpr.(desctype.ProdRec).Next()
		valChnl, ok := evalSnap.LinearVars[termExpr.ValChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.ValChnlPH)
		}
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
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		subscription := commSnap.NextAct()
		if subscription != nil {
			commMod.CommID = commSnap.CommID
			commMod.OffsetNr = option.Some(subscription.GetActNr())
		}
		if subscription == nil {
			// регистрируем подписку отправителя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: commact.SendRec{
					CommChnlPH: commChnl.ChnlPH,
					ValChnlID:  valChnl.ChnlID,
					ValExprCK:  valChnl.ExprCK,
				},
			})
			s.log.Debug("taking half done", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		receival, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		newChnlID := identity.New()
		// вяжем продолжение отправителя
		evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   newChnlID,
			ChnlPH:   commChnl.ChnlPH,
			ChnlSide: commChnl.ChnlSide,
			ExprCK:   nextExprCK,
		})
		// лишаем значения отправителя
		evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
			EvalPtr: commChnl.EvalPtr,
			CommID:   commChnl.CommID,
			ChnlID:   identity.New(),
			ChnlPH:   valChnl.ChnlPH,
			ChnlSide: valChnl.ChnlSide,
			ExprCK:   valChnl.ExprCK.Invert(),
		})
		switch exprRec := receival.ContExpr.(type) {
		case commact.RecvRec:
			// вяжем продолжение принимателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: receival.EvalPtr.EvalID, RootPtr: receival.EvalPtr.RootPtr},
				CommID:   receival.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   exprRec.CommChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// вяжем значение принимателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: receival.EvalPtr.EvalID, RootPtr: receival.EvalPtr.RootPtr},
				CommID:   valChnl.CommID,
				ChnlID:   valChnl.ChnlID,
				ChnlPH:   exprRec.NewChnlPH,
				ChnlSide: valChnl.ChnlSide,
				ExprCK:   valChnl.ExprCK,
			})
			if exprRec.ContExpr != nil {
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  receival.EvalPtr.RootPtr,
					ProcExpr: exprRec.ContExpr,
				})
			}
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(receival.ContExpr))
		}
	case descterm.ExprRecvSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		typeExpr, ok := procEnv.TypeExprs[commChnl.ExprCK]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, desctype.ErrMissingInEnv(commChnl.ExprCK)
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
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		publication := commSnap.NextAct()
		if publication != nil {
			commMod.CommID = commSnap.CommID
			commMod.OffsetNr = option.Some(publication.GetActNr())
		}
		if publication == nil {
			newChnlID := identity.New()
			// вяжем продолжение принимателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// регистрируем подписку принимателя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: commact.RecvRec{
					CommChnlPH: commChnl.ChnlPH,
					ContChnlID: newChnlID,
					NewChnlPH:  termExpr.NewChnlPH,
					ContExpr:   termExpr.ContExpr,
				},
			})
			s.log.Debug("taking half done", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		sending, ok := publication.(commact.PubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(publication))
		}
		switch valExpr := sending.ValExpr.(type) {
		case commact.SendRec:
			// вяжем продолжение принимателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   valExpr.ContChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// вяжем значение принимателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   valExpr.CommID,
				ChnlID:   valExpr.ValChnlID,
				ChnlPH:   termExpr.NewChnlPH,
				ChnlSide: execvar.AssetSide,
				ExprCK:   valExpr.ValExprCK,
			})
			if termExpr.ContExpr != nil {
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  evalSnap.EvalPtr.RootPtr,
					ProcExpr: termExpr.ContExpr,
				})
			}
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(sending.ValExpr))
		}
	case descterm.ExprDataSpec:
		dataExprCK, _, keyErr := commact.DataExprContentKey(termExpr.DataExpr)
		if keyErr != nil {
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, keyErr
		}
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCfg(termExpr.CommChnlPH)
			s.log.Error("step taking failed")
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, err
		}
		typeExpr, ok := procEnv.TypeExprs[commChnl.ExprCK]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, desctype.ErrMissingInEnv(commChnl.ExprCK)
		}
		nextExprCK := typeExpr.(desctype.SumRec).Next(termExpr.DataExpr)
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
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = commSnap.ProviderExecID
		commMod.ProviderExecRN = commSnap.ProviderExecRN
		subscription := commSnap.NextAct()
		if subscription == nil {
			newChnlID := identity.New()
			// вяжем продолжение решателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   newChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// регистрируем сообщение решателя
			commMod.Acts = append(commMod.Acts, commact.PubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commSnap.CommID,
				ExecPtr: evalSnap.EvalPtr.RootPtr,
				ChnlID:  commChnl.ChnlID,
				ValExpr: commact.DataRec{
					CommChnlPH: commChnl.ChnlPH,
					ContChnlID: newChnlID,
					DataExprCK: dataExprCK,
					DataExpr:   termExpr.DataExpr,
				},
			})
			s.log.Debug("taking half done", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		following, ok := subscription.(commact.SubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(subscription))
		}
		switch contExpr := following.ContExpr.(type) {
		case commact.CaseRec:
			// вяжем продолжение решателя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:   commChnl.CommID,
				ChnlID:   contExpr.ContChnlID,
				ChnlPH:   commChnl.ChnlPH,
				ChnlSide: commChnl.ChnlSide,
				ExprCK:   nextExprCK,
			})
			// вяжем продолжение последователя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: execroot.EvalPtr{EvalID: following.EvalPtr.EvalID, RootPtr: following.EvalPtr.RootPtr},
				CommID:  following.CommID,
				ChnlID:  contExpr.ContChnlID,
				ChnlPH:  contExpr.CommChnlPH,
				// TODO значение ChnlSide
				ExprCK: nextExprCK,
			})
			for _, match := range contExpr.MatchExprs {
				if match.PatExprCK == dataExprCK {
					evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{ExecPtr: following.EvalPtr.RootPtr, ProcExpr: match.ContExpr})
					break
				}
			}
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(following.ContExpr))
		}
	case descterm.ExprCaseSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCfg(termExpr.CommChnlPH)
			s.log.Error("step taking failed")
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, err
		}
		// получаем снепшот соединения
		var caseCommSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			caseCommSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = caseCommSnap.ProviderExecID
		commMod.ProviderExecRN = caseCommSnap.ProviderExecRN
		publication := caseCommSnap.NextAct()
		if publication != nil {
			commMod.CommID = caseCommSnap.CommID
			commMod.OffsetNr = option.Some(publication.GetActNr())
		}
		if publication == nil {
			matches := make([]commact.MatchRec, len(termExpr.MatchExprs))
			for i, match := range termExpr.MatchExprs {
				key, _, keyErr := commact.PatExprContentKey(match.PatExpr)
				if keyErr != nil {
					return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, keyErr
				}
				matches[i] = commact.MatchRec{PatExpr: match.PatExpr, PatExprCK: key, ContExpr: match.ContExpr}
			}
			newChnlID := identity.New()
			// регистрируем подписку последователя
			commMod.Acts = append(commMod.Acts, commact.SubRec{
				EvalID:  evalSnap.EvalPtr.EvalID,
				CommID:  commChnl.CommID,
				EvalPtr: commChnl.EvalPtr,
				ChnlID:  commChnl.ChnlID,
				ContExpr: commact.CaseRec{
					CommChnlPH: commChnl.ChnlPH,
					ContChnlID: newChnlID,
					MatchExprs: matches,
				},
			})
			s.log.Debug("taking half done", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		}
		decision, ok := publication.(commact.PubRec)
		if !ok {
			panic(commact.ErrActRecTypeUnexpected(publication))
		}
		switch valExpr := decision.ValExpr.(type) {
		case commact.DataRec:
			// вяжем продолжение последователя
			evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
				EvalPtr: commChnl.EvalPtr,
				CommID:  commChnl.CommID,
				ChnlID:  valExpr.ContChnlID,
				ChnlPH:  commChnl.ChnlPH,
				// TODO значение ChnlSide
				ExprCK: valExpr.DataExprCK,
			})
			for _, match := range termExpr.MatchExprs {
				matchCK, _, keyErr := commact.PatExprContentKey(match.PatExpr)
				if keyErr != nil {
					return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, keyErr
				}
				if matchCK == valExpr.DataExprCK {
					evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{ExecPtr: evalSnap.EvalPtr.RootPtr, ProcExpr: match.ContExpr})
					break
				}
			}
			s.log.Debug("step taking succeed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
		default:
			panic(commact.ErrRecTypeUnexpected(decision.ValExpr))
		}
	case descterm.ExprFwdSpec:
		commChnl, ok := evalSnap.LinearVars[termExpr.CommChnlPH]
		if !ok {
			s.log.Error("step taking failed")
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.CommChnlPH)
		}
		contChnl, ok := evalSnap.LinearVars[termExpr.ContChnlPH]
		if !ok {
			s.log.Error("step taking failed")
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, descterm.ErrMissingInCfg(termExpr.ContChnlPH)
		}
		typeExpr, ok := procEnv.TypeExprs[commChnl.ExprCK]
		if !ok {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, desctype.ErrMissingInEnv(commChnl.ExprCK)
		}
		// получаем снепшот соединения
		var fwdCommSnap execcomm.CommSnap
		getErr := s.transactor.ImplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			fwdCommSnap, err = s.commRepo.GetSnapByQry(txCtx, conn, execcomm.CommQry{
				CommID: commChnl.CommID,
				ChnlID: option.Some(commChnl.ChnlID),
			})
			return err
		})
		if getErr != nil {
			s.log.Error("step taking failed", execAttr)
			return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, getErr
		}
		commMod.ProviderExecID = fwdCommSnap.ProviderExecID
		commMod.ProviderExecRN = fwdCommSnap.ProviderExecRN
		act := fwdCommSnap.NextAct()
		if act != nil {
			commMod.CommID = fwdCommSnap.CommID
			commMod.OffsetNr = option.Some(act.GetActNr())
		}
		switch typeExpr.Pol() {
		case polarity.Pos:
			switch forwardable := act.(type) {
			case commact.SubRec:
				// перенаправляем подписчика
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: execroot.EvalPtr{EvalID: forwardable.EvalPtr.EvalID, RootPtr: forwardable.EvalPtr.RootPtr},
					CommID:  forwardable.CommID,
					ChnlID:  commChnl.ChnlID,
					ChnlPH:  forwardable.ContExpr.Via(),
					// TODO значение ChnlSide
					ExprCK: commChnl.ExprCK,
				})
				if forwardable.ContExpr != nil {
					evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
						ExecPtr:  forwardable.EvalPtr.RootPtr,
						ProcExpr: forwardable.ContExpr,
					})
				}
				s.log.Debug("step taking succeed", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			case commact.PubRec:
				// перенаправляем публикатора
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: execroot.EvalPtr{EvalID: forwardable.EvalPtr.EvalID, RootPtr: forwardable.EvalPtr.RootPtr},
					CommID:  forwardable.CommID,
					ChnlID:  contChnl.ChnlID,
					ChnlPH:  forwardable.ValExpr.Via(),
					// TODO значение ChnlSide
					ExprCK: contChnl.ExprCK,
				})
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  forwardable.EvalPtr.RootPtr,
					ProcExpr: forwardable.ValExpr,
				})
				s.log.Debug("step taking succeed", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			case nil:
				// лишаем значений схлопывающегося
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: commChnl.EvalPtr,
					CommID:   commChnl.CommID,
					ChnlID:   commChnl.ChnlID,
					ChnlPH:   termExpr.CommChnlPH,
					ChnlSide: commChnl.ChnlSide,
					ExprCK:   commChnl.ExprCK.Invert(),
				})
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: commChnl.EvalPtr,
					// TODO значение CommID
					ChnlID:   contChnl.ChnlID,
					ChnlPH:   termExpr.ContChnlPH,
					ChnlSide: contChnl.ChnlSide,
					ExprCK:   contChnl.ExprCK.Invert(),
				})
				// регистрируем сообщение схлопывающегося
				commMod.Acts = append(commMod.Acts, commact.PubRec{
					EvalID:  evalSnap.EvalPtr.EvalID,
					CommID:  fwdCommSnap.CommID,
					ExecPtr: evalSnap.EvalPtr.RootPtr,
					ChnlID:  commChnl.ChnlID,
					ValExpr: commact.FwdRec{
						ContChnlID: contChnl.ChnlID,
					},
				})
				s.log.Debug("taking half done", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			default:
				panic(commact.ErrActRecTypeUnexpected(act))
			}
		case polarity.Neg:
			switch forwardable := act.(type) {
			case commact.SubRec:
				// перенаправляем подписчика
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: execroot.EvalPtr{EvalID: forwardable.EvalPtr.EvalID, RootPtr: forwardable.EvalPtr.RootPtr},
					CommID:  forwardable.CommID,
					ChnlID:  contChnl.ChnlID,
					ChnlPH:  forwardable.ContExpr.Via(),
					// TODO значение ChnlSide
					ExprCK: contChnl.ExprCK,
				})
				if forwardable.ContExpr != nil {
					evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
						ExecPtr:  forwardable.EvalPtr.RootPtr,
						ProcExpr: forwardable.ContExpr,
					})
				}
				s.log.Debug("step taking succeed", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			case commact.PubRec:
				// перенаправляем публикатора
				evalMod.LinearVars = append(evalMod.LinearVars, execvar.LinearRec{
					EvalPtr: execroot.EvalPtr{EvalID: forwardable.EvalPtr.EvalID, RootPtr: forwardable.EvalPtr.RootPtr},
					CommID:  forwardable.CommID,
					ChnlID:  commChnl.ChnlID,
					ChnlPH:  forwardable.ValExpr.Via(),
					// TODO значение ChnlSide
					ExprCK: commChnl.ExprCK,
				})
				evalEff.Steps = append(evalEff.Steps, execstep.StepSpec{
					ExecPtr:  forwardable.EvalPtr.RootPtr,
					ProcExpr: forwardable.ValExpr, // TODO: несовпадение типов
				})
				s.log.Debug("step taking succeed", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			case nil:
				// регистрируем подписку схлопывающегося
				commMod.Acts = append(commMod.Acts, commact.SubRec{
					EvalID:  evalSnap.EvalPtr.EvalID,
					CommID:  fwdCommSnap.CommID,
					EvalPtr: commChnl.EvalPtr,
					ChnlID:  commChnl.ChnlID,
					ContExpr: commact.FwdRec{
						ContChnlID: contChnl.ChnlID,
					},
				})
				s.log.Debug("taking half done", execAttr)
				return takeResult{Mod: evalMod, Effects: evalEff, Communication: commMod}, nil
			default:
				panic(commact.ErrActRecTypeUnexpected(act))
			}
		default:
			panic(desctype.ErrPolarityUnexpected(typeExpr))
		}
	default:
		panic(fmt.Errorf("expr spec unexpected: %T", expr))
	}
}
