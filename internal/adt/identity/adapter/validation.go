package adapter

import (
	"errors"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	identity "orglang/go-engine/internal/adt/identity/core"
)

// Required validates a non-empty xid identity string.
var Required = []validation.Rule{
	validation.By(func(value any) error {
		s, ok := value.(string)
		if !ok {
			return errors.New("must be a valid identity")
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
