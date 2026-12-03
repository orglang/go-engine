package core

import (
	"orglang/go-engine/internal/adt/descroot"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DecSpec = termsig.Spec

type DecRec struct {
	TermQN uniqsym.ADT
	TermID identity.ADT
	DescRef descroot.RootRef
	SigCK contkey.ADT
	SigRec termsig.Rec
}
