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

func poolDecSnapToOgen(snap descterm.DecSnap) *ogenapi.PoolTermDecSnap {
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
	return &ogenapi.PoolTermDecSnap{
		TermID: ogenapi.AnyIdentity(identity.ConvertToString(snap.TermID)),
		DescPtr: ogenapi.AnyDescRootPtr{
			DescID: ogenapi.AnyIdentity(identity.ConvertToString(snap.DescID)),
			DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(snap.DescRN)),
		},
		Spec: ogenapi.PoolTermDecSpec{
			TermName:  ogenapi.AnySymbol(symbol.ConvertToString(snap.Sig.TermName)),
			LiabVar:   toVar(snap.Sig.ContExpr),
			AssetVars: assets,
		},
	}
}

// DefinitionSpecFromOgen converts the Ogen transport model directly to the domain model.
func DefinitionSpecFromOgen(dto ogenapi.PoolTermDefinitionSpec) (descterm.ExprSpec, error) {
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.PoolTermDefAcquireSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefAcquireSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcquireSpec{CommChnlPH: ph, ContExpr: cont}, err
	case ogenapi.PoolTermDefAcceptSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefAcceptSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		cont, err := definitionSpecFromOgenPtr(v.ContExpr)
		return descterm.ExprAcceptSpec{CommChnlPH: ph, ContExpr: cont}, err
	case ogenapi.PoolTermDefHireSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefHireSpec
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
	case ogenapi.PoolTermDefApplySpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefApplySpec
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
	case ogenapi.PoolTermDefReleaseSpecPoolTermDefinitionSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.PoolTermDefReleaseSpec.CommPh))
		return descterm.ExprReleaseSpec{CommChnlPH: ph}, err
	case ogenapi.PoolTermDefDetachSpecPoolTermDefinitionSpecSum:
		ph, err := symbol.ConvertFromString(string(sum.PoolTermDefDetachSpec.CommPh))
		return descterm.ExprDetachSpec{CommChnlPH: ph}, err
	case ogenapi.PoolTermDefFireSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefFireSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		return descterm.ExprFireSpec{CommChnlPH: ph, ProcTermQN: qn}, err
	case ogenapi.PoolTermDefQuitSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefQuitSpec
		ph, err := symbol.ConvertFromString(string(v.CommPh))
		if err != nil {
			return nil, err
		}
		qn, err := uniqsym.ConvertFromString(string(v.ProcQn))
		return descterm.ExprQuitSpec{CommChnlPH: ph, ProcTermQN: qn}, err
	case ogenapi.PoolTermDefSpawnSpecPoolTermDefinitionSpecSum:
		v := sum.PoolTermDefSpawnSpec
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

func definitionSpecFromOgenPtr(dto *ogenapi.PoolTermDefinitionSpec) (descterm.ExprSpec, error) {
	if dto == nil {
		return nil, nil
	}
	return DefinitionSpecFromOgen(*dto)
}

// DefinitionToOgen converts a domain definition to the Ogen transport model.
func DefinitionToOgen(spec descterm.DefSpec) (ogenapi.PoolTermDefinitionSpec, error) {
	return exprToOgen(spec.TermExpr)
}

func exprToOgen(spec descterm.ExprSpec) (ogenapi.PoolTermDefinitionSpec, error) {
	var out ogenapi.PoolTermDefinitionSpec
	var sum ogenapi.PoolTermDefinitionSpecSum
	switch v := spec.(type) {
	case descterm.ExprAcquireSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolTermDefAcquireSpec(ogenapi.PoolTermDefAcquireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: &cont})
	case descterm.ExprAcceptSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolTermDefAcceptSpec(ogenapi.PoolTermDefAcceptSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ContExpr: &cont})
	case descterm.ExprHireSpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolTermDefHireSpec(ogenapi.PoolTermDefHireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ContExpr: &cont})
	case descterm.ExprApplySpec:
		cont, err := exprToOgen(v.ContExpr)
		if err != nil {
			return out, err
		}
		sum.SetPoolTermDefApplySpec(ogenapi.PoolTermDefApplySpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ContExpr: &cont})
	case descterm.ExprReleaseSpec:
		sum.SetPoolTermDefReleaseSpec(ogenapi.PoolTermDefReleaseSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprDetachSpec:
		sum.SetPoolTermDefDetachSpec(ogenapi.PoolTermDefDetachSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH))})
	case descterm.ExprFireSpec:
		sum.SetPoolTermDefFireSpec(ogenapi.PoolTermDefFireSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN))})
	case descterm.ExprQuitSpec:
		sum.SetPoolTermDefQuitSpec(ogenapi.PoolTermDefQuitSpec{CommPh: ogenapi.AnySymbol(symbol.ConvertToString(v.CommChnlPH)), ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN))})
	case descterm.ExprSpawnSpec:
		qns := make([]ogenapi.AnyUniqsym, len(v.ProcExecQNs))
		for i, qn := range v.ProcExecQNs {
			qns[i] = ogenapi.AnyUniqsym(uniqsym.ConvertToString(qn))
		}
		sum.SetPoolTermDefSpawnSpec(ogenapi.PoolTermDefSpawnSpec{ProcQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.ProcTermQN)), ProcExecQns: qns})
	default:
		return out, fmt.Errorf("unsupported pool Definition spec %T", spec)
	}
	out.OneOf = sum
	return out, nil
}
