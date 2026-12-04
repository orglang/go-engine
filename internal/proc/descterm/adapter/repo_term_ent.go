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
	descterm "orglang/go-engine/internal/proc/descterm/core"
	procent "orglang/go-engine/internal/proc/ent"
	"orglang/go-engine/internal/proc/ent/descbind"
	descrootent "orglang/go-engine/internal/proc/ent/descroot"
	entdescterm "orglang/go-engine/internal/proc/ent/descterm"
)

const termBindKind int16 = 2

func (r *repoEnt) GetTermByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.TermRec, error) {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	bind, err := r.client.DescBind.Query().Where(descbind.ID(uniqsym.ConvertToString(qn)), descbind.KindEQ(termBindKind)).Only(ctx)
	if err != nil {
		if procent.IsNotFound(err) {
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
		if procent.IsNotFound(err) {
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
		if procent.IsConstraintError(err) {
			return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
		}
		return err
	}
	_, err = r.client.DescBind.Create().SetID(uniqsym.ConvertToString(rec.TermQN)).SetDescID(rec.TermID.String()).SetKind(termBindKind).Save(ctx)
	if err != nil && procent.IsConstraintError(err) {
		return fmt.Errorf("%w: %w", descterm.ErrAlreadyExists, err)
	}
	return err
}

var _ descterm.TermRepo = (*repoEnt)(nil)
var _ descterm.DefRepo = (*repoEnt)(nil)
var _ descterm.DecRepo = (*repoEnt)(nil)
