package core

import (
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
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

func ErrMissingInCtx(want symbol.ADT) error     { return fmt.Errorf("root missing in ctx: %v", want) }
func ErrMissingInEnv(want contkey.ADT) error    { return fmt.Errorf("expr missing in env: %v", want) }
func ErrSymMissingInEnv(want uniqsym.ADT) error { return fmt.Errorf("root missing in env: %v", want) }
func ErrPolarityUnexpected(got ExprRec) error {
	return fmt.Errorf("root polarity unexpected: %v", got.Pol())
}
func ErrPolarityMismatch(a, b ExprRec) error {
	return fmt.Errorf("root polarity mismatch: %v != %v", a.Pol(), b.Pol())
}
