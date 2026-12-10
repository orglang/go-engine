package api

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	identityadapter "orglang/go-engine/internal/adt/identity/adapter"
	seqnumadapter "orglang/go-engine/internal/adt/seqnum/adapter"
	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
	uniqsymadapter "orglang/go-engine/internal/adt/uniqsym/adapter"
)

var (
	procTermVarsRequired = []validation.Rule{
		validation.Length(0, 10),
		validation.Each(validation.Required),
	}
	poolTermVarsRequired = []validation.Rule{
		validation.Required,
		validation.Length(1, 10),
		validation.Each(validation.Required),
	}
)

func (dto ProcCreateDescriptionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.DescNs, uniqsymadapter.Required...))
}

func (dto PoolCreateDescriptionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.DescNs, uniqsymadapter.Required...))
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.TypeExpr),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Expr),
	)
}

func (dto AnyTermVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TypeQn, uniqsymadapter.Required...),
	)
}

func (dto ProcCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.Required),
		validation.Field(&dto.AssetVars, procTermVarsRequired...),
	)
}

func (dto PoolCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.Required),
		validation.Field(&dto.AssetVars, poolTermVarsRequired...),
	)
}

func (params CreateProcessTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, seqnumadapter.Required...))
}

func (params CreatePoolTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (dto AnyEvalVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, symboladapter.Required...),
		validation.Field(&dto.TermQn, uniqsymadapter.Required...),
	)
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
		validation.Field(&dto.PoolExpr),
	)
}

func (dto AnyExecRootRef) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ExecId, identityadapter.Required...),
		validation.Field(&dto.ExecRn, seqnumadapter.Required...),
	)
}

func (dto AnyDescRootPtr) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.DescId, identityadapter.Required...),
		validation.Field(&dto.DescRn, seqnumadapter.Required...),
	)
}

func (dto AnyTypeVarSpec) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Name, symboladapter.Required...))
}

func (dto PoolTypeSigSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Vars, validation.Length(0, 10), validation.Each()),
	)
}

func (dto ProcTypeSigSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symboladapter.Required...),
		validation.Field(&dto.Vars, validation.Length(0, 10), validation.Each()),
	)
}

func (params CreatePoolTypeDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params CreateProcessTypeDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params CreatePoolTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params CreateProcessTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params ModifyPoolTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params ModifyProcessTypeDefinitionParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (dto PoolTypeModifyTypeDefinitionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.Expr))
}

func (dto ProcTypeModifyTypeDefinitionRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.TypeExpr))
}
