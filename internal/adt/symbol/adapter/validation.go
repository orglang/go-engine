package adapter

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var Optional = []validation.Rule{
	validation.Length(1, 128),
	validation.Match(regexp.MustCompile(`^[0-9A-Za-z_-]+$`)),
}

var Required = append(Optional, validation.Required)
