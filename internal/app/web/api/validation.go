package api

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var qualifiedNamePattern = regexp.MustCompile(`^[0-9A-Za-z_-]+(\.[0-9A-Za-z_-]+)*$`)

func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeQn,
			validation.Required,
			validation.Length(1, 512),
			validation.Match(qualifiedNamePattern),
		),
	)
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeQn,
			validation.Required,
			validation.Length(1, 512),
			validation.Match(qualifiedNamePattern),
		),
	)
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TypeQn,
			validation.Required,
			validation.Length(1, 512),
			validation.Match(qualifiedNamePattern),
		),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.Qn,
			validation.Required,
			validation.Length(1, 512),
			validation.Match(qualifiedNamePattern),
		),
	)
}
