package core

import (
	"context"
	"errors"
	"fmt"
	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDec(ctx context.Context, dr descroot.RootRef, spec termsig.SigSpec) (TermRef, error) {
	names := make([]uniqsym.ADT, 0, len(spec.AssetVars)+1)
	for _, v := range spec.AssetVars {
		names = append(names, v.TypeQN)
	}
	names = append(names, spec.LiabVar.TypeQN)
	var out TermRef
	e := s.transactor.ExplicitTx(ctx, func(c context.Context, x tx.Conn) error {
		root, e := s.descRootRepo.GetRec(c, x, dr.DescID)
		if e != nil {
			return e
		}
		if e = s.descRootRepo.TouchRef(c, x, dr); e != nil {
			return e
		}
		updated, e := s.descRootRepo.GetRec(c, x, dr.DescID)
		if e != nil {
			return e
		}
		defs, e := s.typeDefRepo.GetRecsByQNs(c, x, names)
		if e != nil {
			return e
		}
		liab, ok := defs[spec.LiabVar.TypeQN]
		if !ok {
			return fmt.Errorf("provider type definition does not exist: %v", spec.LiabVar.TypeQN)
		}
		if liab.DescRef.DescID != dr.DescID {
			return fmt.Errorf("provider type definition does not belong to description %v", dr.DescID)
		}
		vals := make([]termvar.VarRec, 0, len(spec.AssetVars))
		for _, v := range spec.AssetVars {
			d, ok := defs[v.TypeQN]
			if !ok {
				return fmt.Errorf("asset type definition does not exist: %v", v.TypeQN)
			}
			if d.DescRef.DescID != dr.DescID {
				return fmt.Errorf("asset type definition does not belong to description %v", dr.DescID)
			}
			vals = append(vals, termvar.VarRec{TypeID: d.TypeID, ChnlPH: v.ChnlPH, ExprCK: d.ExprCK})
		}
		sig, e := termsig.NewSigRec(spec.TermName, vals, termvar.VarRec{TypeID: liab.TypeID, ChnlPH: spec.LiabVar.ChnlPH, ExprCK: liab.ExprCK})
		if e != nil {
			return e
		}
		ck, _, e := termsig.ContentKey(sig.TermName, sig.ValExprs, sig.ContExpr)
		if e != nil {
			return e
		}
		if e = s.sigRepo.AddSig(c, x, ck, sig); e != nil {
			return e
		}
		qn := root.DescNS.New(spec.TermName)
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
		if !term.SigCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrAlreadyExists, term.TermID)
		}
		out = TermRef{RootRef: updated.DescRef, TermID: term.TermID}
		return s.decRepo.SaveDec(c, x, out, DecRec{SigCK: ck})
	})
	if e != nil {
		return TermRef{}, e
	}
	return out, nil
}
