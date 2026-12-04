package core

import (
	"errors"
	"fmt"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
)

var (
	ErrAlreadyExists           = errors.New("term declaration already exists")
	ErrTermMissing             = errors.New("process term does not exist")
	ErrDefinitionMissing       = errors.New("process term has no Definition")
	ErrDefMissing              = ErrDefinitionMissing
	ErrDefAlreadyExists        = errors.New("process term already has a Definition")
	ErrDefinitionAlreadyExists = ErrDefAlreadyExists
	ErrDecMissing              = errors.New("process term has no Declaration")
)

func ErrTermMissingByID(id identity.ADT) error   { return fmt.Errorf("%w: %v", ErrTermMissing, id) }
func DefinitionMissing(id identity.ADT) error    { return fmt.Errorf("%w: %v", ErrDefinitionMissing, id) }
func ErrRootMissingInEnv(rid identity.ADT) error { return fmt.Errorf("root missing in env: %v", rid) }
func ErrDoesNotExist(want identity.ADT) error    { return fmt.Errorf("rec doesn't exist: %v", want) }
func ErrMissingInCfg(want symbol.ADT) error      { return fmt.Errorf("channel missing in cfg: %v", want) }
func ErrMissingInCfg2(want identity.ADT) error   { return fmt.Errorf("channel missing in cfg: %v", want) }
func ErrMissingInCtx(want symbol.ADT) error      { return fmt.Errorf("channel missing in ctx: %v", want) }
