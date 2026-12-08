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

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootRef, termName symbol.ADT, spec ExprSpec) (TermRef, error) {
	exprRec, err := ConvertSpecToRec(spec)
	if err != nil {
		return TermRef{}, err
	}
	newCK := exprRec.ContentKey()
	var result TermRef
	err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		root, err := s.descRootRepo.GetRecByID(txCtx, conn, rootRef.DescID)
		if err != nil {
			return err
		}
		if root.DescRef.DescRN != rootRef.DescRN {
			return descroot.ErrConcurrentModification
		}

		termQN := root.DescNS.New(termName)
		termRec, err := s.termRepo.GetTermByQN(txCtx, conn, termQN)
		missing := errors.Is(err, ErrTermMissing)
		if err != nil && !missing {
			return err
		}
		if missing {
			termRec = TermRec{
				RootRef: rootRef,
				TermID:  identity.New(),
				TermQN:  termQN,
				SigCK:   option.None[contkey.ADT](),
				ExprCK:  option.None[contkey.ADT](),
			}
		} else if termRec.DescID != rootRef.DescID {
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		} else if !termRec.ExprCK.IsEmpty() && termRec.ExprCK.Get() == newCK {
			result = TermRef{RootRef: rootRef, TermID: termRec.TermID}
			return nil
		}

		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil {
			return err
		}
		nextRoot := descroot.RootRef{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		if missing {
			termRec.RootRef = nextRoot
			if err := s.termRepo.AddTerm(txCtx, conn, termRec); err != nil {
				return err
			}
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec); err != nil {
			return err
		}
		result = TermRef{RootRef: nextRoot, TermID: termRec.TermID}
		defRec := DefRec{RootRef: result.RootRef, TermID: result.TermID, TermQN: termQN, ExprCK: newCK}
		if termRec.ExprCK.IsEmpty() {
			return s.defRepo.SaveDef(txCtx, conn, defRec)
		}
		return s.defRepo.SetDef(txCtx, conn, defRec, termRec.ExprCK.Get())
	})
	if err != nil {
		return TermRef{}, err
	}
	return result, nil
}
