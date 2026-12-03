package adapter

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

type defDTO struct {
	TermID string `db:"term_id"`
	DescID string `db:"desc_id"`
	ExprCK int64  `db:"expr_ck"`
}

// AddDef initializes the Definition slot. The current schema stores that slot as
// the nullable expr_ck column on the declaration row, which DecRepo.AddDec creates.
func (r *repoEnt) AddDef(ctx context.Context, conn tx.Conn, termID, descID identity.ADT) error {
	const query = `
SELECT EXISTS (
    SELECT 1
    FROM proc_desc_terms
    WHERE term_id = $1
      AND desc_id = $2
      AND expr_ck IS NULL
)
`
	rows, err := conn.Pgx.Query(ctx, query, termID.String(), descID.String())
	if err != nil {
		return err
	}
	defer rows.Close()
	exists, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[bool])
	if err != nil {
		return err
	}
	if !exists {
		return descterm.ErrTermMissing(termID)
	}
	return nil
}

func (r *repoEnt) GetDefByID(ctx context.Context, conn tx.Conn, termID identity.ADT) (descterm.DefRec, error) {
	if termID.IsEmpty() {
		return descterm.DefRec{}, identity.ErrEmpty
	}
	rows, err := conn.Pgx.Query(ctx, `SELECT term_id, desc_id, COALESCE(expr_ck, 0) AS expr_ck FROM proc_desc_terms WHERE term_id = $1`, termID.String())
	if err != nil {
		return descterm.DefRec{}, err
	}
	defer rows.Close()
	dto, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[defDTO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DefRec{}, descterm.ErrTermMissing(termID)
		}
		return descterm.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(dto.DescID)
	if err != nil {
		return descterm.DefRec{}, err
	}
	key, err := contkey.ConvertFromInt(dto.ExprCK)
	if err != nil {
		return descterm.DefRec{}, err
	}
	return descterm.DefRec{TermID: termID, DescID: descID, ExprCK: key}, nil
}

func (r *repoEnt) SetDefExprCK(ctx context.Context, conn tx.Conn, termID identity.ADT, key contkey.ADT) error {
	result, err := conn.Pgx.Exec(ctx, `UPDATE proc_desc_terms SET expr_ck=$1 WHERE term_id=$2 AND expr_ck IS NULL`, int64(key), termID.String())
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return descterm.ErrDefinitionAlreadyExists
	}
	return nil
}

var _ descterm.DefRepo = (*repoEnt)(nil)
