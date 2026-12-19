package adapter

import (
	"errors"
	"fmt"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	execeval "orglang/go-engine/internal/pool/execeval/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
)

func poolStepSpecFromOgen(dto *ogenapi.PoolExecStepSpec) (execstep.StepSpec, error) {
	if dto == nil {
		return execstep.StepSpec{}, errors.New("pool execution step request is required")
	}
	if err := dto.Validate(); err != nil {
		return execstep.StepSpec{}, err
	}
	evalID, err := identity.ConvertFromString(string(dto.EvalPtr.EvalID))
	if err != nil {
		return execstep.StepSpec{}, err
	}
	id, err := identity.ConvertFromString(string(dto.EvalPtr.RootPtr.ExecID))
	if err != nil {
		return execstep.StepSpec{}, err
	}
	expr, err := poolTermExprFromOgen(dto.PoolExpr)
	if err != nil {
		return execstep.StepSpec{}, err
	}
	return execstep.StepSpec{EvalID: evalID, RootPtr: execroot.RootPtr{ExecID: id, ExecRN: seqnum.ADT(dto.EvalPtr.RootPtr.ExecRn)}, PoolExpr: expr}, nil
}

func poolTermExprFromOgen(dto *ogenapi.PoolExecTermExprSpec) (execeval.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}
	sum := dto.OneOf
	ph := func(v ogenapi.AnySymbol) (symbol.ADT, error) { return symbol.ConvertFromString(string(v)) }
	qn := func(v ogenapi.AnyUniqsym) (uniqsym.ADT, error) { return uniqsym.ConvertFromString(string(v)) }
	switch sum.Type {
	case ogenapi.PoolExecTermAcquireSpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermAcquireSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcquireSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolExecTermAcceptSpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermAcceptSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcceptSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolExecTermHireSpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermHireSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		q, e := qn(v.ProcQn)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.HireSpec{CommChnlPH: p, ProcTermQN: q, ContExpr: c}, e
	case ogenapi.PoolExecTermApplySpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermApplySpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		q, e := qn(v.ProcQn)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.ApplySpec{CommChnlPH: p, ProcTermQN: q, ContExpr: c}, e
	case ogenapi.PoolExecTermReleaseSpecPoolExecTermExprSpecSum:
		p, e := ph(sum.PoolExecTermReleaseSpec.CommPh)
		return execeval.ReleaseSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecTermDetachSpecPoolExecTermExprSpecSum:
		p, e := ph(sum.PoolExecTermDetachSpec.CommPh)
		return execeval.DetachSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecTermFireSpecPoolExecTermExprSpecSum:
		p, e := ph(sum.PoolExecTermFireSpec.CommPh)
		return execeval.FireSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecTermQuitSpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermQuitSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		q, e := qn(v.ProcQn)
		return execeval.QuitSpec{CommChnlPH: p, ProcTermQN: q}, e
	case ogenapi.PoolExecTermSpawnSpecPoolExecTermExprSpecSum:
		v := sum.PoolExecTermSpawnSpec
		termID, e := identity.ConvertFromString(string(v.ProcTermID))
		if e != nil {
			return nil, e
		}
		rootPtrs := make([]execroot.RootPtr, len(v.ProcRootPtrs))
		for i, item := range v.ProcRootPtrs {
			id, err := identity.ConvertFromString(string(item.ExecID))
			if err != nil {
				return nil, fmt.Errorf("proc_root_ptrs[%d]: %w", i, err)
			}
			rootPtrs[i] = execroot.RootPtr{ExecID: id, ExecRN: seqnum.ADT(item.ExecRn)}
		}
		return execeval.SpawnSpec2{ProcTermID: termID, ProcTermRN: seqnum.ADT(v.ProcDescPtr.DescRn), ProcRootPtrs: rootPtrs}, nil
	default:
		return nil, fmt.Errorf("unsupported pool expression kind %q", sum.Type)
	}
}
