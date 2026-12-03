package adapter

import (
	"context"
	"fmt"

	"entgo.io/ent"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	"orglang/go-engine/internal/pool/ent"
	entdescterm "orglang/go-engine/internal/pool/ent/descterm"
)

func (r *repoEnt) AddDef(ctx context.Context, conn tx.Conn, termID, descID identity.ADT) error {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	_, err := r.client.DescTerm.Query().
		Where(entdescterm.ID(termID.String()), entdescterm.DescID(descID.String()), entdescterm.ExprCkIsNil()).
		Only(ctx)
	if ent.IsNotFound(err) {
		return descterm.ErrTermMissing(termID)
	}
	return err
}

func (r *repoEnt) GetDefByID(ctx context.Context, conn tx.Conn, termID identity.ADT) (descterm.DefRec, error) {
	if termID.IsEmpty() {
		return descterm.DefRec{}, identity.ErrEmpty
	}
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	term, err := r.client.DescTerm.Query().Where(entdescterm.ID(termID.String())).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return descterm.DefRec{}, descterm.ErrTermMissing(termID)
		}
		return descterm.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(term.DescID)
	if err != nil {
		return descterm.DefRec{}, err
	}
	key, err := contkey.ConvertFromInt(term.ExprCk)
	if err != nil {
		return descterm.DefRec{}, err
	}
	return descterm.DefRec{TermID: termID, DescID: descID, ExprCK: key}, nil
}

func (r *repoEnt) SetDefExprCK(ctx context.Context, conn tx.Conn, termID identity.ADT, key contkey.ADT) error {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	updated, err := r.client.DescTerm.Update().
		Where(entdescterm.ID(termID.String()), entdescterm.ExprCkIsNil()).
		SetExprCk(int64(key)).
		Save(ctx)
	if err != nil {
		return err
	}
	if updated == 0 {
		return fmt.Errorf("%w: %s", descterm.ErrDefinitionAlreadyExists, termID)
	}
	return nil
}

var _ descterm.DefRepo = (*repoEnt)(nil)
