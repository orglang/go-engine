package core

import (
	"errors"
	"fmt"
	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrAlreadyExists           = errors.New("term declaration already exists")
	ErrTermMissing             = errors.New("pool term does not exist")
	ErrDefinitionMissing       = errors.New("pool term has no Definition")
	ErrDefMissing              = ErrDefinitionMissing
	ErrDefAlreadyExists        = errors.New("pool term already has a Definition")
	ErrDefinitionAlreadyExists = ErrDefAlreadyExists
	ErrDecMissing              = errors.New("pool term has no Declaration")
)

func ErrTermMissingByID(id identity.ADT) error { return fmt.Errorf("%w: %v", ErrTermMissing, id) }
func DefinitionMissing(id identity.ADT) error  { return fmt.Errorf("%w: %v", ErrDefinitionMissing, id) }
