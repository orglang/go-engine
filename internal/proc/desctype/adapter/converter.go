package adapter

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/typevar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

func procDescPtrToOgen(rootPtr descroot.RootPtr) ogenapi.AnyDescRootPtr {
	return ogenapi.AnyDescRootPtr{
		DescID: ogenapi.AnyIdentity(identity.ConvertToString(rootPtr.DescID)),
		DescRn: ogenapi.AnyRevnum(seqnum.ConvertToInt(rootPtr.DescRN)),
	}
}

func procTypeSigToOgen(sig typesig.SigRec) ogenapi.ProcTypeSigSpec {
	vars := make([]ogenapi.AnyTypeVarSpec, len(sig.Vars))
	for i, variable := range sig.Vars {
		vars[i] = ogenapi.AnyTypeVarSpec{VarName: ogenapi.AnySymbol(symbol.ConvertToString(variable.Name))}
	}
	return ogenapi.ProcTypeSigSpec{
		TypeName: ogenapi.AnySymbol(symbol.ConvertToString(sig.TypeName)),
		TypeVars: vars,
	}
}

func procTypeExprFromOgen(dto *ogenapi.ProcDescTypeExprSpec) (desctype.ExprSpec, error) {
	if dto == nil {
		return nil, errors.New("type expression is required")
	}

	sum := dto.OneOf
	switch sum.Type {
	case ogenapi.ProcDescTypeOneSpecProcDescTypeExprSpecSum:
		return desctype.OneSpec{}, nil
	case ogenapi.ProcDescTypeLinkSpecProcDescTypeExprSpecSum:
		qn, err := uniqsym.ConvertFromString(string(sum.ProcDescTypeLinkSpec.TypeQn))
		if err != nil {
			return nil, err
		}
		return desctype.LinkSpec{TypeQN: qn}, nil
	case ogenapi.ProcDescTypeTensorSpecProcDescTypeExprSpecSum:
		value, err := procTypeExprFromOgen(sum.ProcDescTypeTensorSpec.ValExpr)
		if err != nil {
			return nil, fmt.Errorf("val_expr: %w", err)
		}
		cont, err := procTypeExprFromOgen(sum.ProcDescTypeTensorSpec.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		return desctype.TensorSpec{Val: value, Cont: cont}, nil
	case ogenapi.ProcDescTypeLolliSpecProcDescTypeExprSpecSum:
		value, err := procTypeExprFromOgen(sum.ProcDescTypeLolliSpec.ValExpr)
		if err != nil {
			return nil, fmt.Errorf("val_expr: %w", err)
		}
		cont, err := procTypeExprFromOgen(sum.ProcDescTypeLolliSpec.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		return desctype.LolliSpec{Val: value, Cont: cont}, nil
	case ogenapi.ProcDescTypePlusSpecProcDescTypeExprSpecSum:
		choices, err := procTypeChoicesFromOgen(sum.ProcDescTypePlusSpec.MatchExprs)
		if err != nil {
			return nil, err
		}
		return desctype.PlusSpec{Choices: choices}, nil
	case ogenapi.ProcDescTypeWithSpecProcDescTypeExprSpecSum:
		choices, err := procTypeChoicesFromOgen(sum.ProcDescTypeWithSpec.MatchExprs)
		if err != nil {
			return nil, err
		}
		return desctype.WithSpec{Choices: choices}, nil
	case ogenapi.ProcDescTypeUpSpecProcDescTypeExprSpecSum:
		cont, err := procTypeExprFromOgen(sum.ProcDescTypeUpSpec.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		return desctype.UpSpec{Cont: cont}, nil
	case ogenapi.ProcDescTypeDownSpecProcDescTypeExprSpecSum:
		cont, err := procTypeExprFromOgen(sum.ProcDescTypeDownSpec.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		return desctype.DownSpec{Cont: cont}, nil
	default:
		return nil, fmt.Errorf("unsupported process type expression kind %q", sum.Type)
	}
}

func procTypeChoicesFromOgen(values []ogenapi.ProcDescTypeMatchSpec) ([]desctype.MatchSpec, error) {
	choices := make([]desctype.MatchSpec, len(values))
	for i, match := range values {
		label, err := procPatternFromOgen(match.PatExpr)
		if err != nil {
			return nil, fmt.Errorf("match_exprs[%d].pat_expr: %w", i, err)
		}
		expr, err := procTypeExprFromOgen(match.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("match_exprs[%d].cont_expr: %w", i, err)
		}
		choices[i] = desctype.MatchSpec{PatExpr: label, ContExpr: expr}
	}
	return choices, nil
}

func procTypeExprToOgen(spec desctype.ExprSpec) (*ogenapi.ProcDescTypeExprSpec, error) {
	var sum ogenapi.ProcDescTypeExprSpecSum
	switch value := spec.(type) {
	case desctype.OneSpec:
		sum.SetProcDescTypeOneSpec(ogenapi.ProcDescTypeOneSpec{})
	case desctype.LinkSpec:
		sum.SetProcDescTypeLinkSpec(ogenapi.ProcDescTypeLinkSpec{
			TypeQn: ogenapi.AnyUniqsym(uniqsym.ConvertToString(value.TypeQN)),
		})
	case desctype.TensorSpec:
		val, err := procTypeExprToOgen(value.Val)
		if err != nil {
			return nil, fmt.Errorf("val_expr: %w", err)
		}
		cont, err := procTypeExprToOgen(value.Cont)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		sum.SetProcDescTypeTensorSpec(ogenapi.ProcDescTypeTensorSpec{ValExpr: val, ContExpr: cont})
	case desctype.LolliSpec:
		val, err := procTypeExprToOgen(value.Val)
		if err != nil {
			return nil, fmt.Errorf("val_expr: %w", err)
		}
		cont, err := procTypeExprToOgen(value.Cont)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		sum.SetProcDescTypeLolliSpec(ogenapi.ProcDescTypeLolliSpec{ValExpr: val, ContExpr: cont})
	case desctype.PlusSpec:
		choices, err := procTypeChoicesToOgen(value.Choices)
		if err != nil {
			return nil, err
		}
		sum.SetProcDescTypePlusSpec(ogenapi.ProcDescTypePlusSpec{MatchExprs: choices})
	case desctype.WithSpec:
		choices, err := procTypeChoicesToOgen(value.Choices)
		if err != nil {
			return nil, err
		}
		sum.SetProcDescTypeWithSpec(ogenapi.ProcDescTypeWithSpec{MatchExprs: choices})
	case desctype.UpSpec:
		cont, err := procTypeExprToOgen(value.Cont)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		sum.SetProcDescTypeUpSpec(ogenapi.ProcDescTypeUpSpec{ContExpr: cont})
	case desctype.DownSpec:
		cont, err := procTypeExprToOgen(value.Cont)
		if err != nil {
			return nil, fmt.Errorf("cont_expr: %w", err)
		}
		sum.SetProcDescTypeDownSpec(ogenapi.ProcDescTypeDownSpec{ContExpr: cont})
	default:
		return nil, fmt.Errorf("unsupported process type expression %T", spec)
	}
	return &ogenapi.ProcDescTypeExprSpec{OneOf: sum}, nil
}

func procTypeChoicesToOgen(values []desctype.MatchSpec) ([]ogenapi.ProcDescTypeMatchSpec, error) {
	choices := make([]ogenapi.ProcDescTypeMatchSpec, len(values))
	for i, match := range values {
		pat, err := procPatternToOgen(match.PatExpr)
		if err != nil {
			return nil, fmt.Errorf("match_exprs[%d].pat_expr: %w", i, err)
		}
		expr, err := procTypeExprToOgen(match.ContExpr)
		if err != nil {
			return nil, fmt.Errorf("match_exprs[%d].cont_expr: %w", i, err)
		}
		choices[i] = ogenapi.ProcDescTypeMatchSpec{PatExpr: pat, ContExpr: expr}
	}
	return choices, nil
}

// TypeDefinitionSpecFromOgen converts an aggregate Type definition DTO.
func TypeDefinitionSpecFromOgen(dto ogenapi.ProcTypeDefSpec) (desctype.DefSpec, error) {
	name, err := symbol.ConvertFromString(string(dto.TypeName))
	if err != nil {
		return desctype.DefSpec{}, err
	}
	expr, err := procTypeExprFromOgen(&dto.TypeExpr)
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

func procPatternFromOgen(dto ogenapi.AnyPatternExprSpec) (symbol.ADT, error) {
	switch dto.OneOf.Type {
	case ogenapi.AnyPatternSymbolSpecAnyPatternExprSpecSum:
		return symbol.ConvertFromString(string(dto.OneOf.AnyPatternSymbolSpec.Value))
	default:
		return "", fmt.Errorf("unsupported pattern expression kind %q", dto.OneOf.Type)
	}
}

func procPatternToOgen(pattern symbol.ADT) (ogenapi.AnyPatternExprSpec, error) {
	value, err := symbol.ConvertFromString(string(pattern))
	if err != nil {
		return ogenapi.AnyPatternExprSpec{}, err
	}
	var sum ogenapi.AnyPatternExprSpecSum
	sum.SetAnyPatternSymbolSpec(ogenapi.AnyPatternSymbolSpec{Value: ogenapi.AnySymbol(symbol.ConvertToString(value))})
	return ogenapi.AnyPatternExprSpec{OneOf: sum}, nil
}
