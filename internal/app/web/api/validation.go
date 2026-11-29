package api

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	qualifiedNamePattern = regexp.MustCompile(`^[0-9A-Za-z_-]+(\.[0-9A-Za-z_-]+)*package api

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var (
	)
	namePattern          = regexp.MustCompile(`^[0-9A-Za-z_-]+$`)
)

func qualifiedNameRules() []validation.Rule {
	return []validation.Rule{
		validation.Required,
		validation.Length(1, 512),
		validation.Match(qualifiedNamePattern),
	}
}

func nameRules() []validation.Rule {
	return []validation.Rule{
		validation.Required,
		validation.Length(1, 256),
		validation.Match(namePattern),
	}
}

func (dto ProcCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, qualifiedNameRules()...),
	)
}

func (dto PoolCreateProgramRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.ProgNs, qualifiedNameRules()...),
	)
}

func (dto ProcTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.Name, nameRules()...),
	)
}

func (dto PoolTypeDefSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.Name, nameRules()...),
	)
}
