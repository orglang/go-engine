package core
import("errors";"fmt";identity "orglang/go-engine/internal/adt/identity/core")
var(ErrAlreadyExists=errors.New("term declaration already exists");ErrTermDoesNotExist=errors.New("proc term does not exist");ErrDefinitionMissing=errors.New("proc term has no Definition");ErrDefinitionAlreadyExists=errors.New("proc term already has a Definition");ErrDecMissing=errors.New("proc term has no Declaration");ErrDefMissing=errors.New("proc term has no Definition"))
func ErrTermMissing(id identity.ADT)error{return fmt.Errorf("%w: %v",ErrTermDoesNotExist,id)}
func DefinitionMissing(id identity.ADT)error{return fmt.Errorf("%w: %v",ErrDefinitionMissing,id)}
