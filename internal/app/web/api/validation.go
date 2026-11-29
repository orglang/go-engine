package api

import (
	"io"

	jsonv2 "encoding/json/v2"

	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var qualifiedNamePattern = regexp.MustCompile(`^[0-9A-Za-z_]+(\.[0-9A-Za-z_]+)*$`)

// DecodeJSON decodes a request body using the strict JSON v2 defaults.
// In particular, duplicate object member names are rejected.
func DecodeJSON(reader io.Reader, dst any) error {
	return jsonv2.UnmarshalRead(reader, dst)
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
