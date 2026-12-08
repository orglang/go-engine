package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	identity contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func (r *repoPgx) SaveDef(ctx context.Context, conn tx.Conn, rec descterm.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, saveDef, int64(rec.ExprCK), rec.TermID.String(), rec.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("term %s was not available for Definition save", rec.TermID)
	}
	return nil
}

func (r *repoPgx) SetDef(ctx context.Context, conn tx.Conn, rec descterm.DefRec, expected contkey.ADT) error {
	tag, err := conn.Pgx.Exec(ctx, setDef, int64(rec.ExprCK), rec.TermID.String(), rec.DescID.String(), int64(expected))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return descterm.ErrDefConcurrentModification
	}
	return nil
}

func (r *repoPgx) GetDefByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.DefRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.DefRec{}, identity.ErrEmpty
	}
	row, err := db.QueryOne[defRow](ctx, conn, selectDefByID, ref.TermID.String())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.DefRec{}, err
	}
	if !ref.DescID.IsEmpty() {
		descID, convErr := identity.ConvertFromString(row.DescID)
		if convErr != nil {
			return descterm.DefRec{}, convErr
		}
		if descID != ref.DescID {
			return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
	}
	if !row.ExprCK.Valid {
		return descterm.DefRec{}, fmt.Errorf("%w: %s", descterm.ErrDefMissing, ref.TermID)
	}
	return DataToDefRec(row)
}

var _ descterm.DefRepo = (*repoPgx)(nil)
