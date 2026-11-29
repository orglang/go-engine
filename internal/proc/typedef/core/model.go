package core

import (
	"orglang/go-engine/internal/adt/contkey"
	"orglang/go-engine/internal/adt/identity"
	"orglang/go-engine/internal/adt/progroot"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

// DefSpec describes a Type Definition to be created in a Program.
type DefSpec struct {
	TypeName symbol.ADT
	TypeExpr ExprSpec
}

// StoredDefSpec describes a persisted Type Definition using its fully qualified name.
type StoredDefSpec struct {
	TypeQN   uniqsym.ADT
	TypeExpr ExprSpec
}

type DefRec struct {
	TypeQN  uniqsym.ADT
	TypeID  identity.ADT
	ProgRef progroot.RootRef
	ExprCK  contkey.ADT
}

type DefSnap struct {
	TypeID  identity.ADT
	ProgRef progroot.RootRef
	DefSpec StoredDefSpec
}

type Context struct {
	Assets map[symbol.ADT]ExprRec
	Liabs  map[symbol.ADT]ExprRec
}
