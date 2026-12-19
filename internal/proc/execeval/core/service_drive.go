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
	if (spec.Decl != nil && spec.Decl.ImpVars != nil) || len(spec.Evals) != 0 || len(spec.Exchs) != 0 {
		return execroot.RootPtr{}, nil, ErrDriveExecSectionsNotImplemented
	}

	if ptr.ExecID.IsEmpty() && ptr.ExecRN != seqnum.Zero {
		return execroot.RootPtr{}, nil, ErrInvalidExecutionPointer
	}

	rootPtr, err := tx.Explicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (execroot.RootPtr, error) {
		if ptr.ExecID.IsEmpty() {
			created := execroot.New()
			if err := s.execRootRepo.AddRec(txCtx, conn, execroot.RootRec{ExecID: created.ExecID, ExecRN: created.ExecRN}); err != nil {
				return execroot.RootPtr{}, err
			}
			return created, nil
		}

		current, err := s.execRootRepo.GetRecByID(txCtx, conn, ptr.ExecID)
		if err != nil {
			return execroot.RootPtr{}, err
		}
		if current.ExecRN != ptr.ExecRN {
			return execroot.RootPtr{}, fmt.Errorf("%w: expected revision %v, current revision %v", ErrConcurrentModification, ptr.ExecRN, current.ExecRN)
		}
		return current.RootPtr, nil
	})
	if err != nil {
		return execroot.RootPtr{}, nil, err
	}
	return rootPtr, nil, nil
}
