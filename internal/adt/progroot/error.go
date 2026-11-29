package progroot

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/identity"
)

var ErrDoesNotExist = errors.New("Program does not exist")

func DoesNotExist(id identity.ADT) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, id)
}
