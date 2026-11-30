package core

import (
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
)

func ErrMissingInEnv(want contkey.ADT) error {
	return fmt.Errorf("expr missing in env: %v", want)
}
