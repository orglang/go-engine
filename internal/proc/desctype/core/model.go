package core

import (
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

// TypePtr identifies a logical Type in a particular Description.
type TypePtr struct {
	descroot.RootPtr
	TypeID identity.ADT
}

// TypeRec is the persisted association between a logical Type and its
// independently immutable Declaration and Definition content.
type TypeRec struct {
	TypePtr
	TypeQN uniqsym.ADT
	SigCK  option.ADT[contkey.ADT]
	ExprCK option.ADT[contkey.ADT]
}

// DecRec is the declaration record. Its signature is stored separately by SigCK.
type DecRec struct {
	TypePtr
	TypeQN uniqsym.ADT
	SigCK  contkey.ADT
}

// DecSpec is the symbolic Type Declaration input.
type DecSpec struct {
	Sig typesig.SigSpec
}

// DecSnap is a declaration together with its resolved, immutable signature.
type DecSnap struct {
	DecRec
	Sig typesig.SigRec
}

// ExprSpec is the Type Definition expression input.

// DefRec is a Type Definition record; ExprCK identifies its immutable expression.
type DefRec struct {
	TypePtr
	TypeQN uniqsym.ADT
	ExprCK contkey.ADT
}

// DefSpec is the self-contained Type Definition input.
type DefSpec struct {
	TypeName symbol.ADT
	TypeExpr ExprSpec
}

// DefSnap combines the definition identity with its symbolic expression.
type DefSnap struct {
	DefRec
	TypeExpr ExprSpec
}
