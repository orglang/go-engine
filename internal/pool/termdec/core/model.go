package core

import (
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
)

type DecSpec struct {
	TermName  symbol.ADT
	LiabVar   termvar.VarSpec
	AssetVars []termvar.VarSpec
}

type DecRec struct {
	TermQN    uniqsym.ADT
	TermID    identity.ADT
	ProgRef   progroot.RootRef
	LiabVar   termvar.VarRec
	AssetVars []termvar.VarRec
}
