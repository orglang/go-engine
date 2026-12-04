package adapter

import (
	"context"
	"fmt"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func (r *repoEnt) SaveDec(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DecRec) error {
	tag, err := conn.Pgx.Exec(ctx, "UPDATE pool_desc_terms SET sig_ck = $1 WHERE term_id = $2 AND desc_id = $3 AND sig_ck IS NULL", int64(rec.SigCK), ref.TermID.String(), ref.DescID.String())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("term %s was not available for Declaration save", ref.TermID)
	}
	return nil
}

func (r *repoEnt) GetDecByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.DecRec, error) {
	term, err := r.GetTermByRef(ctx, conn, ref)
	if err != nil {
		return descterm.DecRec{}, err
	}
	if term.SigCK.IsEmpty() {
		return descterm.DecRec{}, fmt.Errorf("%w: %s", descterm.ErrDecMissing, ref.TermID)
	}
	return descterm.DecRec{TermRef: term.TermRef, TermQN: term.TermQN, SigCK: term.SigCK.Get()}, nil
}

var _ descterm.DecRepo = (*repoEnt)(nil)
