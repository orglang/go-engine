package core

import (
	"context"
	"errors"
	"fmt"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	option "orglang/go-engine/internal/adt/option/core"
	"orglang/go-engine/internal/lib/tx"
)

func (s *service) CreateDef(ctx context.Context, rootRef descroot.RootPtr, spec DefSpec) (TermRef, error) {
	exprRec, err := ConvertSpecToRec(spec.TermExpr)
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

		termQN := root.DescNS.New(spec.TermName)
		termRec, err := s.termRepo.GetTermByQN(txCtx, conn, termQN)
		missing := errors.Is(err, ErrTermMissing)
		if err != nil && !missing {
			return err
		}
		switch {
		case missing:
			termRec = TermRec{
				RootPtr: rootRef,
				TermID:  identity.New(),
				TermQN:  termQN,
				SigCK:   option.None[contkey.ADT](),
				ExprCK:  option.None[contkey.ADT](),
			}
		case termRec.DescID != rootRef.DescID:
			return fmt.Errorf("%w: %v belongs to another description", ErrTermMissing, termQN)
		case !termRec.ExprCK.IsEmpty() && termRec.ExprCK.Get() == newCK:
			result = TermRef{RootPtr: rootRef, TermID: termRec.TermID}
			return nil
		default:
		}

		if err := s.descRootRepo.TouchRef(txCtx, conn, rootRef); err != nil {
			return err
		}
		nextRoot := descroot.RootPtr{DescID: rootRef.DescID, DescRN: rootRef.DescRN.Next()}
		if missing {
			termRec.RootPtr = nextRoot
			if err := s.termRepo.AddTerm(txCtx, conn, termRec); err != nil {
				return err
			}
		}
		if err := s.exprRepo.AddExpr(txCtx, conn, spec.TermExpr); err != nil {
			return err
		}
		result = TermRef{RootPtr: nextRoot, TermID: termRec.TermID}
		defRec := DefRec{RootPtr: result.RootPtr, TermID: result.TermID, TermQN: termQN, ExprCK: newCK}
		return s.defRepo.SaveDef(txCtx, conn, defRec)
	})
	if err != nil {
		return TermRef{}, err
	}
	return result, nil
}
