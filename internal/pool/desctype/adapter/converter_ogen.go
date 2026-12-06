package adapter

import (
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

func poolSigSpecFromOgen(dto ogenapi.PoolTypeSigSpec) (typesig.SigSpec, error) {
	name, err := symbol.ConvertFromString(string(dto.TypeName))
	if err != nil { return typesig.SigSpec{}, err }
	vars := make([]typevar.VarSpec, len(dto.Vars))
	for i, v := range dto.Vars {
		n, e := symbol.ConvertFromString(string(v.Name))
		if e != nil { return typesig.SigSpec{}, fmt.Errorf("vars[%d]: %w", i, e) }
		vars[i] = typevar.VarSpec{Name: n}
	}
	return typesig.SigSpec{TypeName: name, Vars: vars}, nil
}

func poolSigSpecToOgen(sig typesig.SigRec) ogenapi.PoolTypeSigSpec {
	vars := make([]ogenapi.AnyTypeVarSpec, len(sig.Vars))
	for i, v := range sig.Vars {
		vars[i] = ogenapi.AnyTypeVarSpec{Name: ogenapi.AnySymbol(symbol.ConvertToString(v.Name))}
	}
	return ogenapi.PoolTypeSigSpec{TypeName: ogenapi.AnySymbol(symbol.ConvertToString(sig.TypeName)), Vars: vars}
}

func descRefToOgen(ref descroot.RootRef) ogenapi.AnyDescRootRef {
	return ogenapi.AnyDescRootRef{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(ref.DescID)),
		DescRn: ogenapi.AnySeqnum(ref.DescRN),
	}
}

func poolTypeQNsFromOgen(values []ogenapi.AnyUniqsym) ([]uniqsym.ADT, error) {
	out := make([]uniqsym.ADT, len(values))
	for i, v := range values {
		qn, err := uniqsym.ConvertFromString(string(v))
		if err != nil { return nil, fmt.Errorf("proc_qns[%d]: %w", i, err) }
		out[i] = qn
	}
	return out, nil
}

func poolTypeQNsToOgen(values []uniqsym.ADT) []ogenapi.AnyUniqsym {
	out := make([]ogenapi.AnyUniqsym, len(values))
	for i, v := range values { out[i] = ogenapi.AnyUniqsym(uniqsym.ConvertToString(v)) }
	return out
}

func poolTypeExprFromOgen(dto *ogenapi.PoolTypeExprSpec) (desctype.ExprSpec, error) {
	if dto == nil { return nil, fmt.Errorf("type expression is required") }
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.PoolTypeOneSpecPoolTypeExprSpecSum:
		return desctype.OneSpec{}, nil
	case ogenapi.PoolTypeLinkSpecPoolTypeExprSpecSum:
		qn, err := uniqsym.ConvertFromString(string(sum.PoolTypeLinkSpec.Link.TypeQn))
		if err != nil { return nil, err }
		return desctype.LinkSpec{TypeQN: qn}, nil
	case ogenapi.PoolTypePlusSpecPoolTypeExprSpecSum:
		v := sum.PoolTypePlusSpec
		qns, err := poolTypeQNsFromOgen(v.ProcQns)
		if err != nil { return nil, err }
		cont, err := poolTypeExprFromOgen(v.ContExpr)
		if err != nil { return nil, err }
		return desctype.PlusSpec{ProcQNs: qns, ContExpr: cont}, nil
	case ogenapi.PoolTypeWithSpecPoolTypeExprSpecSum:
		v := sum.PoolTypeWithSpec
		qns, err := poolTypeQNsFromOgen(v.ProcQns)
		if err != nil { return nil, err }
		cont, err := poolTypeExprFromOgen(v.ContExpr)
		if err != nil { return nil, err }
		return desctype.WithSpec{ProcQNs: qns, ContExpr: cont}, nil
	case ogenapi.PoolTypeUpSpecPoolTypeExprSpecSum:
		cont, err := poolTypeExprFromOgen(sum.PoolTypeUpSpec.ContExpr)
		if err != nil { return nil, err }
		return desctype.UpSpec{ContExpr: cont}, nil
	case ogenapi.PoolTypeDownSpecPoolTypeExprSpecSum:
		cont, err := poolTypeExprFromOgen(sum.PoolTypeDownSpec.ContExpr)
		if err != nil { return nil, err }
		return desctype.DownSpec{ContExpr: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported pool type expression kind %q", sum.Type)
	}
}

func poolTypeExprToOgen(spec desctype.ExprSpec) (*ogenapi.PoolTypeExprSpec, error) {
	var sum ogenapi.PoolTypeExprSpecSum
	switch v := spec.(type) {
	case desctype.OneSpec:
		sum.SetPoolTypeOneSpec(ogenapi.PoolTypeOneSpec{})
	case desctype.LinkSpec:
		sum.SetPoolTypeLinkSpec(ogenapi.PoolTypeLinkSpec{Link: ogenapi.AnyTypeLinkSpec{TypeQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.TypeQN))}})
	case desctype.PlusSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr); if err != nil { return nil, err }
		sum.SetPoolTypePlusSpec(ogenapi.PoolTypePlusSpec{ProcQns: poolTypeQNsToOgen(v.ProcQNs), ContExpr: cont})
	case desctype.WithSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr); if err != nil { return nil, err }
		sum.SetPoolTypeWithSpec(ogenapi.PoolTypeWithSpec{ProcQns: poolTypeQNsToOgen(v.ProcQNs), ContExpr: cont})
	case desctype.UpSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr); if err != nil { return nil, err }
		sum.SetPoolTypeUpSpec(ogenapi.PoolTypeUpSpec{ContExpr: cont})
	case desctype.DownSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr); if err != nil { return nil, err }
		sum.SetPoolTypeDownSpec(ogenapi.PoolTypeDownSpec{ContExpr: cont})
	default:
		return nil, fmt.Errorf("unsupported pool type expression %T", spec)
	}
	return &ogenapi.PoolTypeExprSpec{OneOf: sum}, nil
}
