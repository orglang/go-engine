package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

// DefSpec describes a Type Definition to be created in a Description.
type DefSpec struct {
	TypeName symbol.ADT
	TypeExpr ExprSpec
}

type DefRec struct {
	TypeQN  uniqsym.ADT
	TypeID  identity.ADT
	DescRef descroot.RootRef
	ExprCK  contkey.ADT
}

type DefSnap struct {
	TypeID  identity.ADT
	DescRef descroot.RootRef
	DefSpec DefSpec
}

type Context struct {
	Assets map[symbol.ADT]ExprRec
	Liabs  map[symbol.ADT]ExprRec
}
