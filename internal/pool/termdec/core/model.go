package core

import (
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	"orglang/go-engine/internal/adt/termvar"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

type DecSpec struct {
	TermName  symbol.ADT
	LiabVar   termvar.VarSpec
	AssetVars []termvar.VarSpec
}

type DecRec struct {
	TermQN    uniqsym.ADT
	TermID    identity.ADT
	DescRef   descroot.RootRef
	LiabVar   termvar.VarRec
	AssetVars []termvar.VarRec
}
