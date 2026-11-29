package symbol

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var rules = []validation.Rule{
	validation.Required,
	validation.Length(1, 128),
	validation.Match(regexp.MustCompile(`^[0-9A-Za-z_-]+$`)),
}

// Validate checks whether the symbol is a valid local identifier.
func (a ADT) Validate() error {
	return validation.Validate(string(a), rules...)
}
