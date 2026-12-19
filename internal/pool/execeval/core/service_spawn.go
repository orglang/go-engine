package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

func (s *service) Spawn(ctx context.Context, spec execstep.StepSpec) (_ execroot.EvalPtr, err error) {
	spawnSpec, ok := spec.PoolExpr.(SpawnSpec2)
	if !ok {
		return execroot.EvalPtr{}, fmt.Errorf("spawn expression has unexpected type %T", spec.PoolExpr)
	}

	rootPtrAttr := slog.Any("ref", spec.ExecPtr)
	s.log.Debug("proc spawning started", rootPtrAttr, slog.Any("expr", spec.PoolExpr))
	newEval := procexeceval.EvalRec{EvalPtr: execroot.EvalPtr{EvalID: identity.New(), RootPtr: execroot.New()}, LiabMode: execvar.LinearMode}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		term, getErr := s.procTermRepo.GetTermByPtr(txCtx, conn, procdescterm.TermPtr{TermID: spawnSpec.ProcTermID})
		if getErr != nil {
			return getErr
		}
		newEval.TermPtr = term.TermPtr
		if err := s.procExecRootRepo.AddRec(txCtx, conn, execroot.RootRec{RootPtr: newEval.EvalPtr.RootPtr}); err != nil {
			return err
		}
		return s.procEvalRepo.AddRec(txCtx, conn, newEval)
	})
	if transactErr != nil {
		s.log.Error("proc spawning failed", rootPtrAttr, slog.Any("error", transactErr))
		return execroot.EvalPtr{}, transactErr
	}
	s.log.Debug("proc spawning succeed", rootPtrAttr, slog.Any("proc", newEval.EvalPtr.RootPtr))
	return EvalPtr{EvalID: newEval.EvalID, ExecID: newEval.ExecPtr.ExecID, ExecRN: newEval.ExecPtr.ExecRN}, nil
}
