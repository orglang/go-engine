package api

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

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

func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ProgNs, uniqsymadapter.Required...))
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.ProgNs, uniqsymadapter.Required...))
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...))
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto, validation.Field(&dto.TypeName, symboladapter.Required...))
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
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}

func (params CreatePoolTermDeclarationParams) Validate() error {
	return validation.ValidateStruct(&params, validation.Field(&params.Rn, validation.Required, validation.Min(int64(1))))
}
