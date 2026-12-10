package core

import (
	"context"
	"fmt"
	"log/slog"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"
	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

func (s *service) Spawn(ctx context.Context, spec execstep.StepSpec) (_ execroot.RootRef, err error) {
	spawnSpec, ok := spec.PoolExpr.(SpawnSpec2)
	if !ok {
		return execroot.RootRef{}, fmt.Errorf("spawn expression has unexpected type %T", spec.PoolExpr)
	}

	refAttr := slog.Any("ref", spec.RootRef)
	s.log.Debug("proc spawning started", refAttr, slog.Any("expr", spec.PoolExpr))
	newEval := procexeceval.EvalRec{RootRef: execroot.New(), LiabMode: execvar.LinearMode}
	transactErr := s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
		term, getErr := s.procTermRepo.GetTermByPtr(txCtx, conn, procdescterm.TermPtr{TermID: spawnSpec.ProcTermID})
		if getErr != nil {
			return getErr
		}
		newEval.TermQN = term.TermQN
		return s.procEvalRepo.AddRec(txCtx, conn, newEval)
	})
	if transactErr != nil {
		s.log.Error("proc spawning failed", refAttr, slog.Any("error", transactErr))
		return execroot.RootRef{}, transactErr
	}
	s.log.Debug("proc spawning succeed", refAttr, slog.Any("proc", newEval.RootRef))
	return newEval.RootRef, nil
}
