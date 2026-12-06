package core

import (
	"orglang/go-engine/internal/adt/symbol"
	pooldesctype "orglang/go-engine/internal/pool/desctype/core"
	procdesctype "orglang/go-engine/internal/proc/desctype/core"
)

type PoolTypeSpec struct {
	TypeName symbol.ADT
	TypeExpr pooldesctype.ExprSpec
}
type ProcTypeSpec struct {
	TypeName symbol.ADT
	TypeExpr procdesctype.ExprSpec
}
type Spec struct {
	Pools []PoolTypeSpec
	Procs []ProcTypeSpec
}
