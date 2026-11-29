package progroot

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/identity"
)

var (
	ErrDoesNotExist           = errors.New("program does not exist")
	ErrConcurrentModification = errors.New("program was concurrently modified")
)

func DoesNotExist(id identity.ADT) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, id)
}
