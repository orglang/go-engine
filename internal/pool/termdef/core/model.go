package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DefSpec struct {
	TermQN uniqsym.ADT
	Expr   ExprSpec
}

type DefRec struct {
	TermID identity.ADT
	Expr   ExprSpec
}
