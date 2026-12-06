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

func (dto AnyDescRootRef) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescID, validation.By(func(any) error { return validation.Validate(string(dto.DescID), identityadapter.Required...) })),
		validation.Field(&dto.DescRn, seqnumadapter.Required...),
	)
}

func (dto AnyExecRootRef) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ExecID, validation.By(func(any) error { return validation.Validate(string(dto.ExecID), identityadapter.Required...) })),
		validation.Field(&dto.ExecRn, seqnumadapter.Required...),
	)
}

func (dto AnyTermVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TypeQn, uniqsymadapter.Required...),
	)
}

func (dto AnyEvalVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
	)
}

func (dto AnyTypeVarSpec) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Name, symboladapter.Required...))
}

func (dto AnyEvalSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
		validation.Field(&dto.LiabVar),
		validation.Field(&dto.AssetVars, validation.Length(0, 10), validation.Each()),
	)
}

func (dto PoolStepSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.RootRef),
		validation.Field(&dto.PoolExpr, validation.Required),
	)
}

func (dto PoolCreateDescriptionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.DescNs, uniqsymadapter.Required...))
}

func (dto PoolCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar),
		validation.Field(&dto.AssetVars, validation.Required, validation.Length(1, 10), validation.Each()),
	)
}

func (dto PoolCreateTermDefinitionRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.Spec, validation.Required),
	)
}

func (dto PoolTypeSigSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Vars, validation.Length(0, 10), validation.Each()),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Expr, validation.Required),
	)
}

func (dto PoolTypeModifyTypeDefinitionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Expr, validation.Required))
}

func (dto PoolTermDefinitionSpec) Validate() error {
	switch s := dto.OneOf; s.Type {
	case PoolTermDefAcquireSpecPoolTermDefinitionSpecSum:
		return validatePoolTermDefinitionContinuation(s.PoolTermDefAcquireSpec.CommPh, s.PoolTermDefAcquireSpec.ContExpr)
	case PoolTermDefAcceptSpecPoolTermDefinitionSpecSum:
		return validatePoolTermDefinitionContinuation(s.PoolTermDefAcceptSpec.CommPh, s.PoolTermDefAcceptSpec.ContExpr)
	case PoolTermDefHireSpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefHireSpec,
			validation.Field(&s.PoolTermDefHireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefHireSpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermDefHireSpec.ContExpr, validation.Required),
		)
	case PoolTermDefApplySpecPoolTermDefinitionSpecSum:
		return validation.ValidateStruct(&s.PoolTermDefApplySpec,
			validation.Field(&s.PoolTermDefApplySpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermDefApplySpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermDefApplySpec.ContExpr, validation.Required),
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
		validation.Field(&dto.ContExpr, validation.Required),
	)
}

func (dto PoolTermExprSpec) Validate() error {
	s := dto.OneOf
	switch s.Type {
	case PoolTermAcquireSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermAcquireSpec,
			validation.Field(&s.PoolTermAcquireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermAcquireSpec.ContExpr, validation.Required),
		)
	case PoolTermAcceptSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermAcceptSpec,
			validation.Field(&s.PoolTermAcceptSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermAcceptSpec.ContExpr, validation.Required),
		)
	case PoolTermHireSpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermHireSpec,
			validation.Field(&s.PoolTermHireSpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermHireSpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermHireSpec.ContExpr, validation.Required),
		)
	case PoolTermApplySpecPoolTermExprSpecSum:
		return validation.ValidateStruct(&s.PoolTermApplySpec,
			validation.Field(&s.PoolTermApplySpec.CommPh, symboladapter.Required...),
			validation.Field(&s.PoolTermApplySpec.ProcQn, uniqsymadapter.Required...),
			validation.Field(&s.PoolTermApplySpec.ContExpr, validation.Required),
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
			validation.Field(&s.PoolTermSpawnSpec.ProcDescRef),
			validation.Field(&s.PoolTermSpawnSpec.ProcExecRefs, validation.Required, validation.Length(1, 10), validation.Each()),
		)
	default:
		return validation.Errors{"kind": fmt.Errorf("unsupported pool term expression kind %q", s.Type)}
	}
}

func (dto PoolTypeExprSpec) Validate() error {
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
		return validation.Validate(s.PoolTypeUpSpec.ContExpr, validation.Required)
	case PoolTypeDownSpecPoolTypeExprSpecSum:
		return validation.Validate(s.PoolTypeDownSpec.ContExpr, validation.Required)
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
		validation.Field(&dto.ContExpr, validation.Required),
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
