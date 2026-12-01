package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

type DefSpec struct {
	TermQN uniqsym.ADT
	Expr   ExprSpec
}

type DefRec struct {
	TermID identity.ADT
	DescID identity.ADT
	Expr   ExprSpec
	ExprCK contkey.ADT
}
