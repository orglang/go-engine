package progroot

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrDoesNotExist           = errors.New("program does not exist")
	ErrConcurrentModification = errors.New("program was concurrently modified")
)

func DoesNotExist(id identity.ADT) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, id)
}
