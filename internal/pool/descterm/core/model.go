package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type TermRef struct {\n\tdescroot.RootRef\n\tTermID identity.ADT\n}\n\ntype DecRec struct {
	TermID  identity.ADT
	TermQN  uniqsym.ADT
	DescRef descroot.RootRef
	SigCK   contkey.ADT
}

type DecSpec struct {
	TermID  identity.ADT
	TermQN  uniqsym.ADT
	DescRef descroot.RootRef
	Sig     termsig.SigRec
}

type DefRec struct {
	TermID identity.ADT
	DescID identity.ADT
	ExprCK contkey.ADT
}

type DefSpec struct {
	TermQN uniqsym.ADT
	Expr   ExprSpec
}
