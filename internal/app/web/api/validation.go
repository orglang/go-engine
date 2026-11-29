package api

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

var qualifiedNamePattern = regexp.MustCompile(`^[0-9A-Za-z_]+(\.[0-9A-Za-z_]+)*$`)

// DecodeJSON decodes a request body using strict JSON syntax and v2 semantics.
// The syntax pass rejects duplicate names even inside generated raw-message unions.
func DecodeJSON(reader io.Reader, dst any) error {
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	decoder := jsontext.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.ReadValue(); err != nil {
		return err
	}
	if _, err := decoder.ReadValue(); err == nil {
		return errors.New("multiple JSON values")
	} else if !errors.Is(err, io.EOF) {
		return err
	}

	return jsonv2.Unmarshal(data, dst)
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
