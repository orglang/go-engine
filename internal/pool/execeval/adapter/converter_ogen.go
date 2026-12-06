package adapter

import (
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

// OgenUniqsymToCore converts the generated Ogen string type into the domain uniqsym.
func OgenUniqsymToCore(value ogenapi.AnyUniqsym) (uniqsym.ADT, error) {
	return uniqsym.ConvertFromString(string(value))
}

func poolStepSpecFromOgen(dto *ogenapi.PoolStepSpec) (execstep.StepSpec, error) {
	if err := dto.Validate(); err != nil {
		return execstep.StepSpec{}, err
	}
	id, err := identity.ConvertFromString(string(dto.RootRef.ExecID))
	if err != nil {
		return execstep.StepSpec{}, err
	}
	expr, err := poolTermExprFromOgen(dto.PoolExpr)
	if err != nil {
		return execstep.StepSpec{}, err
	}
	return execstep.StepSpec{RootRef: execroot.RootRef{ExecID: id, ExecRN: seqnum.ADT(dto.RootRef.ExecRn)}, PoolExpr: expr}, nil
}

func poolTermExprFromOgen(dto *ogenapi.PoolTermExprSpec) (execeval.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}
	sum := dto.OneOf
	ph := func(v ogenapi.AnySymbol) (symbol.ADT, error) { return symbol.ConvertFromString(string(v)) }
	qn := func(v ogenapi.AnyUniqsym) (uniqsym.ADT, error) { return uniqsym.ConvertFromString(string(v)) }
	switch sum.Type {
	case ogenapi.PoolTermAcquireSpecPoolTermExprSpecSum:
		v := sum.PoolTermAcquireSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcquireSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolTermAcceptSpecPoolTermExprSpecSum:
		v := sum.PoolTermAcceptSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		c, e := poolTermExprFromOgen(v.ContExpr)
		return execeval.AcceptSpec{CommChnlPH: p, ContExpr: c}, e
	case ogenapi.PoolTermHireSpecPoolTermExprSpecSum:
		v := sum.PoolTermHireSpec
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
	case ogenapi.PoolTermApplySpecPoolTermExprSpecSum:
		v := sum.PoolTermApplySpec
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
	case ogenapi.PoolTermReleaseSpecPoolTermExprSpecSum:
		p, e := ph(sum.PoolTermReleaseSpec.CommPh)
		return execeval.ReleaseSpec{CommChnlPH: p}, e
	case ogenapi.PoolTermDetachSpecPoolTermExprSpecSum:
		p, e := ph(sum.PoolTermDetachSpec.CommPh)
		return execeval.DetachSpec{CommChnlPH: p}, e
	case ogenapi.PoolTermFireSpecPoolTermExprSpecSum:
		p, e := ph(sum.PoolTermFireSpec.CommPh)
		return execeval.FireSpec{CommChnlPH: p}, e
	case ogenapi.PoolTermQuitSpecPoolTermExprSpecSum:
		v := sum.PoolTermQuitSpec
		p, e := ph(v.CommPh)
		if e != nil {
			return nil, e
		}
		q, e := qn(v.ProcQn)
		return execeval.QuitSpec{CommChnlPH: p, ProcTermQN: q}, e
	case ogenapi.PoolTermSpawnSpecPoolTermExprSpecSum:
		v := sum.PoolTermSpawnSpec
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
		return execeval.SpawnSpec2{ProcTermID: termID, ProcTermRN: seqnum.ADT(v.ProcDescRef.DescRn), ProcExecRefs: refs}, nil
	default:
		return nil, fmt.Errorf("unsupported pool expression kind %q", sum.Type)
	}
}
