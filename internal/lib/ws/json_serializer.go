package ws

import (
	"encoding/json"
	"io"

	jsonv2 "encoding/json/v2"
	"encoding/json/jsontext"

	"github.com/labstack/echo/v5"
)

// jsonSerializer implements Echo's JSONSerializer with encoding/json/v2.
type jsonSerializer struct{}

// Serialize writes a JSON response, retaining encoding/json's wire-format
// compatibility while using the v2 encoder.
func (jsonSerializer) Serialize(c *echo.Context, target any, indent string) error {
	opts := []json.Options{
		json.DefaultOptionsV1(),
		jsontext.AllowDuplicateNames(false),
	}
	if indent != "" {
		opts = append(opts, jsontext.WithIndent(indent))
	}

	data, err := jsonv2.Marshal(target, opts...)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = c.Response().Write(data)
	return err
}

// Deserialize reads and validates exactly one JSON value. Duplicate object
// names are rejected by the v2 tokenizer before custom unmarshaling (including
// json.RawMessage fields) can hide nested input from validation.
func (jsonSerializer) Deserialize(c *echo.Context, target any) error {
	data, err := io.ReadAll(c.Request().Body)
	if err != nil {
		if echo.StatusCode(err) != 0 {
			return err
		}
		return echo.ErrBadRequest.Wrap(err)
	}

	if err := jsonv2.Unmarshal(data, target, json.DefaultOptionsV1(), jsontext.AllowDuplicateNames(false)); err != nil {
		return echo.ErrBadRequest.Wrap(err)
	}
	return nil
}
