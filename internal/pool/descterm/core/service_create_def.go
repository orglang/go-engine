package core

import (
	"context"
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, dr descroot.RootRef, name symbol.ADT, spec ExprSpec) (TermRef, error) {
	rec, e := ConvertSpecToRec(spec)
	if e != nil {
		return TermRef{}, e
	}
	ck := rec.ContentKey()
	var out TermRef
	e = s.transactor.ExplicitTx(ctx, func(c context.Context, x tx.Conn) error {
		root, e := s.descRootRepo.GetRec(c, x, dr.DescID)
		if e != nil {
			return e
		}
		if root.DescRef.DescRN != dr.DescRN {
			return descroot.ErrConcurrentModification
		}
		if e = s.descRootRepo.TouchRef(c, x, dr); e != nil {
			return e
		}
		updated, e := s.descRootRepo.GetRec(c, x, dr.DescID)
		if e != nil {
			return e
		}
		qn := root.DescNS.New(name)
		term, e := s.termRepo.GetTermByQN(c, x, qn)
		if e != nil {
			if !errors.Is(e, ErrTermMissing) {
				return e
			}
			term = TermRec{TermRef: TermRef{RootRef: updated.DescRef, TermID: identity.New()}, TermQN: qn, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if e = s.termRepo.AddTerm(c, x, term); e != nil {
				return e
			}
		} else if term.DescID != dr.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, qn)
		}
		if !term.ExprCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrDefAlreadyExists, term.TermID)
		}
		if e = s.exprRepo.AddExpr(c, x, spec); e != nil {
			return e
		}
		out = TermRef{RootRef: updated.DescRef, TermID: term.TermID}
		return s.defRepo.SaveDef(c, x, out, DefRec{ExprCK: ck})
	})
	if e != nil {
		return TermRef{}, e
	}
	return out, nil
}
