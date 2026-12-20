package core

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
)

var (
	ErrDoesNotExist           = errors.New("agency does not exist")
	ErrConcurrentModification = errors.New("agency was concurrently modified")
	ErrAlreadyExists          = errors.New("agency symbolic name already exists")
)

// DoesNotExist wraps ErrDoesNotExist with the unresolved Agency key.
func DoesNotExist(key string) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, key)
}

// AlreadyExists wraps ErrAlreadyExists with the conflicting symbolic name.
func AlreadyExists(name symbol.ADT) error {
	return fmt.Errorf("%w: %s", ErrAlreadyExists, symbol.ConvertToString(name))
}

// IdentityDoesNotExist creates a missing-aggregate error for an ID lookup.
func IdentityDoesNotExist(id identity.ADT) error {
	return DoesNotExist(id.String())
}
