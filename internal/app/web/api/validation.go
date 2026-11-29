package api

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// These rules mirror the TypeSpec constraints at the HTTP boundary. The current
// oapi-codegen server does not enforce OpenAPI string constraints while binding,
// so keep runtime checks here until generated runtime validation is available.
var (
	qualifiedNamePattern = regexp.MustCompile(`^[0-9A-Za-z_-]+(\.[0-9A-Za-z_-]+)*$`)
	namePattern          = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)

	qualifiedNameRules = []validation.Rule{
		validation.Required,
		validation.Length(1, 512),
		validation.Match(qualifiedNamePattern),
	}
	nameRules = []validation.Rule{
		validation.Required,
		validation.Length(1, 128),
		validation.Match(namePattern),
	}
)

func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, qualifiedNameRules...),
	)
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, qualifiedNameRules...),
	)
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, nameRules...),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeName, nameRules...),
	)
}
