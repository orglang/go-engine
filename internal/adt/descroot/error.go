package descroot

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrDoesNotExist           = errors.New("description does not exist")
	ErrConcurrentModification = errors.New("description was concurrently modified")
)

func DoesNotExist(id identity.ADT) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, id)
}
