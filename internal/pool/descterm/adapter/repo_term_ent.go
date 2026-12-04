package adapter

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/option/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/entpgx"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	poolent "orglang/go-engine/internal/pool/ent"
)

const termBindKind int16 = 2

func (r *repoEnt) GetTermByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.TermRec, error) {
	row, err := pgx.RowToStructByName[termRow](conn.Pgx.QueryRow(ctx, selectTermByQN, uniqsym.ConvertToString(qn)))
	if err != nil {
		if err == pgx.ErrNoRows {
			return descterm.TermRec{}, descterm.ErrTermMissing
		}
		return descterm.TermRec{}, err
	}
	return row.toTermRec()
}

func (r *repoEnt) GetTermByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.TermRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.TermRec{}, identity.ErrEmpty
	}
	row, err := pgx.RowToStructByName[termRow](conn.Pgx.QueryRow(ctx, selectTermByID, ref.TermID.String()))
	if err != nil {
		if err == pgx.ErrNoRows {
			return descterm.TermRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.TermRec{}, err
	}
	rec, err := row.toTermRec()
	if err != nil {
		return descterm.TermRec{}, err
	}
	if !ref.DescID.IsEmpty() && rec.DescID != ref.DescID {
		return descterm.TermRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	return rec, nil
}

type termRow struct {
	TermID string        `db:"term_id"`
	DescID string        `db:"desc_id"`
	DescRN int64         `db:"desc_rn"`
	TermQN string        `db:"term_qn"`
	SigCK  sql.NullInt64 `db:"sig_ck"`
	ExprCK sql.NullInt64 `db:"expr_ck"`
}

func (row termRow) toTermRec() (descterm.TermRec, error) {
	termID, err := identity.ConvertFromString(row.TermID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	descID, err := identity.ConvertFromString(row.DescID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	qn, err := uniqsym.ConvertFromString(row.TermQN)
	if err != nil {
		return descterm.TermRec{}, err
	}
	rec := descterm.TermRec{
		TermRef: descterm.TermRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(row.DescRN)},
			TermID:  termID,
		},
		TermQN: qn,
		SigCK:  core.None[contkey.ADT](),
		ExprCK: core.None[contkey.ADT](),
	}
	if row.SigCK.Valid {
		rec.SigCK = core.Some(contkey.ADT(row.SigCK.Int64))
	}
	if row.ExprCK.Valid {
		rec.ExprCK = core.Some(contkey.ADT(row.ExprCK.Int64))
	}
	return rec, nil
}

const selectTermByID = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text AS term_qn,
    term.sig_ck,
    term.expr_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.desc_id = term.term_id
    AND bind.kind = 2
WHERE term.term_id = $1
`

const selectTermByQN = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text AS term_qn,
    term.sig_ck,
    term.expr_ck
FROM pool_desc_binds AS bind
JOIN pool_desc_terms AS term ON term.term_id = bind.desc_id
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
WHERE bind.desc_qn = $1::ltree
    AND bind.kind = 2
`

func (r *repoEnt) AddTerm(ctx context.Context, conn tx.Conn, rec descterm.TermRec) error {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	_, err := r.client.DescTerm.Create().SetID(rec.TermID.String()).SetDescID(rec.DescID.String()).Save(ctx)
	if err != nil {
		if poolent.IsConstraintError(err) {
			return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
		}
		return err
	}
	_, err = r.client.DescBind.Create().SetID(uniqsym.ConvertToString(rec.TermQN)).SetDescID(rec.TermID.String()).SetKind(termBindKind).Save(ctx)
	if err != nil && poolent.IsConstraintError(err) {
		return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
	}
	return err
}

var _ descterm.TermRepo = (*repoEnt)(nil)
var _ descterm.DefRepo = (*repoEnt)(nil)
var _ descterm.DecRepo = (*repoEnt)(nil)
