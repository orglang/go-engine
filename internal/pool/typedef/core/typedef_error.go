package core

import (
	"fmt"

	"orglang/go-engine/internal/adt/contkey"
)

func ErrMissingInEnv(want contkey.ADT) error {
	return fmt.Errorf("expr missing in env: %v", want)
}
