package ogen

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
	uniqsymadapter "orglang/go-engine/internal/adt/uniqsym/adapter"
)

// Validate methods in this file keep business validation close to the Ogen transport DTOs.
// Ogen's generated validators only enforce OpenAPI constraints; these methods enforce domain
// input requirements and recursively validate nested DTOs.

func (dto AnyDescRootRef) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescID, validation.By(func(any) error { return validation.Validate(string(dto.DescID), identityadapter.Required...) })),
		validation.Field(&dto.DescRn, seqnumadapter.Required...),
	)
}

func (dto AnyExecRootRef) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ExecID, validation.By(func(any) error { return validation.Validate(string(dto.ExecID), identityadapter.Required...) })),
		validation.Field(&dto.ExecRn, seqnumadapter.Required...),
	)
}

func (dto AnyTermVarSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TypeQn, uniqsymadapter.Required...),
	)
}

func (dto AnyEvalVarSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
	)
}

func (dto AnyTypeVarSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Name, symboladapter.Required...))
}

func (dto AnyEvalSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
		validation.Field(&dto.LiabVar, validation.By(func(any) error { return dto.LiabVar.ValidateOzzo() })),
		validation.Field(&dto.AssetVars, validation.Length(0, 10), validation.Each(validation.By(func(v any) error { return v.(AnyEvalVarSpec).ValidateOzzo() }))),
	)
}

func (dto PoolStepSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.RootRef, validation.By(func(any) error { return dto.RootRef.ValidateOzzo() })),
		validation.Field(&dto.PoolExpr, validation.Required, validation.By(func(any) error { return validatePoolTermExprPointer(dto.PoolExpr) })),
	)
}

func (dto PoolCreateDescriptionRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.DescNs, uniqsymadapter.Required...))
}

func (dto PoolCreateTermDeclarationRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.By(func(any) error { return dto.LiabVar.ValidateOzzo() })),
		validation.Field(&dto.AssetVars, validation.Required, validation.Length(1, 10), validation.Each(validation.By(func(v any) error { return v.(AnyTermVarSpec).ValidateOzzo() }))),
	)
}

func (dto PoolCreateTermDefinitionRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.Spec, validation.Required, validation.By(func(any) error { return validatePoolTermDefinitionPointer(dto.Spec) })),
	)
}


func (dto PoolCreateTypeDeclarationRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Spec, validation.By(func(any) error { return dto.Spec.ValidateOzzo() })))
}

func (dto PoolCreateTypeDefinitionRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Spec, validation.Required, validation.By(func(any) error {
		if dto.Spec == nil {
			return nil
		}
		return dto.Spec.ValidateOzzo()
	})))
}

func (dto PoolTypeSigSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Vars, validation.Length(0, 10), validation.Each(validation.By(func(v any) error { return v.(AnyTypeVarSpec).ValidateOzzo() }))),
	)
}

func (dto PoolTypeDefSpec) ValidateOzzo() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Expr, validation.Required, validation.By(func(any) error { return validatePoolTypeExprPointer(dto.Expr) })),
	)
}

func (dto PoolTypeModifyTypeDefinitionRequest) ValidateOzzo() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Expr, validation.Required, validation.By(func(any) error { return validatePoolTypeExprPointer(dto.Expr) })))
}


func validatePoolTermDefinitionPointer(dto *PoolTermDefinitionSpec) error {
	if dto == nil {
		return nil
	}
	return dto.ValidateOzzo()
}

func validatePoolTermExprPointer(dto *PoolTermExprSpec) error {
	if dto == nil {
		return nil
	}
	return dto.ValidateOzzo()
}

func validatePoolTypeExprPointer(dto *PoolTypeExprSpec) error {
	if dto == nil {
		return nil
	}
	return dto.ValidateOzzo()
}

