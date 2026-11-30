package core

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrTermDoesNotExist        = errors.New("pool term does not exist")
	ErrDefinitionMissing       = errors.New("pool term has no Definition")
	ErrDefinitionAlreadyExists = errors.New("pool term already has a Definition")
)

func ErrTermMissing(termID identity.ADT) error {
	return fmt.Errorf("%w: %v", ErrTermDoesNotExist, termID)
}

func DefinitionMissing(termID identity.ADT) error {
	return fmt.Errorf("%w: %v", ErrDefinitionMissing, termID)
}
