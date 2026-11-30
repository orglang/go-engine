package core

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrTermDoesNotExist        = errors.New("process term does not exist")
	ErrDefinitionMissing       = errors.New("process term has no Definition")
	ErrDefinitionAlreadyExists = errors.New("process term already has a Definition")
)

func ErrTermMissing(termID identity.ADT) error {
	return fmt.Errorf("%w: %v", ErrTermDoesNotExist, termID)
}

func DefinitionMissing(termID identity.ADT) error {
	return fmt.Errorf("%w: %v", ErrDefinitionMissing, termID)
}