func (dto PoolTermDefinitionSpec) ValidateOzzo() error {
	switch s := dto.OneOf; s.Type {
	case PoolTermDefAcquireSpecPoolTermDefinitionSpecSum:
		return validatePoolTermDefinitionContinuation(s.PoolTermDefAcquireSpec.CommPh, s.PoolTermDefAcquireSpec.ContExpr)
	case PoolTermDefAcceptSpecPoolTermDefinitionSpecSum:
		return validatePoolTermDefinitionContinuation(s.PoolTermDefAcceptSpec.CommPh, s.PoolTermDefAcceptSpec.ContExpr)
	case PoolTermDefHireSpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefHireSpec,
			validation.Field(&s.PoolTermDefHireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefHireSpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermDefHireSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermDefinitionPointer(s.PoolTermDefHireSpec.ContExpr) })),
		)
	case PoolTermDefApplySpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefApplySpec,
			validation.Field(&s.PoolTermDefApplySpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefApplySpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermDefApplySpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermDefinitionPointer(s.PoolTermDefApplySpec.ContExpr) })),
		)
	case PoolTermDefReleaseSpecPoolTermDefinitionSpecSum:
		return validation.Validate(s.PoolTermDefReleaseSpec.CommPh, symboladapter.Required...)
	case PoolTermDefDetachSpecPoolTermDefinitionSpecSum:
		return validation.Validate(s.PoolTermDefDetachSpec.CommPh, symboladapter.Required...)
	case PoolTermDefFireSpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefFireSpec,
			validation.Field(&s.PoolTermDefFireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefFireSpec.ProcQn, uniqsymadapter.Required...),
		)
	case PoolTermDefQuitSpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefQuitSpec,
			validation.Field(&s.PoolTermDefQuitSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefQuitSpec.ProcQn, uniqsymadapter.Required...),
		)
	case PoolTermDefSpawnSpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefSpawnSpec,
			validation.Field(&s.PoolTermDefSpawnSpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermDefSpawnSpec.ProcExecQns, validation.Required, validation.Length(1, 10), validation.Each(validation.By(func(v any) error { return validation.Validate(string(v.(AnyUniqsym)), uniqsymadapter.Required...) }))),
		)
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool term definition kind %q", s.Type)}
	}
}

func validatePoolTermDefinitionContinuation(commPh AnySymbol, cont *PoolTermDefinitionSpec) error {
	dto := struct {
		CommPh   AnySymbol
		ContExpr *PoolTermDefinitionSpec
	}{CommPh: commPh, ContExpr: cont}
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermDefinitionPointer(dto.ContExpr) })),
	)
}

func (dto PoolTermExprSpec) ValidateOzzo() error {
	s := dto.OneOf
	switch s.Type {
	case PoolTermAcquireSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermAcquireSpec,
			validation.Field(&s.PoolTermAcquireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermAcquireSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermExprPointer(s.PoolTermAcquireSpec.ContExpr) })),
		)
	case PoolTermAcceptSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermAcceptSpec,
			validation.Field(&s.PoolTermAcceptSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermAcceptSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermExprPointer(s.PoolTermAcceptSpec.ContExpr) })),
		)
	case PoolTermHireSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermHireSpec,
			validation.Field(&s.PoolTermHireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermHireSpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermHireSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermExprPointer(s.PoolTermHireSpec.ContExpr) })),
		)
	case PoolTermApplySpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermApplySpec,
			validation.Field(&s.PoolTermApplySpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermApplySpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermApplySpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTermExprPointer(s.PoolTermApplySpec.ContExpr) })),
		)
	case PoolTermReleaseSpecPoolTermExprSpecSum:
		return validation.Validate(s.PoolTermReleaseSpec.CommPh, symboladapter.Required...)
	case PoolTermDetachSpecPoolTermExprSpecSum:
		return validation.Validate(s.PoolTermDetachSpec.CommPh, symboladapter.Required...)
	case PoolTermFireSpecPoolTermExprSpecSum:
		return validation.Validate(s.PoolTermFireSpec.CommPh, symboladapter.Required...)
	case PoolTermQuitSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermQuitSpec,
			validation.Field(&s.PoolTermQuitSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermQuitSpec.ProcQn, uniqsymadapter.Required...),
		)
	case PoolTermSpawnSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermSpawnSpec,
			validation.Field(&s.PoolTermSpawnSpec.ProcTermID, validation.By(func(any) error { return validation.Validate(string(s.PoolTermSpawnSpec.ProcTermID), identityadapter.Required...) })),
			validation.Field(&s.PoolTermSpawnSpec.ProcDescRef, validation.By(func(any) error { return s.PoolTermSpawnSpec.ProcDescRef.ValidateOzzo() })),
			validation.Field(&s.PoolTermSpawnSpec.ProcExecRefs, validation.Required, validation.Length(1, 10), validation.Each(validation.By(func(v any) error { return v.(AnyExecRootRef).ValidateOzzo() }))),
		)
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool term expression kind %q", s.Type)}
	}
}

