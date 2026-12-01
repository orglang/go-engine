package termvar

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

// human-readable specification of term variable
// человекочитаемая спецификация переменной терма
type VarSpec struct {
	// channel placeholder (aka variable name)
	ChnlPH symbol.ADT
	// type qualified name (aka variable type)
	TypeQN uniqsym.ADT
}

// machine-readable record of term variable
// машиночитаемая запись переменной терма
type VarRec struct {
	TypeID identity.ADT
	ChnlPH symbol.ADT
	ExprCK contkey.ADT
}
