package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/symbol"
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

type DecRec struct {
	TermRef
	TermQN uniqsym.ADT
	SigCK  contkey.ADT
}

type DecSpec struct{ Sig termsig.SigSpec }

type DefRec struct {
	TermRef
	TermQN uniqsym.ADT
	ExprCK contkey.ADT
}

// DefSpec is the self-contained Term Definition input.
type DefSpec struct {
	TermName symbol.ADT
	TermExpr ExprSpec
}
