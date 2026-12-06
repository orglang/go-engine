package typevar

import "orglang/go-engine/internal/adt/symbol"

// VarSpec is the symbolic specification of a type-signature variable.
type VarSpec struct {
	Name symbol.ADT
}

// VarRec is the immutable record of a type-signature variable.
type VarRec struct {
	Name symbol.ADT
}
