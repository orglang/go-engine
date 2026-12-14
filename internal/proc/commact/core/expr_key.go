package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
)

// DataExprContentKey hashes an inline data value with its type discriminator.
func DataExprContentKey(value symbol.ADT) (contkey.ADT, []byte, error) {
	return contkey.HashJSON(map[string]any{"kind": "data", "data_expr": string(value)})
}

// PatExprContentKey hashes an inline match pattern with its type discriminator.
func PatExprContentKey(value symbol.ADT) (contkey.ADT, []byte, error) {
	return contkey.HashJSON(map[string]any{"kind": "pattern", "pat_expr": string(value)})
}

// ExprContentKey hashes the process expression model used by the runtime.
func ExprContentKey(spec ExprSpec) (contkey.ADT, []byte, error) {
	if err := validateExprSpec(spec); err != nil {
		return contkey.Zero, nil, err
	}
	return contkey.HashJSON(spec)
}
