package api

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// These DTO checks enforce TypeSpec constraints that oapi-codegen does not
// enforce while binding. Reusable field rules are owned by their Value Objects.
func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, uniqsym.Required...),
	)
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, uniqsym.Required...),
	)
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symbol.Required...),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, symbol.Required...),
	)
}
