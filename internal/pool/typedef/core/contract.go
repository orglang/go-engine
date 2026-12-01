package core

import (
	"context"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
	"orglang/go-engine/internal/lib/tx"
)

type API interface {
	CreateDescription(context.Context, uniqsym.ADT) (descroot.RootRef, error)
	CreateTypeDefinition(context.Context, descroot.RootRef, DefSpec) (identity.ADT, descroot.RootRef, error)
}

type Repo interface {
	AddRec(context.Context, tx.Conn, DefRec) error
	GetRecsByQNs(context.Context, tx.Conn, []uniqsym.ADT) (map[uniqsym.ADT]DefRec, error)
	GetTypeMap(context.Context, tx.Conn, map[symbol.ADT]contkey.ADT) (map[symbol.ADT]ExprRec, error)
}
