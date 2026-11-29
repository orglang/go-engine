package api

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// API contract validation is explicit and independent of checks performed by
// generated binding. Reusable field rules are owned by their Value Objects.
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
