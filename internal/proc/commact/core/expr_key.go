package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
)

// ExprContentKey hashes the process expression model used by the runtime.
func ExprContentKey(spec ExprSpec) (contkey.ADT, []byte, error) {
	if err := validateExprSpec(spec); err != nil {
		return contkey.Zero, nil, err
	}
	return contkey.HashJSON(spec)
}
