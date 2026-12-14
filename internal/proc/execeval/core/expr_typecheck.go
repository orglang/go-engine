package core

import (
	"fmt"

	execvar "orglang/go-engine/internal/adt/execvar/core"
	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func (s *service) checkType(
	procEnv TypeEnv,
	procCtx desctype.Context,
	evalSnap EvalVarsSnap,
	exprSpec descterm.ExprSpec,
) error {
	chnlBR, ok := evalSnap.LinearVars[exprSpec.Via()]
	if !ok {
		panic("no comm chnl in proc snap")
	}
	if chnlBR.ChnlSide == execvar.LiabSide {
		return s.checkProvider(procEnv, procCtx, evalSnap, exprSpec)
	}
	return s.checkClient(procEnv, procCtx, evalSnap, exprSpec)
}

func (s *service) checkProvider(
	procEnv TypeEnv,
	procCtx desctype.Context,
	procCfg EvalVarsSnap,
	es descterm.ExprSpec,
) error {
	switch exprSpec := es.(type) {
	case descterm.ExprCloseSpec:
		// check ctx
		if len(procCtx.Assets) > 0 {
			err := fmt.Errorf("context mismatch: want 0 items, got %v items", len(procCtx.Assets))
			s.log.Error("checking failed")
			return err
		}
		// check via
		gotVia, ok := procCtx.Liabs[exprSpec.ContChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.ContChnlPH)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(gotVia, desctype.OneRec{})
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		// no cont to check
		delete(procCtx.Liabs, exprSpec.ContChnlPH)
		return nil
	case descterm.ExprWaitSpec:
		err := commact.ErrExprTypeMismatch(es, descterm.ExprCloseSpec{})
		s.log.Error("checking failed")
		return err
	case descterm.ExprSendSpec:
		// check via
		gotVia, ok := procCtx.Liabs[exprSpec.CommChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.TensorRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check value
		gotVal, ok := procCtx.Assets[exprSpec.ValChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.ValChnlPH)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(gotVal, wantVia.Val)
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		// no cont to check
		procCtx.Liabs[exprSpec.CommChnlPH] = wantVia.Cont
		delete(procCtx.Assets, exprSpec.ValChnlPH)
		return nil
	case descterm.ExprRecvSpec:
		// check via
		gotVia, ok := procCtx.Liabs[exprSpec.CommChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.LolliRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check value
		gotVal, ok := procCtx.Assets[exprSpec.NewChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.NewChnlPH)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(gotVal, wantVia.Val)
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		// check cont
		procCtx.Liabs[exprSpec.CommChnlPH] = wantVia.Cont
		procCtx.Assets[exprSpec.NewChnlPH] = wantVia.Val
		return s.checkType(procEnv, procCtx, procCfg, exprSpec.ContExpr)
	case descterm.ExprDataSpec:
		// check via
		gotVia, ok := procCtx.Liabs[exprSpec.CommChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.PlusRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check label
		var continuation desctype.ExprRec
		for _, match := range wantVia.Matches {
			if string(match.PatExpr) == string(exprSpec.DataExpr) {
				continuation = match.ContExpr
				break
			}
		}
		if continuation == nil {
			labels := make([]string, len(wantVia.Matches))
			for i, match := range wantVia.Matches {
				labels[i] = string(match.PatExpr)
			}
			err := fmt.Errorf("label mismatch: want %v, got %v", labels, exprSpec.DataExpr)
			s.log.Error("checking failed")
			return err
		}
		// no cont to check
		procCtx.Liabs[exprSpec.CommChnlPH] = continuation
		return nil
	case descterm.ExprCaseSpec:
		// check via
		gotVia, ok := procCtx.Liabs[exprSpec.CommChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.WithRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check conts
		if len(exprSpec.MatchExprs) != len(wantVia.Matches) {
			err := fmt.Errorf("state mismatch: want %v matches, got %v conts", len(wantVia.Matches), len(exprSpec.MatchExprs))
			s.log.Error("checking failed")
			return err
		}
		for i, match := range exprSpec.MatchExprs {
			if i >= len(wantVia.Matches) || match.PatExpr != wantVia.Matches[i].PatExpr {
				err := fmt.Errorf("match mismatch at index %d", i)
				s.log.Error("checking failed")
				return err
			}
			procCtx.Liabs[exprSpec.CommChnlPH] = wantVia.Matches[i].ContExpr
			err := s.checkType(procEnv, procCtx, procCfg, match.ContExpr)
			if err != nil {
				s.log.Error("checking failed")
				return err
			}
		}
		return nil
	case descterm.ExprFwdSpec:
		if len(procCtx.Assets) != 1 {
			err := fmt.Errorf("context mismatch: want 1 item, got %v items", len(procCtx.Assets))
			s.log.Error("checking failed")
			return err
		}
		viaSt, ok := procCtx.Liabs[exprSpec.CommChnlPH]
		if !ok {
			err := desctype.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		fwdSt, ok := procCtx.Assets[exprSpec.ContChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.ContChnlPH)
			s.log.Error("checking failed")
			return err
		}
		if fwdSt.Pol() != viaSt.Pol() {
			err := desctype.ErrPolarityMismatch(fwdSt, viaSt)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(fwdSt, viaSt)
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		delete(procCtx.Liabs, exprSpec.CommChnlPH)
		delete(procCtx.Assets, exprSpec.ContChnlPH)
		return nil
	default:
		panic(fmt.Errorf("expr spec unexpected: %T", es))
	}
}

func (s *service) checkClient(
	procEnv TypeEnv,
	procCtx desctype.Context,
	procCfg EvalVarsSnap,
	es descterm.ExprSpec,
) error {
	switch exprSpec := es.(type) {
	case descterm.ExprCloseSpec:
		err := commact.ErrExprTypeMismatch(es, descterm.ExprWaitSpec{})
		s.log.Error("checking failed")
		return err
	case descterm.ExprWaitSpec:
		// check via
		gotVia, ok := procCtx.Assets[exprSpec.ContChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.ContChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.OneRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check cont
		delete(procCtx.Assets, exprSpec.ContChnlPH)
		return s.checkType(procEnv, procCtx, procCfg, exprSpec.ContExpr)
	case descterm.ExprSendSpec:
		// check via
		gotVia, ok := procCtx.Assets[exprSpec.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.LolliRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check value
		gotVal, ok := procCtx.Assets[exprSpec.ValChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.ValChnlPH)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(gotVal, wantVia.Val)
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		procCtx.Assets[exprSpec.CommChnlPH] = wantVia.Cont
		delete(procCtx.Assets, exprSpec.ValChnlPH)
		return nil
	case descterm.ExprRecvSpec:
		// check via
		gotVia, ok := procCtx.Assets[exprSpec.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.TensorRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check value
		gotVal, ok := procCtx.Assets[exprSpec.NewChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.NewChnlPH)
			s.log.Error("checking failed")
			return err
		}
		err := desctype.CheckRec(gotVal, wantVia.Val)
		if err != nil {
			s.log.Error("checking failed")
			return err
		}
		// check cont
		procCtx.Assets[exprSpec.CommChnlPH] = wantVia.Cont
		procCtx.Assets[exprSpec.NewChnlPH] = wantVia.Val
		return s.checkType(procEnv, procCtx, procCfg, exprSpec.ContExpr)
	case descterm.ExprDataSpec:
		// check via
		gotVia, ok := procCtx.Assets[exprSpec.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.WithRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check label
		var continuation desctype.ExprRec
		for _, match := range wantVia.Matches {
			if string(match.PatExpr) == string(exprSpec.DataExpr) {
				continuation = match.ContExpr
				break
			}
		}
		if continuation == nil {
			labels := make([]string, len(wantVia.Matches))
			for i, match := range wantVia.Matches {
				labels[i] = string(match.PatExpr)
			}
			err := fmt.Errorf("label mismatch: want %v, got %v", labels, exprSpec.DataExpr)
			s.log.Error("checking failed")
			return err
		}
		procCtx.Assets[exprSpec.CommChnlPH] = continuation
		return nil
	case descterm.ExprCaseSpec:
		// check via
		gotVia, ok := procCtx.Assets[exprSpec.CommChnlPH]
		if !ok {
			err := descterm.ErrMissingInCtx(exprSpec.CommChnlPH)
			s.log.Error("checking failed")
			return err
		}
		wantVia, ok := gotVia.(desctype.PlusRec)
		if !ok {
			err := desctype.ErrSnapTypeMismatch(gotVia, wantVia)
			s.log.Error("checking failed")
			return err
		}
		// check conts
		if len(exprSpec.MatchExprs) != len(wantVia.Matches) {
			err := fmt.Errorf("state mismatch: want %v matches, got %v conts", len(wantVia.Matches), len(exprSpec.MatchExprs))
			s.log.Error("checking failed")
			return err
		}
		for i, match := range exprSpec.MatchExprs {
			if i >= len(wantVia.Matches) || match.PatExpr != wantVia.Matches[i].PatExpr {
				err := fmt.Errorf("match mismatch at index %d", i)
				s.log.Error("checking failed")
				return err
			}
			procCtx.Assets[exprSpec.CommChnlPH] = wantVia.Matches[i].ContExpr
			err := s.checkType(procEnv, procCtx, procCfg, match.ContExpr)
			if err != nil {
				s.log.Error("checking failed")
				return err
			}
		}
		return nil
	// case procexpr.SpawnSpecOld:
	// 	procDec, ok := procEnv.ProcDecs[exprSpec.SigID]
	// 	if !ok {
	// 		err := procdec.ErrRootMissingInEnv(exprSpec.SigID)
	// 		s.log.Error("checking failed")
	// 		return err
	// 	}
	// 	// check vals
	// 	if len(exprSpec.Ys) != len(procDec.ClientVRs) {
	// 		err := fmt.Errorf("context mismatch: want %v items, got %v items", len(procDec.ClientVRs), len(exprSpec.Ys))
	// 		s.log.Error("checking failed", slog.Any("want", procDec.ClientVRs), slog.Any("got", exprSpec.Ys))
	// 		return err
	// 	}
	// 	if len(exprSpec.Ys) == 0 {
	// 		return nil
	// 	}
	// 	for i, ep := range procDec.ClientVRs {
	// 		valType, ok := procEnv.TypeDefs[ep.ImplQN]
	// 		if !ok {
	// 			err := desctype.ErrSymMissingInEnv(ep.ImplQN)
	// 			s.log.Error("checking failed")
	// 			return err
	// 		}
	// 		wantVal, ok := procEnv.TypeExprs[valType.ExprCK]
	// 		if !ok {
	// 			err := desctype.ErrMissingInEnv(valType.ExprCK)
	// 			s.log.Error("checking failed")
	// 			return err
	// 		}
	// 		gotVal, ok := procCtx.Assets[exprSpec.Ys[i]]
	// 		if !ok {
	// 			err := procdef.ErrMissingInCtx(ep.ChnlPH)
	// 			s.log.Error("checking failed")
	// 			return err
	// 		}
	// 		err := desctype.CheckRec(gotVal, wantVal)
	// 		if err != nil {
	// 			s.log.Error("checking failed", slog.Any("want", wantVal), slog.Any("got", gotVal))
	// 			return err
	// 		}
	// 		delete(procCtx.Assets, exprSpec.Ys[i])
	// 	}
	// 	// check via
	// 	viaRole, ok := procEnv.TypeDefs[procDec.ProviderVR.ImplQN]
	// 	if !ok {
	// 		err := desctype.ErrSymMissingInEnv(procDec.ProviderVR.ImplQN)
	// 		s.log.Error("checking failed")
	// 		return err
	// 	}
	// 	wantVia, ok := procEnv.TypeExprs[viaRole.ExprCK]
	// 	if !ok {
	// 		err := desctype.ErrMissingInEnv(viaRole.ExprCK)
	// 		s.log.Error("checking failed")
	// 		return err
	// 	}
	// 	// check cont
	// 	procCtx.Assets[exprSpec.X] = wantVia
	// 	return s.checkType(procEnv, procCtx, procCfg, exprSpec.ContES)
	default:
		panic(fmt.Errorf("expr spec unexpected: %T", es))
	}
}
