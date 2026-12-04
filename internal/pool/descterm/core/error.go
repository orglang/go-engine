package core

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrAlreadyExists           = errors.New("term declaration already exists")
	ErrTermDoesNotExist        = errors.New("pool term does not exist")
	ErrDefinitionMissing       = errors.New("pool term has no Definition")
	ErrDefinitionAlreadyExists = errors.New("pool term already has a Definition")
)

func ErrTermMissing(id identity.ADT) error    { return fmt.Errorf("%w: %v", ErrTermDoesNotExist, id) }
func DefinitionMissing(id identity.ADT) error { return fmt.Errorf("%w: %v", ErrDefinitionMissing, id)
	ErrDecMissing = errors.New("term has no Declaration")
	ErrDefMissing = errors.New("term has no Definition") }
