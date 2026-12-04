package adapter

import (
	"context"
	"fmt"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func (r *repoEnt) SaveDef(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, "UPDATE proc_desc_terms SET expr_ck = $1 WHERE term_id = $2 AND desc_id = $3 AND expr_ck IS NULL", int64(rec.ExprCK), ref.TermID.String(), ref.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("term %s was not available for Definition save", ref.TermID)
	}
	return nil
}

func (r *repoEnt) GetDefByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.DefRec, error) {
	term, err := r.GetTermByRef(ctx, conn, ref)
	if err != nil {
		return descterm.DefRec{}, err
	}
	if term.ExprCK.IsEmpty() {
		return descterm.DefRec{}, fmt.Errorf("%w: %s", descterm.ErrDefMissing, ref.TermID)
	}
	return descterm.DefRec{TermRef: term.TermRef, TermQN: term.TermQN, ExprCK: term.ExprCK.Get()}, nil
}

var _ descterm.DefRepo = (*repoEnt)(nil)
