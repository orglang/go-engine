package core

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DecSpec struct {
	TermName symbol.ADT
	LiabVar termvar.VarSpec
	AssetVars []termvar.VarSpec
}

type DecRec struct {
	TermQN uniqsym.ADT
	TermID identity.ADT
	DescRef descroot.RootRef
	Sig termsig.Rec
}
