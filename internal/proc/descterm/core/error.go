package core
import("errors";"fmt";identity "orglang/go-engine/internal/adt/identity/core")
var(ErrAlreadyExists=errors.New("term declaration already exists");ErrTermDoesNotExist=errors.New("process term does not exist");ErrDefinitionMissing=errors.New("process term has no Definition");ErrDefinitionAlreadyExists=errors.New("process term already has a Definition");ErrDecMissing=errors.New("process term has no Declaration");ErrDefMissing=ErrDefinitionMissing)
func ErrTermMissing(id identity.ADT)error{return fmt.Errorf("%w: %v",ErrTermDoesNotExist,id)}
func DefinitionMissing(id identity.ADT)error{return fmt.Errorf("%w: %v",ErrDefinitionMissing,id)}
