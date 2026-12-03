package adapter

import (
	"fmt"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	webapi "orglang/go-engine/internal/app/web/api"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

// DefinitionToGenerated converts a persisted pool Definition to its public TypeSpec DTO.
func DefinitionToGenerated(def descterm.DefSpec) (webapi.PoolTermDefinitionSpec, error) {
	return exprToGenerated(def.Expr)
}

func exprToGenerated(spec descterm.ExprSpec) (webapi.PoolTermDefinitionSpec, error) {
	var out webapi.PoolTermDefinitionSpec

	switch s := spec.(type) {
	case descterm.ExprAcquireSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromPoolTermDefAcquireSpec(webapi.PoolTermDefAcquireSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContExpr: cont})
	case descterm.ExprAcceptSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromPoolTermDefAcceptSpec(webapi.PoolTermDefAcceptSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ContExpr: cont})
	case descterm.ExprHireSpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromPoolTermDefHireSpec(webapi.PoolTermDefHireSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN), ContExpr: cont})
	case descterm.ExprApplySpec:
		cont, err := exprToGenerated(s.ContExpr)
		if err != nil {
			return out, err
		}
		return out, out.FromPoolTermDefApplySpec(webapi.PoolTermDefApplySpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN), ContExpr: cont})
	case descterm.ExprReleaseSpec:
		return out, out.FromPoolTermDefReleaseSpec(webapi.PoolTermDefReleaseSpec{CommPh: symbol.ConvertToString(s.CommChnlPH)})
	case descterm.ExprDetachSpec:
		return out, out.FromPoolTermDefDetachSpec(webapi.PoolTermDefDetachSpec{CommPh: symbol.ConvertToString(s.CommChnlPH)})
	case descterm.ExprFireSpec:
		return out, out.FromPoolTermDefFireSpec(webapi.PoolTermDefFireSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN)})
	case descterm.ExprQuitSpec:
		return out, out.FromPoolTermDefQuitSpec(webapi.PoolTermDefQuitSpec{CommPh: symbol.ConvertToString(s.CommChnlPH), ProcQn: uniqsym.ConvertToString(s.ProcTermQN)})
	case descterm.ExprSpawnSpec:
		qns := make([]string, len(s.ProcExecQNs))
		for i, qn := range s.ProcExecQNs {
			qns[i] = uniqsym.ConvertToString(qn)
		}
		return out, out.FromPoolTermDefSpawnSpec(webapi.PoolTermDefSpawnSpec{ProcQn: uniqsym.ConvertToString(s.ProcTermQN), ProcExecQns: qns})
	default:
		return out, fmt.Errorf("unsupported pool Definition spec %T", spec)
	}
}
