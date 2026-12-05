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

func (s *service) CreateDef(ctx context.Context, descRootRef descroot.RootRef, termName symbol.ADT, spec ExprSpec) (TermRef, error) {
	exprRec, err := ConvertSpecToRec(spec)
	if err != nil {
		return TermRef{}, err
	}
	exprContentKey := exprRec.ContentKey()
	var createdTermRef TermRef
	err = s.transactor.ExplicitTx(ctx, func(txContext context.Context, txConn tx.Conn) error {
		initialDescRootRec, err := s.descRootRepo.GetRec(txContext, txConn, descRootRef.DescID)
		if err != nil {
			return err
		}
		if initialDescRootRec.DescRef.DescRN != descRootRef.DescRN {
			return descroot.ErrConcurrentModification
		}
		if err = s.descRootRepo.TouchRef(txContext, txConn, descRootRef); err != nil {
			return err
		}
		descRootRec, err := s.descRootRepo.GetRec(txContext, txConn, descRootRef.DescID)
		if err != nil {
			return err
		}
		termQN := descRootRec.DescNS.New(termName)
		termRec, err := s.termRepo.GetTermByQN(txContext, txConn, termQN)
		if err != nil {
			if !errors.Is(err, ErrTermMissing) {
				return err
			}
			termRec = TermRec{TermRef: TermRef{RootRef: descRootRec.DescRef, TermID: identity.New()}, TermQN: termQN, SigCK: option.None[contkey.ADT](), ExprCK: option.None[contkey.ADT]()}
			if err = s.termRepo.AddTerm(txContext, txConn, termRec); err != nil {
				return err
			}
		} else if termRec.DescID != descRootRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		}
		if !termRec.ExprCK.IsEmpty() {
			return fmt.Errorf("%w: %v", ErrDefAlreadyExists, termRec.TermID)
		}
		if err = s.exprRepo.AddExpr(txContext, txConn, spec); err != nil {
			return err
		}
		createdTermRef = TermRef{RootRef: descRootRec.DescRef, TermID: termRec.TermID}
		return s.defRepo.SaveDef(txContext, txConn, DefRec{TermRef: createdTermRef, ExprCK: exprContentKey})
	})
	if err != nil {
		return TermRef{}, err
	}
	return createdTermRef, nil
}
