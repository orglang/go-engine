package core

import (
	"context"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

// API exposes Type Declaration operations. Definition operations are added to
// this same boundary as the existing Type Definition lifecycle is migrated.
type API interface {
	CreateDec(context.Context, descroot.RootRef, typesig.SigSpec) (TypeRef, error)
	RetrieveDecByID(context.Context, identity.ADT) (DecRec, error)
	RetrieveDecByQN(context.Context, uniqsym.ADT) (DecRec, error)
	RetrieveDecsByIDs(context.Context, []identity.ADT) ([]DecRec, error)
}

type DecRepo interface {
	SaveDec(context.Context, tx.Conn, DecRec) error
	GetDecByRef(context.Context, tx.Conn, TypeRef) (DecRec, error)
	GetDecByQN(context.Context, tx.Conn, uniqsym.ADT) (DecRec, error)
	GetDecsByIDs(context.Context, tx.Conn, []identity.ADT) ([]DecRec, error)
}

type SigRepo interface {
	AddSig(context.Context, tx.Conn, contkey.ADT, typesig.SigRec) error
	GetSigByCK(context.Context, tx.Conn, contkey.ADT) (typesig.SigRec, error)
}
