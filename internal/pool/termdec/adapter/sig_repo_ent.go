package adapter

import (
	"context"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	termsigadapter "orglang/go-engine/internal/adt/termsig/adapter"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/lib/tx"
)

func insertTermSig(ctx context.Context, conn tx.Conn, sig termsig.SigRec) error {
	return termsigadapter.Insert(ctx, conn.Pgx, "pool_term_sigs", sig)
}
func selectTermSig(ctx context.Context, conn tx.Conn, key int64) (termsig.SigRec, error) {
	return termsigadapter.Select(ctx, conn.Pgx, "pool_term_sigs", contkey.ADT(key))
}
