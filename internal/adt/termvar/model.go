package termvar

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
)

// human-readable specification of term variable
// человекочитаемая спецификация переменной терма
type VarSpec struct {
	// channel placeholder (aka variable name)
	ChnlPH symbol.ADT
	// Type name, optionally qualified by an imported Description alias.
	TypeQN qualsym.ADT
}

// machine-readable record of term variable
// машиночитаемая запись переменной терма
type VarRec struct {
	TypeID identity.ADT
	ChnlPH symbol.ADT
	ExprCK contkey.ADT
}
