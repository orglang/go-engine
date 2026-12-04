package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type TermRef struct {
	descroot.RootRef
	TermID identity.ADT
}

type TermRec struct {
	TermRef
	TermQN uniqsym.ADT
	SigCK  option.ADT[contkey.ADT]
	ExprCK option.ADT[contkey.ADT]
}

type DecRec struct{ SigCK contkey.ADT }

type DecSpec struct {
	TermRef
	TermQN uniqsym.ADT
	Sig    termsig.SigRec
}

type DefRec struct{ ExprCK contkey.ADT }

type DefSpec struct {
	TermRef
	TermQN uniqsym.ADT
	Expr   ExprSpec
}
