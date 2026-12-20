package core

import (
	"context"
	"errors"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/lib/tx"
)

// EditAgcy creates an Agency when the reference revision is zero, or edits an
// existing Agency when the reference carries its current revision.
func (s *service) EditAgcy(ctx context.Context, ref RootRef, spec RootSpec) (RootPtr, error) {
	if err := spec.Validate(); err != nil {
		return RootPtr{}, err
	}
	if ref.AgcySN == symbol.Zero {
		return RootPtr{}, errors.New("agency reference symbolic name is empty")
	}

	return tx.Explicit(ctx, s.transactor, func(ctx context.Context, conn tx.Conn) (RootPtr, error) {
		root, created, err := s.resolveRoot(ctx, conn, ref)
		if err != nil {
			return RootPtr{}, err
		}
		if created {
			root.AgcySN = spec.AgcySN
			if err := s.rootRepo.AddRec(ctx, conn, root); err != nil {
				return RootPtr{}, err
			}
			return root.AgcyPtr, nil
		}

		if root.AgcySN == spec.AgcySN {
			return root.AgcyPtr, nil
		}

		target, err := s.rootRepo.GetRecBySN(ctx, conn, spec.AgcySN)
		if err == nil && target.AgcyPtr.AgcyID != root.AgcyPtr.AgcyID {
			return RootPtr{}, AlreadyExists(spec.AgcySN)
		}
		if err != nil && !errors.Is(err, ErrDoesNotExist) {
			return RootPtr{}, err
		}

		if err := s.rootRepo.TouchRec(ctx, conn, root.AgcyPtr); err != nil {
			return RootPtr{}, err
		}
		root.AgcyPtr.AgcyRN = root.AgcyPtr.AgcyRN.Next()
		if err := s.rootRepo.UpdateSN(ctx, conn, root.AgcyPtr.AgcyID, spec.AgcySN); err != nil {
			if errors.Is(err, ErrAlreadyExists) {
				return RootPtr{}, AlreadyExists(spec.AgcySN)
			}
			return RootPtr{}, err
		}
		return root.AgcyPtr, nil
	})
}

func (s *service) resolveRoot(ctx context.Context, conn tx.Conn, ref RootRef) (RootRec, bool, error) {
	root, err := s.rootRepo.GetRecBySN(ctx, conn, ref.AgcySN)
	if ref.AgcyRN == 0 {
		if err == nil {
			return RootRec{}, false, ErrConcurrentModification
		}
		if !errors.Is(err, ErrDoesNotExist) {
			return RootRec{}, false, err
		}
		return RootRec{AgcyPtr: New()}, true, nil
	}
	if err != nil {
		if errors.Is(err, ErrDoesNotExist) {
			return RootRec{}, false, ErrConcurrentModification
		}
		return RootRec{}, false, err
	}
	if err := root.ValidateRef(ref); err != nil {
		return RootRec{}, false, err
	}
	return root, false, nil
}
