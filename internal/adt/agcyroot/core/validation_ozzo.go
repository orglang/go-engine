package core

import validation "github.com/go-ozzo/ozzo-validation/v4"

// Validate checks the required Agency symbolic name.
func (spec RootSpec) Validate() error {
	return validation.ValidateStruct(&spec,
		validation.Field(&spec.AgcySN, validation.Required),
	)
}
