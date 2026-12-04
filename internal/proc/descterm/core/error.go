package core

import (
	"errors"
	"fmt"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
)

var (
	ErrAlreadyExists           = errors.New("term declaration already exists")
	ErrTermDoesNotExist        = errors.New("process term does not exist")
	ErrDefinitionMissing       = errors.New("process term has no Definition")
	ErrDefinitionAlreadyExists = errors.New("process term already has a Definition")
)

func ErrTermMissing(id identity.ADT) error    { return fmt.Errorf("%w: %v", ErrTermDoesNotExist, id) }
func DefinitionMissing(id identity.ADT) error { return fmt.Errorf("%w: %v", ErrDefinitionMissing, id) }

func ErrRootMissingInEnv(rid identity.ADT) error { return fmt.Errorf("root missing in env: %v", rid) }
func ErrDoesNotExist(want identity.ADT) error    { return fmt.Errorf("rec doesn't exist: %v", want) }
func ErrMissingInCfg(want symbol.ADT) error      { return fmt.Errorf("channel missing in cfg: %v", want) }
func ErrMissingInCfg2(want identity.ADT) error   { return fmt.Errorf("channel missing in cfg: %v", want) }
func ErrMissingInCtx(want symbol.ADT) error      { return fmt.Errorf("channel missing in ctx: %v", want)
	ErrDecMissing = errors.New("term has no Declaration")
	ErrDefMissing = errors.New("term has no Definition") }
