package core

import (
	"errors"
	"fmt"

	"orglang/go-engine/internal/adt/uniqsym"
)

var (
	ErrSelfReference             = errors.New("description cannot import itself")
	ErrDoesNotExist              = errors.New("description import does not exist")
	ErrImporteeNamespaceMismatch = errors.New("resolved Description namespace does not match import specification")
)

func DoesNotExist(aliasQN uniqsym.ADT) error {
	return fmt.Errorf("%w: %s", ErrDoesNotExist, uniqsym.ConvertToString(aliasQN))
}
