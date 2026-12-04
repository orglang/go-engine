package adapter

import (
	"context"
	"fmt"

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
	"orglang/go-engine/internal/pool/ent/descbind"
	descrootent "orglang/go-engine/internal/pool/ent/descroot"
	entdescterm "orglang/go-engine/internal/pool/ent/descterm"
)

const termBindKind int16 = 2

func (r *repoEnt) GetTermByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.TermRec, error) {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	bind, err := r.client.DescBind.Query().Where(descbind.ID(uniqsym.ConvertToString(qn)), descbind.KindEQ(termBindKind)).Only(ctx)
	if err != nil {
		if poolent.IsNotFound(err) {
			return descterm.TermRec{}, descterm.ErrTermMissing
		}
		return descterm.TermRec{}, err
	}
	id, err := identity.ConvertFromString(bind.DescID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	return r.getTermByID(ctx, conn, id)
}

func (r *repoEnt) GetTermByRef(ctx context.Context, conn tx.Conn, ref descterm.TermRef) (descterm.TermRec, error) {
	if ref.TermID.IsEmpty() {
		return descterm.TermRec{}, identity.ErrEmpty
	}
	rec, err := r.getTermByID(ctx, conn, ref.TermID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	if !ref.DescID.IsEmpty() && rec.DescID != ref.DescID {
		return descterm.TermRec{}, descterm.ErrTermMissingByID(ref.TermID)
	}
	return rec, nil
}

func (r *repoEnt) getTermByID(ctx context.Context, conn tx.Conn, id identity.ADT) (descterm.TermRec, error) {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	term, err := r.client.DescTerm.Query().Where(entdescterm.ID(id.String())).Only(ctx)
	if err != nil {
		if poolent.IsNotFound(err) {
			return descterm.TermRec{}, descterm.ErrTermMissingByID(id)
		}
		return descterm.TermRec{}, err
	}
	descID, err := identity.ConvertFromString(term.DescID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	root, err := r.client.DescRoot.Query().Where(descrootent.ID(term.DescID)).Only(ctx)
	if err != nil {
		return descterm.TermRec{}, err
	}
	qnRaw, err := r.client.DescBind.Query().Where(descbind.DescID(id.String()), descbind.KindEQ(termBindKind)).Only(ctx)
	if err != nil {
		return descterm.TermRec{}, err
	}
	qn, err := uniqsym.ConvertFromString(qnRaw.ID)
	if err != nil {
		return descterm.TermRec{}, err
	}
	rec := descterm.TermRec{
		TermRef: descterm.TermRef{RootRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(root.DescRn)}, TermID: id},
		TermQN:  qn, SigCK: core.None[contkey.ADT](), ExprCK: core.None[contkey.ADT](),
	}
	if term.SigCk != nil {
		rec.SigCK = core.Some(contkey.ADT(*term.SigCk))
	}
	if term.ExprCk != nil {
		rec.ExprCK = core.Some(contkey.ADT(*term.ExprCk))
	}
	return rec, nil
}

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

func (r *repoEnt) SaveDef(ctx context.Context, conn tx.Conn, ref descterm.TermRef, rec descterm.DefRec) error {
	tag, err := conn.Pgx.Exec(ctx, "UPDATE pool_desc_terms SET expr_ck = $1 WHERE term_id = $2 AND desc_id = $3 AND expr_ck IS NULL", int64(rec.ExprCK), ref.TermID.String(), ref.DescID.String())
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
	return descterm.DefRec{ExprCK: term.ExprCK.Get()}, nil
}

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
	return descterm.DecRec{SigCK: term.SigCK.Get()}, nil
}

var _ descterm.TermRepo = (*repoEnt)(nil)
var _ descterm.DefRepo = (*repoEnt)(nil)
var _ descterm.DecRepo = (*repoEnt)(nil)
