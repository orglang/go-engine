package adapter

import (
	"context"
	"fmt"

	"entgo.io/ent"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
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

func (r *repoEnt) AddDec(ctx context.Context, conn tx.Conn, rec descterm.DecRec) error {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	_, err := r.client.DescTerm.Create().
		SetID(rec.TermID.String()).
		SetDescID(rec.DescRef.DescID.String()).
		SetSigCk(int64(rec.SigCK)).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return fmt.Errorf("%w: %v", descterm.ErrAlreadyExists, err)
		}
		return err
	}
	_, err = r.client.DescBind.Create().
		SetID(uniqsym.ConvertToString(rec.TermQN)).
		SetDescID(rec.TermID.String()).
		SetKind(termBindKind).
		Save(ctx)
	if err != nil && ent.IsConstraintError(err) {
		return fmt.Errorf("%w: %v", descterm.ErrAlreadyExists, err)
	}
	return err
}

func (r *repoEnt) GetDecByID(ctx context.Context, conn tx.Conn, id identity.ADT) (descterm.DecRec, error) {
	if id.IsEmpty() {
		return descterm.DecRec{}, identity.ErrEmpty
	}
	recs, err := r.GetDecsByIDs(ctx, conn, []identity.ADT{id})
	if err != nil {
		return descterm.DecRec{}, err
	}
	if len(recs) == 0 {
		return descterm.DecRec{}, descterm.ErrTermMissing(id)
	}
	return recs[0], nil
}

func (r *repoEnt) GetDecByQN(ctx context.Context, conn tx.Conn, qn uniqsym.ADT) (descterm.DecRec, error) {
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	bind, err := r.client.DescBind.Query().
		Where(descbind.ID(uniqsym.ConvertToString(qn)), descbind.KindEQ(termBindKind)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return descterm.DecRec{}, fmt.Errorf("declaration %s: %w", qn, ent.ErrNotFound)
		}
		return descterm.DecRec{}, err
	}
	id, err := identity.ConvertFromString(bind.DescID)
	if err != nil {
		return descterm.DecRec{}, err
	}
	rec, err := r.GetDecByID(ctx, conn, id)
	if err != nil {
		return descterm.DecRec{}, err
	}
	rec.TermQN = qn
	return rec, nil
}

func (r *repoEnt) GetDecsByIDs(ctx context.Context, conn tx.Conn, ids []identity.ADT) ([]descterm.DecRec, error) {
	if len(ids) == 0 {
		return []descterm.DecRec{}, nil
	}
	idStrings := make([]string, len(ids))
	for i, id := range ids {
		if id.IsEmpty() {
			return nil, identity.ErrEmpty
		}
		idStrings[i] = id.String()
	}

	ctx = entpgx.WithConn(ctx, conn.Pgx)
	terms, err := r.client.DescTerm.Query().Where(entdescterm.IDIn(idStrings...)).All(ctx)
	if err != nil {
		return nil, err
	}
	if len(terms) != len(ids) {
		found := make(map[string]struct{}, len(terms))
		for _, term := range terms {
			found[term.ID] = struct{}{}
		}
		for _, id := range ids {
			if _, ok := found[id.String()]; !ok {
				return nil, descterm.ErrTermMissing(id)
			}
		}
	}
	descIDs := make([]string, 0, len(terms))
	seenDescIDs := make(map[string]struct{}, len(terms))
	termIDs := make([]string, 0, len(terms))
	for _, term := range terms {
		termIDs = append(termIDs, term.ID)
		if _, ok := seenDescIDs[term.DescID]; !ok {
			seenDescIDs[term.DescID] = struct{}{}
			descIDs = append(descIDs, term.DescID)
		}
	}
	roots, err := r.client.DescRoot.Query().Where(descrootent.IDIn(descIDs...)).All(ctx)
	if err != nil {
		return nil, err
	}
	binds, err := r.client.DescBind.Query().
		Where(descbind.And(descbind.DescIDIn(termIDs...), descbind.KindEQ(termBindKind))).
		All(ctx)
	if err != nil {
		return nil, err
	}
	rootByID := make(map[string]*poolent.DescRoot, len(roots))
	for _, root := range roots {
		rootByID[root.ID] = root
	}
	qnByTermID := make(map[string]uniqsym.ADT, len(binds))
	for _, bind := range binds {
		qn, err := uniqsym.ConvertFromString(bind.ID)
		if err != nil {
			return nil, err
		}
		qnByTermID[bind.DescID] = qn
	}
	termByID := make(map[string]*poolent.DescTerm, len(terms))
	for _, term := range terms {
		termByID[term.ID] = term
	}
	out := make([]descterm.DecRec, 0, len(ids))
	for _, id := range ids {
		term := termByID[id.String()]
		if term == nil {
			return nil, descterm.ErrTermMissing(id)
		}
		root := rootByID[term.DescID]
		if root == nil {
			return nil, fmt.Errorf("description root %s: %w", term.DescID, ent.ErrNotFound)
		}
		qn, ok := qnByTermID[term.ID]
		if !ok {
			return nil, fmt.Errorf("declaration binding for %s: %w", id, ent.ErrNotFound)
		}
		descID, err := identity.ConvertFromString(term.DescID)
		if err != nil {
			return nil, err
		}
		sigCK, err := contkey.ConvertFromInt(term.SigCk)
		if err != nil {
			return nil, err
		}
		out = append(out, descterm.DecRec{
			TermID: id,
			TermQN: qn,
			DescRef: descroot.RootRef{DescID: descID, DescRN: seqnum.ConvertFromInt(root.DescRn)},
			SigCK: sigCK,
		})
	}
	return out, nil
}

func (r *repoEnt) GetTermQNByID(ctx context.Context, conn tx.Conn, id identity.ADT) (uniqsym.ADT, error) {
	if id.IsEmpty() {
		return uniqsym.ADT{}, identity.ErrEmpty
	}
	ctx = entpgx.WithConn(ctx, conn.Pgx)
	bind, err := r.client.DescBind.Query().
		Where(descbind.DescID(id.String()), descbind.KindEQ(termBindKind)).
		Only(ctx)
	if err != nil {
		return uniqsym.ADT{}, err
	}
	return uniqsym.ConvertFromString(bind.ID)
}

var _ descterm.DecRepo = (*repoEnt)(nil)
