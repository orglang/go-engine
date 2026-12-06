package core

import (
	"errors"
	"fmt"
	identity "orglang/go-engine/internal/adt/identity/core"
)

var (
	ErrAlreadyExists             = errors.New("type declaration already exists")
	ErrTypeMissing               = errors.New("type does not exist")
	ErrDecMissing                = errors.New("type has no Declaration")
	ErrDefAlreadyExists          = errors.New("type Definition already exists")
	ErrDefMissing                = errors.New("type has no Definition")
	ErrDefConcurrentModification = errors.New("type Definition changed concurrently")
)

func ErrTypeMissingByID(id identity.ADT) error { return fmt.Errorf("%w: %s", ErrTypeMissing, id) }
