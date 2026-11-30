package adapter

import validation "github.com/go-ozzo/ozzo-validation/v4"

// Required validates a positive sequence number.
var Required = []validation.Rule{
	validation.Required,
	validation.Min(int64(1)),
}
