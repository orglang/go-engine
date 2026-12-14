package adapter

import (
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	execeval "orglang/go-engine/internal/proc/execeval/core"
)

func EvalSnapToOgen(snap execeval.EvalVarsSnap) *ogenapi.ProcExecExecSnap {
	return &ogenapi.ProcExecExecSnap{
		RootRef: ogenapi.AnyExecRootRef{
			ExecID: ogenapi.AnyIdentity(identity.ConvertToString(snap.RootRef.ExecID)),
			ExecRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(snap.RootRef.ExecRN)),
		},
	}
}
func processExprFromOgen(dto *ogenapi.ProcExecTermExprSpec) (descterm.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}

	ph := func(v ogenapi.AnySymbol) (symbol.ADT, error) {
		return symbol.ConvertFromString(string(v))
	}
	qn := func(v ogenapi.AnyUniqsym) (uniqsym.ADT, error) {
		return uniqsym.ConvertFromString(string(v))
	}

	switch sum := dto.OneOf; sum.Type {
	case ogenapi.ProcExecTermCloseSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermCloseSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("close.comm_ph: %w", err)
		}
		return descterm.ExprCloseSpec{ContChnlPH: channel}, nil
	case ogenapi.ProcExecTermWaitSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermWaitSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("wait.comm_ph: %w", err)
		}
		next, err := processExprFromOgen(v.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("wait.cont_expr: %w", err)
		}
		return descterm.ExprWaitSpec{ContChnlPH: channel, ContExpr: next}, nil
	case ogenapi.ProcExecTermSendSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermSendSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("send.comm_ph: %w", err)
		}
		value, err := ph(v.ValPh)
		if err != nil {
			return nil, fmt.Errorf("send.val_ph: %w", err)
		}
		return descterm.ExprSendSpec{CommChnlPH: channel, ValChnlPH: value}, nil
	case ogenapi.ProcExecTermRecvSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermRecvSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("recv.comm_ph: %w", err)
		}
		bind, err := ph(v.BindPh)
		if err != nil {
			return nil, fmt.Errorf("recv.bind_ph: %w", err)
		}
		next, err := processExprFromOgen(v.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("recv.cont_expr: %w", err)
		}
		return descterm.ExprRecvSpec{CommChnlPH: channel, NewChnlPH: bind, ContExpr: next}, nil
	case ogenapi.ProcExecTermDataSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermDataSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("lab.comm_ph: %w", err)
		}
		label, err := symbol.ConvertFromString(string(v.DataExpr))
		if err != nil {
			return nil, fmt.Errorf("lab.data_expr: %w", err)
		}
		return descterm.ExprDataSpec{CommChnlPH: channel, DataExpr: label}, nil
	case ogenapi.ProcExecTermCaseSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermCaseSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("case.comm_ph: %w", err)
		}
		matches := make([]descterm.MatchSpec, len(v.MatchExprs))
		for i, match := range v.MatchExprs {
			label, err := symbol.ConvertFromString(string(match.PatExpr))
			if err != nil {
				return nil, fmt.Errorf("case.match_exprs[%d].pat_expr: %w", i, err)
			}
			next, err := processExprFromOgen(match.ContExpr)
			if err != nil {
				return nil, fmt.Errorf("case.match_exprs[%d].cont_expr: %w", i, err)
			}
			matches[i] = descterm.MatchSpec{PatExpr: label, ContExpr: next}
		}
		return descterm.ExprCaseSpec{CommChnlPH: channel, MatchExprs: matches}, nil
	case ogenapi.ProcExecTermLinkSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermLinkSpec
		proc, err := qn(v.ProcQn)
		if err != nil {
			return nil, fmt.Errorf("link.proc_qn: %w", err)
		}
		x, err := identity.ConvertFromString(string(v.X))
		if err != nil {
			return nil, fmt.Errorf("link.x: %w", err)
		}
		ys := make([]identity.ADT, len(v.Ys))
		for i, value := range v.Ys {
			ys[i], err = identity.ConvertFromString(string(value))
			if err != nil {
				return nil, fmt.Errorf("link.ys[%d]: %w", i, err)
			}
		}
		return descterm.ExprLinkSpec{ProcTermQN: proc, X: x, Ys: ys}, nil
	case ogenapi.ProcExecTermFwdSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermFwdSpec
		channel, err := ph(v.CommPh)
		if err != nil {
			return nil, fmt.Errorf("fwd.comm_ph: %w", err)
		}
		next, err := ph(v.ContPh)
		if err != nil {
			return nil, fmt.Errorf("fwd.cont_ph: %w", err)
		}
		return descterm.ExprFwdSpec{CommChnlPH: channel, ContChnlPH: next}, nil
	case ogenapi.ProcExecTermCallSpecProcExecTermExprSpecSum:
		v := sum.ProcExecTermCallSpec
		bind, err := ph(v.BindPh)
		if err != nil {
			return nil, fmt.Errorf("call.bind_ph: %w", err)
		}
		proc, err := qn(v.ProcQn)
		if err != nil {
			return nil, fmt.Errorf("call.proc_qn: %w", err)
		}
		values := make([]symbol.ADT, len(v.ValPhs))
		for i, value := range v.ValPhs {
			values[i], err = ph(value)
			if err != nil {
				return nil, fmt.Errorf("call.val_phs[%d]: %w", i, err)
			}
		}
		next, err := processExprFromOgen(v.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("call.cont_expr: %w", err)
		}
		return descterm.ExprCallSpec{NewChnlPH: bind, ProcTermQN: proc, ValChnlPHs: values, ContExpr: next}, nil
	default:
		return nil, fmt.Errorf("unsupported process expression kind %q", sum.Type)
	}
}
