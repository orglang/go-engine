package core

import (
	"errors"
	"fmt"
	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrAlreadyExists             = errors.New("term declaration already exists")
	ErrTermMissing               = errors.New("pool term does not exist")
	ErrDefMissing                = errors.New("pool term has no Definition")
	ErrDefAlreadyExists          = errors.New("pool term already has a Definition")
	ErrDefConcurrentModification = errors.New("pool term Definition changed concurrently")
	ErrDecMissing                = errors.New("pool term has no Declaration")
)

func ErrTermMissingByID(id identity.ADT) error { return fmt.Errorf("%w: %v", ErrTermMissing, id) }
func DefMissing(id identity.ADT) error         { return fmt.Errorf("%w: %v", ErrDefMissing, id) }
