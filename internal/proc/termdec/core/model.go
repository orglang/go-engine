package core

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DecSpec struct {
	TermName symbol.ADT
	LiabVar termvar.VarSpec
	AssetVars []termvar.VarSpec
}

type DecRec struct {
	TermID identity.ADT
	DescRef descroot.RootRef
	TermQN uniqsym.ADT
	Sig core.Rec
}

type DecSnap struct {
	TermID identity.ADT
	DescRef descroot.RootRef
	Sig core.Rec
}
