package core

import (
	"orglang/go-engine/internal/adt/descroot"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/termvar"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DecSpec = termsig.Spec

type DecRec struct {
	TermID identity.ADT
	DescRef descroot.RootRef
	TermQN uniqsym.ADT
	SigCK contkey.ADT
	SigRec termsig.Rec
}

// DecSnap is the expanded read model retained for the existing API shape.
type DecSnap struct {
	TermID identity.ADT
	DescRef descroot.RootRef
	LiabVar termvar.VarRec
	AssetVars []termvar.VarRec
}
