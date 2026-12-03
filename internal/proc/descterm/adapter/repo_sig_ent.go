package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/lib/tx"
)

func (r *repoEnt) AddSig(ctx context.Context, conn tx.Conn, key contkey.ADT, sig termsig.SigRec) error {
	return insertSignature(ctx, conn, key, sig)
}

func (r *repoEnt) GetSigByCK(ctx context.Context, conn tx.Conn, key contkey.ADT) (termsig.SigRec, error) {
	return selectSignature(ctx, conn, key)
}


