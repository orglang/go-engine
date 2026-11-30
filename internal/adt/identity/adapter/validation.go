package adapter

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"

	"orglang/go-engine/internal/adt/identity"
)

// Required validates a non-empty xid identity string.
var Required = []validation.Rule{
	validation.By(func(value interface{}) error {
		s, ok := value.(string)
		if !ok {
			return validation.ErrInvalid
		}
		id, err := identity.ConvertFromString(s)
		if err != nil {
			return err
		}
		if id.IsEmpty() {
			return identity.ErrEmpty
		}
		return nil
	}),
}
