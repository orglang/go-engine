package api

import (
	"errors"
	"fmt"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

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

func (dto AnyTermVarSpec) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.CommPh, validation.Required),
		validation.Field(&dto.TypeQn, qualifiedNameRules...),
	)
}

func validateTermAssetVars(value interface{}) error {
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
		validation.Field(&dto.TermQn, qualifiedNameRules...),
		validation.Field(&dto.LiabVar, validation.By(func(interface{}) error {
			return dto.LiabVar.Validate()
		})),
		validation.Field(&dto.AssetVars, validation.By(validateTermAssetVars)),
	)
}

func (dto PoolCreateTermDeclarationRequest) Validate() error {
	return validation.ValidateStruct(&dto,
		validation.Field(&dto.TermQn, qualifiedNameRules...),
		validation.Field(&dto.LiabVar, validation.By(func(interface{}) error {
			return dto.LiabVar.Validate()
		})),
		validation.Field(&dto.AssetVars, validation.By(validateTermAssetVars)),
	)
}
