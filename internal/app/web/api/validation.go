package api

import (
	"errors"
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	symboladapter "orglang/go-engine/internal/adt/symbol/adapter"
	uniqsymadapter "orglang/go-engine/internal/adt/uniqsym/adapter"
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
		validation.Field(&dto.CommPh, validation.Required),
		validation.Field(&dto.TypeQn, uniqsymadapter.Required...),
	)
}
func validateTermAssetVars(value any) error {
	variables, ok := value.([]AnyTermVarSpec)
	if !ok || variables == nil {
		return errors.New("asset_vars must be present")
	}
	for i, variable := range variables {
		if err := variable.Validate(); err != nil {
			return fmt.Errorf("asset_vars[%d]: %w", i, err)
		}
	}
	return nil
}
func (dto ProcCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.By(func(any) error { return dto.LiabVar.Validate() })),
		validation.Field(&dto.AssetVars, validation.By(validateTermAssetVars)),
	)
}
func (dto PoolCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermName, symboladapter.Required...),
		validation.Field(&dto.LiabVar, validation.By(func(any) error { return dto.LiabVar.Validate() })),
		validation.Field(&dto.AssetVars, validation.By(validateTermAssetVars)),
	)
}
