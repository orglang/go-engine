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
	TermID    identity.ADT
	ProgRef   progroot.RootRef
	TermQN    uniqsym.ADT
	LiabVar   termvar.VarRec
	AssetVars []termvar.VarRec
}

type DecSnap struct {
	TermID    identity.ADT
	ProgRef   progroot.RootRef
	LiabVar   termvar.VarRec
	AssetVars []termvar.VarRec
}
