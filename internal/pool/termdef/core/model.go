package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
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
