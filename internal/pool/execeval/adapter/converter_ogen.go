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
	id, err := identity.ConvertFromString(string(dto.RootRef.ExecID))
	if err != nil {
		return execstep.StepSpec{}, err
	}
	expr, err := poolTermExprFromOgen(&dto.PoolExpr)
	if err != nil {
		return execstep.StepSpec{}, err
	}
	return execstep.StepSpec{RootRef: execroot.RootRef{ExecID: id, ExecRN: seqnum.ADT(dto.RootRef.ExecRn)}, PoolExpr: expr}, nil
}

func poolTermExprFromOgen(dto *ogenapi.PoolExecExprSpec) (execeval.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}
	sum := dto.OneOf
	ph := func(v ogenapi.AnySymbol) (symbol.ADT, error) { return symbol.ConvertFromString(string(v)) }
	qn := func(v ogenapi.AnyUniqsym) (uniqsym.ADT, error) { return uniqsym.ConvertFromString(string(v)) }
	switch sum.Type {
	case ogenapi.PoolExecAcquireSpecPoolExecExprSpecSum:
		v := sum.PoolExecAcquireSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcquireSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolExecAcceptSpecPoolExecExprSpecSum:
		v := sum.PoolExecAcceptSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcceptSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolExecHireSpecPoolExecExprSpecSum:
		v := sum.PoolExecHireSpec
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
	case ogenapi.PoolExecApplySpecPoolExecExprSpecSum:
		v := sum.PoolExecApplySpec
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
	case ogenapi.PoolExecReleaseSpecPoolExecExprSpecSum:
		p, e := ph(sum.PoolExecReleaseSpec.CommPh)
		return execeval.ReleaseSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecDetachSpecPoolExecExprSpecSum:
		p, e := ph(sum.PoolExecDetachSpec.CommPh)
		return execeval.DetachSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecFireSpecPoolExecExprSpecSum:
		p, e := ph(sum.PoolExecFireSpec.CommPh)
		return execeval.FireSpec{CommChnlPH: p}, e
	case ogenapi.PoolExecQuitSpecPoolExecExprSpecSum:
		v := sum.PoolExecQuitSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		q, e := qn(v.ProcQn)
		return execeval.QuitSpec{CommChnlPH: p, ProcTermQN: q}, e
	case ogenapi.PoolExecSpawnSpecPoolExecExprSpecSum:
		v := sum.PoolExecSpawnSpec
		termID, e := identity.ConvertFromString(string(v.ProcTermID))
		if e != nil {
			return nil, e
		}
		refs := make([]execroot.RootRef, len(v.ProcExecRefs))
		for i, item := range v.ProcExecRefs {
			id, err := identity.ConvertFromString(string(item.ExecID))
			if err != nil {
				return nil, fmt.Errorf("proc_exec_refs[%d]: %w", i, err)
			}
			refs[i] = execroot.RootRef{ExecID: id, ExecRN: seqnum.ADT(item.ExecRn)}
		}
		return execeval.SpawnSpec2{ProcTermID: termID, ProcTermRN: seqnum.ADT(v.ProcDescPtr.DescRn), ProcExecRefs: refs}, nil
	default:
		return nil, fmt.Errorf("unsupported pool expression kind %q", sum.Type)
	}
}
