package adapter

import (
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func poolDecSnapToOgen(snap descterm.DecSnap) *ogenapi.PoolTermDeclSnap {
	toVar := func(v termvar.VarRec) ogenapi.AnyTermVarSpec {
		return ogenapi.AnyTermVarSpec{
			CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.ChnlPH)),
			TypeQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(snap.TypeQNs[v.TypeID])),
		}
	}
	assets := make([]ogenapi.AnyTermVarSpec, len(snap.Sig.ValExprs))
	for i, value := range snap.Sig.ValExprs {
		assets[i] = toVar(value)
	}
	return &ogenapi.PoolTermDeclSnap{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(snap.TermID)),
		DescPtr: ogenapi.AnyDescRootPtr{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(snap.DescID)),
			DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(snap.DescRN)),
		},
		Spec: ogenapi.PoolTermDeclSpec{
			TermName:  ogenapi.AnySymbol(symbol.ConvertToString(snap.Sig.TermName)),
			LiabVar:   toVar(snap.Sig.ContExpr),
			AssetVars: assets,
		},
	}
}

// DefinitionSpecFromOgen converts the Ogen transport model directly to the domain model.
func DefinitionSpecFromOgen(dto ogenapi.PoolDescTermExprSpec) (descterm.ExprSpec, error) {
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.PoolDescTermAcquireSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermAcquireSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcquireSpec{CommChnlPH: ph, ContExpr: cont}, err
	case ogenapi.PoolDescTermAcceptSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermAcceptSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcceptSpec{CommChnlPH: ph, ContExpr: cont}, err
	case ogenapi.PoolDescTermHireSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermHireSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprHireSpec{CommChnlPH: ph, ProcTermQN: qn, ContExpr: cont}, err
	case ogenapi.PoolDescTermApplySpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermApplySpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprApplySpec{CommChnlPH: ph, ProcTermQN: qn, ContExpr: cont}, err
	case ogenapi.PoolDescTermReleaseSpecPoolDescTermExprSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.PoolDescTermReleaseSpec.CommPh))
		return descterm.ExprReleaseSpec{CommChnlPH: ph}, err
	case ogenapi.PoolDescTermDetachSpecPoolDescTermExprSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.PoolDescTermDetachSpec.CommPh))
		return descterm.ExprDetachSpec{CommChnlPH: ph}, err
	case ogenapi.PoolDescTermFireSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermFireSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		return descterm.ExprFireSpec{CommChnlPH: ph, ProcTermQN: qn}, err
	case ogenapi.PoolDescTermQuitSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermQuitSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		return descterm.ExprQuitSpec{CommChnlPH: ph, ProcTermQN: qn}, err
	case ogenapi.PoolDescTermSpawnSpecPoolDescTermExprSpecSum:
		v := sum.PoolDescTermSpawnSpec
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		if err != nil {
			return nil, err
		}
		qns := make([]string, len(v.ProcExecQns))
		for i, value := range v.ProcExecQns {
			qns[i] = string(value)
		}
		execQNs, err := uniqsym.ConvertFromStrings(qns)
		return descterm.ExprSpawnSpec{ProcTermQN: qn, ProcExecQNs: execQNs}, err
	default:
		return nil, fmt.Errorf("unsupported pool Definition kind %q", sum.Type)
	}
}

func definitionSpecFromOgenPtr(dto *ogenapi.PoolDescTermExprSpec) (descterm.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}
	return DefinitionSpecFromOgen(*dto)
}

// DefinitionToOgen converts a domain definition to the Ogen transport model.
func DefinitionToOgen(spec descterm.DefSpec) (ogenapi.PoolDescTermExprSpec, error) {
	return exprToOgen(spec.TermExpr)
}

func exprToOgen(spec descterm.ExprSpec) (ogenapi.PoolDescTermExprSpec, error) {
	var out ogenapi.PoolDescTermExprSpec
	var sum ogenapi.PoolDescTermExprSpecSum
	switch v := spec.(type) {
	case descterm.ExprAcquireSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolDescTermAcquireSpec(ogenapi.PoolDescTermAcquireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: &cont})
	case descterm.ExprAcceptSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolDescTermAcceptSpec(ogenapi.PoolDescTermAcceptSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: &cont})
	case descterm.ExprHireSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolDescTermHireSpec(ogenapi.PoolDescTermHireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ContExpr: &cont})
	case descterm.ExprApplySpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolDescTermApplySpec(ogenapi.PoolDescTermApplySpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ContExpr: &cont})
	case descterm.ExprReleaseSpec:
		sum.SetPoolDescTermReleaseSpec(ogenapi.PoolDescTermReleaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprDetachSpec:
		sum.SetPoolDescTermDetachSpec(ogenapi.PoolDescTermDetachSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprFireSpec:
		sum.SetPoolDescTermFireSpec(ogenapi.PoolDescTermFireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN))})
	case descterm.ExprQuitSpec:
		sum.SetPoolDescTermQuitSpec(ogenapi.PoolDescTermQuitSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN))})
	case descterm.ExprSpawnSpec:
		qns := make([]ogenapi.AnyUniqsym, len(v.ProcExecQNs))
		for i, qn := range v.ProcExecQNs {
			qns[i] = ogenapi.AnyUniqsym(uniqsym.ConvertToString(qn))
		}
		sum.SetPoolDescTermSpawnSpec(ogenapi.PoolDescTermSpawnSpec{ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ProcExecQns: qns})
	default:
		return out, fmt.Errorf("unsupported pool Definition spec %T", spec)
	}
	out.OneOf = sum
	return out, nil
}
