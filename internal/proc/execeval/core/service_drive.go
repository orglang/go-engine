package core

import (
	"context"
	"fmt"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/lib/tx"
)

// DriveExec creates an empty Execution or returns the current pointer for an
// empty no-op command. Aggregate sections are added by subsequent lifecycle
// steps; they are rejected rather than silently ignored.
func (s *service) DriveExec(ctx context.Context, ptr execroot.RootPtr, spec ExecSpec) (execroot.RootPtr, []identity.ADT, error) {
	if len(spec.Evals) != 0 || len(spec.Exchs) != 0 {
		return execroot.RootPtr{}, nil, ErrDriveExecSectionsNotImplemented
	}

	if ptr.ExecID.IsEmpty() && ptr.ExecRN != seqnum.Zero {
		return execroot.RootPtr{}, nil, ErrInvalidExecutionPointer
	}

	rootPtr, err := tx.Explicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (execroot.RootPtr, error) {
		creating := ptr.ExecID.IsEmpty()
		current := ptr
		if creating {
			current = execroot.New()
			if err := s.execRootRepo.AddRec(txCtx, conn, execroot.RootRec{RootPtr: current}); err != nil {
				return execroot.RootPtr{}, err
			}
		} else {
			rec, err := s.execRootRepo.GetRecByID(txCtx, conn, ptr.ExecID)
			if err != nil {
				return execroot.RootPtr{}, err
			}
			if rec.ExecRN != ptr.ExecRN {
				return execroot.RootPtr{}, fmt.Errorf("%w: expected revision %v, current revision %v", ErrConcurrentModification, ptr.ExecRN, rec.ExecRN)
			}
			current = rec.RootPtr
		}

		if spec.Decl != nil && spec.Decl.ImpVars != nil {
			changed, err := s.execRootRepo.ReplaceImports(txCtx, conn, current, spec.Decl.ImpVars)
			if err != nil {
				return execroot.RootPtr{}, err
			}
			if changed && !creating {
				if err := s.execRootRepo.TouchRec(txCtx, conn, current); err != nil {
					return execroot.RootPtr{}, err
				}
				current.ExecRN = seqnum.ADT(int64(current.ExecRN) + 1)
			}
		}
		return current, nil
	})
	if err != nil {
		return execroot.RootPtr{}, nil, err
	}
	return rootPtr, nil, nil
}
