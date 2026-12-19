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

func (s *service) Spawn(ctx context.Context, spec execstep.StepSpec) (_ EvalPtr, err error) {
	spawnSpec, ok := spec.PoolExpr.(SpawnSpec2)
	if !ok {
		return EvalPtr{}, fmt.Errorf("spawn expression has unexpected type %T", spec.PoolExpr)
	}

	rootPtrAttr := slog.Any("ref", spec.RootPtr)
	s.log.Debug("proc spawning started", rootPtrAttr, slog.Any("expr", spec.PoolExpr))
	newEval := procexeceval.EvalRec{EvalID: identity.New(), RootPtr: execroot.New(), LiabMode: execvar.LinearMode}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		term, getErr := s.procTermRepo.GetTermByPtr(txCtx, conn, procdescterm.TermPtr{TermID: spawnSpec.ProcTermID})
		if getErr != nil {
			return getErr
		}
		newEval.TermQN = term.TermQN
		if err := s.procExecRootRepo.AddRec(txCtx, conn, execroot.RootRec{RootPtr: newEval.RootPtr}); err != nil {
			return err
		}
		return s.procEvalRepo.AddRec(txCtx, conn, newEval)
	})
	if transactErr != nil {
		s.log.Error("proc spawning failed", rootPtrAttr, slog.Any("error", transactErr))
		return EvalPtr{}, transactErr
	}
	s.log.Debug("proc spawning succeed", rootPtrAttr, slog.Any("proc", newEval.RootPtr))
	return EvalPtr{EvalID: newEval.EvalID, ExecID: newEval.RootPtr.ExecID, ExecRN: newEval.RootPtr.ExecRN}, nil
}
