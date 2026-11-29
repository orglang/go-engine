package uniqsym

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var rules = []validation.Rule{
	validation.Required,
	validation.Length(1, 512),
	validation.Match(regexp.MustCompile(`^[0-9A-Za-z_-]+(\.[0-9A-Za-z_-]+)*$`)),
}

// Validate checks whether the qualified symbol is valid.
func (a ADT) Validate() error {
	if a == empty {
		return validation.Validate("", rules...)
	}
	return validation.Validate(ConvertToString(a), rules...)
}
