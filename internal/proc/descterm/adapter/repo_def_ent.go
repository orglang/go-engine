package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func (r *repoEnt) SaveDef(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, `
UPDATE proc_desc_terms
SET expr_ck = $1
WHERE term_id = $2
    AND desc_id = $3
    AND expr_ck IS NULL
`, int64(rec.ExprCK), ref.TermID.String(), ref.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("term %s was not available for Definition save", ref.TermID)
	}
	return nil
}

func (r *repoEnt) GetDefByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.DefRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.DefRec{}, identity.ErrEmpty
	}
	row, err := pgx.RowToStructByName[defRow](conn.Pgx.QueryRow(ctx, selectDefByID, ref.TermID.String()))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.DefRec{}, err
	}
	return row.toDefRec(ref)
}

type defRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}

func (row defRow) toDefRec(ref descterm.TermRef) (descterm.DefRec, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.DefRec{}, err
	}
	if !ref.DescID.IsEmpty() && descID != ref.DescID {
		return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	if !row.ExprCK.Valid {
		return descterm.DefRec{}, fmt.Errorf("%w: %s", descterm.ErrDefMissing, ref.TermID)
	}
	qn, err := uniqsym.ConvertFromString(row.TermQN)
	if err != nil {
		return descterm.DefRec{}, err
	}
	return descterm.DefRec{
		TermRef: descterm.TermRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
			TermID:  termID,
		},
		TermQN: qn,
		ExprCK: contkey.ADT(row.ExprCK.Int64),
	}, nil
}

const selectDefBase = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text AS term_qn,
    term.expr_ck
FROM proc_desc_terms AS term
JOIN proc_desc_roots AS root ON root.desc_id = term.desc_id
JOIN proc_desc_binds AS bind ON bind.desc_id = term.term_id
    AND bind.kind = 2
`

const selectDefByID = selectDefBase + `
WHERE term.term_id = $1
`

var _ descterm.DefRepo = (*repoEnt)(nil)
