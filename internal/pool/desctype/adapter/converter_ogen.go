package adapter

import (
	"errors"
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

func poolSigSpecToOgen(sig typesig.SigRec) ogenapi.PoolTypeSigSpec {
	vars := make([]ogenapi.AnyTypeVarSpec, len(sig.Vars))
	for i, v := range sig.Vars {
		vars[i] = ogenapi.AnyTypeVarSpec{VarName: ogenapi.AnySymbol(symbol.ConvertToString(v.Name))}
	}
	return ogenapi.PoolTypeSigSpec{TypeName: ogenapi.AnySymbol(symbol.ConvertToString(sig.TypeName)), TypeVars: vars}
}

func descPtrToOgen(rootPtr descroot.RootPtr) ogenapi.AnyDescRootPtr {
	return ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(rootPtr.DescID)),
		DescRn: ogenapi.AnyRevnum(rootPtr.DescRN),
	}
}

func poolTypeQNsFromOgen(values []ogenapi.AnyUniqsym) ([]uniqsym.ADT, error) {
	out := make([]uniqsym.ADT, len(values))
	for i, v := range values {
		qn, err := uniqsym.ConvertFromString(string(v))
		if err != nil {
			return nil, fmt.Errorf("proc_qns[%d]: %w", i, err)
		}
		out[i] = qn
	}
	return out, nil
}

func poolTypeQNsToOgen(values []uniqsym.ADT) []ogenapi.AnyUniqsym {
	out := make([]ogenapi.AnyUniqsym, len(values))
	for i, v := range values {
		out[i] = ogenapi.AnyUniqsym(uniqsym.ConvertToString(v))
	}
	return out
}

func poolTypeExprFromOgen(dto *ogenapi.PoolDescTypeExprSpec) (desctype.ExprSpec, error) {
	if dto == nil {
		return nil, errors.New("type expression is required")
	}
	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.PoolDescTypeOneSpecPoolDescTypeExprSpecSum:
		return desctype.OneSpec{}, nil
	case ogenapi.PoolDescTypeLinkSpecPoolDescTypeExprSpecSum:
		qn, err := uniqsym.ConvertFromString(string(sum.PoolDescTypeLinkSpec.TypeQn))
		if err != nil {
			return nil, err
		}
		return desctype.LinkSpec{TypeQN: qn}, nil
	case ogenapi.PoolDescTypePlusSpecPoolDescTypeExprSpecSum:
		v := sum.PoolDescTypePlusSpec
		qns, err := poolTypeQNsFromOgen(v.ProcQns)
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprFromOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.PlusSpec{ProcQNs: qns, ContExpr: cont}, nil
	case ogenapi.PoolDescTypeWithSpecPoolDescTypeExprSpecSum:
		v := sum.PoolDescTypeWithSpec
		qns, err := poolTypeQNsFromOgen(v.ProcQns)
		if err != nil {
			return nil, err
		}
		cont, err := poolTypeExprFromOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.WithSpec{ProcQNs: qns, ContExpr: cont}, nil
	case ogenapi.PoolDescTypeUpSpecPoolDescTypeExprSpecSum:
		cont, err := poolTypeExprFromOgen(sum.PoolDescTypeUpSpec.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.UpSpec{ContExpr: cont}, nil
	case ogenapi.PoolDescTypeDownSpecPoolDescTypeExprSpecSum:
		cont, err := poolTypeExprFromOgen(sum.PoolDescTypeDownSpec.ContExpr)
		if err != nil {
			return nil, err
		}
		return desctype.DownSpec{ContExpr: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported pool type expression kind %q", sum.Type)
	}
}

func poolTypeExprToOgen(spec desctype.ExprSpec) (*ogenapi.PoolDescTypeExprSpec, error) {
	var sum ogenapi.PoolDescTypeExprSpecSum
	switch v := spec.(type) {
	case desctype.OneSpec:
		sum.SetPoolDescTypeOneSpec(ogenapi.PoolDescTypeOneSpec{})
	case desctype.LinkSpec:
		sum.SetPoolDescTypeLinkSpec(ogenapi.PoolDescTypeLinkSpec{TypeQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(v.TypeQN))})
	case desctype.PlusSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		sum.SetPoolDescTypePlusSpec(ogenapi.PoolDescTypePlusSpec{ProcQns: poolTypeQNsToOgen(v.ProcQNs), ContExpr: cont})
	case desctype.WithSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		sum.SetPoolDescTypeWithSpec(ogenapi.PoolDescTypeWithSpec{ProcQns: poolTypeQNsToOgen(v.ProcQNs), ContExpr: cont})
	case desctype.UpSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		sum.SetPoolDescTypeUpSpec(ogenapi.PoolDescTypeUpSpec{ContExpr: cont})
	case desctype.DownSpec:
		cont, err := poolTypeExprToOgen(v.ContExpr)
		if err != nil {
			return nil, err
		}
		sum.SetPoolDescTypeDownSpec(ogenapi.PoolDescTypeDownSpec{ContExpr: cont})
	default:
		return nil, fmt.Errorf("unsupported pool type expression %T", spec)
	}
	return &ogenapi.PoolDescTypeExprSpec{OneOf: sum}, nil
}

// TypeDefinitionSpecFromOgen converts an aggregate Type definition DTO.
func TypeDefinitionSpecFromOgen(dto ogenapi.PoolTypeDefSpec) (desctype.DefSpec, error) {
	name, err := symbol.ConvertFromString(string(dto.TypeName))
	if err != nil {
		return desctype.DefSpec{}, err
	}
	expr, err := poolTypeExprFromOgen(&dto.TypeExpr)
	if err != nil {
		return desctype.DefSpec{}, err
	}
	return desctype.DefSpec{TypeName: name, TypeExpr: expr}, nil
}

// OgenTypeVarToCore converts a generated type variable DTO into a domain specification.
func OgenTypeVarToCore(dto ogenapi.AnyTypeVarSpec) (typevar.VarSpec, error) {
	name, err := symbol.ConvertFromString(string(dto.VarName))
	if err != nil {
		return typevar.VarSpec{}, err
	}
	return typevar.VarSpec{Name: name}, nil
}