func (dto PoolTypeExprSpec) ValidateOzzo() error {
	s := dto.OneOf
	switch s.Type {
	case PoolTypeOneSpecPoolTypeExprSpecSum:
		return nil
	case PoolTypeLinkSpecPoolTypeExprSpecSum:
		return validation.Validate(string(s.PoolTypeLinkSpec.Link.TypeQn), uniqsymadapter.Required...)
	case PoolTypePlusSpecPoolTypeExprSpecSum:
		return validatePoolTypeContinuation(s.PoolTypePlusSpec.ProcQns, s.PoolTypePlusSpec.ContExpr)
	case PoolTypeWithSpecPoolTypeExprSpecSum:
		return validatePoolTypeContinuation(s.PoolTypeWithSpec.ProcQns, s.PoolTypeWithSpec.ContExpr)
	case PoolTypeUpSpecPoolTypeExprSpecSum:
		return validation.ValidateStruct(&s.PoolTypeUpSpec, validation.Field(&s.PoolTypeUpSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTypeExprPointer(s.PoolTypeUpSpec.ContExpr) })))
	case PoolTypeDownSpecPoolTypeExprSpecSum:
		return validation.ValidateStruct(&s.PoolTypeDownSpec, validation.Field(&s.PoolTypeDownSpec.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTypeExprPointer(s.PoolTypeDownSpec.ContExpr) })))
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool type expression kind %q", s.Type)}
	}
}

func validatePoolTypeContinuation(procQns []AnyUniqsym, cont *PoolTypeExprSpec) error {
	dto := struct {
		ProcQns  []AnyUniqsym
		ContExpr *PoolTypeExprSpec
	}{ProcQns: procQns, ContExpr: cont}
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProcQns, validation.Required, validation.Length(1, 10), validation.Each(validation.By(func(v any) error { return validation.Validate(string(v.(AnyUniqsym)), uniqsymadapter.Required...) }))),
		validation.Field(&dto.ContExpr, validation.Required, validation.By(func(any) error { return validatePoolTypeExprPointer(dto.ContExpr) })),
	)
}

func (dto CreatePoolTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescId, validation.By(func(any) error { return validation.Validate(string(dto.DescId), identityadapter.Required...) })),
		validation.Field(&dto.Rn, seqnumadapter.Required...),
	)
}

func (dto CreatePoolTermDefinitionParams) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescId, validation.By(func(any) error { return validation.Validate(string(dto.DescId), identityadapter.Required...) })),
		validation.Field(&dto.Rn, seqnumadapter.Required...),
	)
}

func (dto CreatePoolTypeDeclarationParams) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescId, validation.By(func(any) error { return validation.Validate(string(dto.DescId), identityadapter.Required...) })),
		validation.Field(&dto.Rn, seqnumadapter.Required...),
	)
}

func (dto CreatePoolTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescId, validation.By(func(any) error { return validation.Validate(string(dto.DescId), identityadapter.Required...) })),
		validation.Field(&dto.Rn, seqnumadapter.Required...),
	)
}

func (dto ModifyPoolTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ID, validation.By(func(any) error { return validation.Validate(string(dto.ID), identityadapter.Required...) })),
		validation.Field(&dto.Rn, seqnumadapter.Required...),
	)
}

func (dto GetPoolDefinitionParams) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ID, validation.By(func(any) error { return validation.Validate(string(dto.ID), identityadapter.Required...) })))
}

func (dto GetPoolTypeDeclarationParams) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ID, validation.By(func(any) error { return validation.Validate(string(dto.ID), identityadapter.Required...) })))
}

func (dto GetPoolTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ID, validation.By(func(any) error { return validation.Validate(string(dto.ID), identityadapter.Required...) })))
}
