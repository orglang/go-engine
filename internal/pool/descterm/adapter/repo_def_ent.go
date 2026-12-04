package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func (r *repoEnt) SaveDef(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, `
UPDATE pool_desc_terms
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
	var termIDRaw string
	var descIDRaw string
	var descRN int64
	var qnRaw string
	var exprCK *int64
	err := conn.Pgx.QueryRow(ctx, selectDefByID, ref.TermID.String()).Scan(
		&termIDRaw, &descIDRaw, &descRN, &qnRaw, &exprCK,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
		}
		return descterm.DefRec{}, err
	}
	termID, err := identity.ConvertFromString(termIDRaw)
	if err != nil {
		return descterm.DefRec{}, err
	}
	descID, err := identity.ConvertFromString(descIDRaw)
	if err != nil {
		return descterm.DefRec{}, err
	}
	if !ref.DescID.IsEmpty() && descID != ref.DescID {
		return descterm.DefRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	if exprCK == nil {
		return descterm.DefRec{}, fmt.Errorf("%w: %s", descterm.ErrDefMissing, ref.TermID)
	}
	qn, err := uniqsym.ConvertFromString(qnRaw)
	if err != nil {
		return descterm.DefRec{}, err
	}
	return descterm.DefRec{
		TermRef: descterm.TermRef{
			RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(descRN)},
			TermID: termID,
		},
		TermQN: qn,
		ExprCK: contkey.ADT(*exprCK),
	}, nil
}

const selectDefByID = `
SELECT
    term.term_id,
    term.desc_id,
    root.desc_rn,
    bind.desc_qn::text,
    term.expr_ck
FROM pool_desc_terms AS term
JOIN pool_desc_roots AS root ON root.desc_id = term.desc_id
JOIN pool_desc_binds AS bind ON bind.desc_id = term.term_id
    AND bind.kind = 2
WHERE term.term_id = $1
`

var _ descterm.DefRepo = (*repoEnt)(nil)
