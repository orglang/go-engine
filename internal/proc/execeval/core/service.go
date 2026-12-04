package core

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"reflect"

	"orglang/go-engine/internal/lib/tx"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
	typedef "orglang/go-engine/internal/proc/typedef/core"
)

type API interface {
	Take(context.Context, execstep.StepSpec) error
	RetrieveSnap(execroot.RootRef) (EvalSnap, error)
}

type service struct {
	execEvalRepo Repo
	commRepo     execcomm.Repo
	termRepo     descterm.TermRepo
	decRepo      descterm.DecRepo
	typeDefRepo  typedef.Repo
	transactor   tx.Transactor
	log          *slog.Logger
}

// for compilation purposes
func newAPI() API {
	return new(service)
}

func NewService(
	execEvalRepo Repo,
	commRepo execcomm.Repo,
	termRepo descterm.TermRepo,
	decRepo descterm.DecRepo,
	typeDefRepo typedef.Repo,
	transactor tx.Transactor,
	log *slog.Logger,
) API {
	name := slog.String("name", reflect.TypeFor[service]().Name())
	return &service{
		execEvalRepo, commRepo,
		termRepo, decRepo, typeDefRepo,
		transactor, log.With(name),
	}
}

func (s *service) RetrieveSnap(ref execroot.RootRef) (_ EvalSnap, err error) {
	return EvalSnap{}, nil
}

func ErrMissingChnl(want symbol.ADT) error {
	return fmt.Errorf("channel missing in cfg: %v", want)
}

func (s *service) Take(ctx context.Context, spec execstep.StepSpec) (err error) {
	execAttr := slog.Any("proc", spec.RootRef)
	s.log.Debug("step taking started", execAttr, slog.Any("expr", spec.ProcExpr))
	// initial values
	execRef := spec.RootRef
	exprSpec := spec.ProcExpr
	for exprSpec != nil {
		evalSnap, getErr1 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (EvalSnap, error) {
			return s.execEvalRepo.GetSnapByRef(txCtx, conn, execRef)
		})
		if getErr1 != nil {
			s.log.Error("step taking failed", execAttr)
			return getErr1
		}
		if len(evalSnap.LinearVars) == 0 {
			panic("zero channel binds")
		}
		decIDs := commact.CollectEnv(exprSpec)
		typeQNs := make([]uniqsym.ADT, 0, len(decIDs))
		_, getErr2 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (struct{}, error) {
			for _, id := range decIDs {
				term, err := s.termRepo.GetTermByRef(txCtx, conn, descterm.TermRef{TermID: id})
				if err != nil {
					return struct{}{}, err
				}
				if _, err = s.decRepo.GetDecByRef(txCtx, conn, term.TermRef); err != nil {
					return struct{}{}, err
				}
				typeQNs = append(typeQNs, term.TermQN)
			}
			return struct{}{}, nil
		})
		if getErr2 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("decs", decIDs))
			return getErr2
		}
		typeDefs, getErr3 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (map[uniqsym.ADT]typedef.DefRec, error) {
			return s.typeDefRepo.SelectEnv(txCtx, conn, typeQNs)
		})
		if getErr3 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("types", typeQNs))
			return getErr3
		}
		envIDs := typedef.CollectEnv(maps.Values(typeDefs))
		ctxIDs := CollectCtx(maps.Values(evalSnap.LinearVars))
		typeExprs, getErr4 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (map[contkey.ADT]typedef.ExprRec, error) {
			return s.typeDefRepo.SelectExprEnv(txCtx, conn, append(envIDs, ctxIDs...))
		})
		if getErr4 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("env", envIDs), slog.Any("ctx", ctxIDs))
			return getErr4
		}
		procEnv := Env{TypeDefs: typeDefs, TypeExprs: typeExprs}
		procCtx := convertToCtx(maps.Values(evalSnap.LinearVars), typeExprs)
		// type checking
		err = s.checkType(procEnv, procCtx, evalSnap, exprSpec)
		if err != nil {
			s.log.Error("step taking failed", execAttr)
			return err
		}
		// step taking
		result, err := s.takeWith(ctx, procEnv, evalSnap, exprSpec)
		if err != nil {
			s.log.Error("step taking failed", execAttr)
			return err
		}
		if len(result.Communication.Acts) > 0 || (result.Communication.OffsetNr != nil && !result.Communication.OffsetNr.IsEmpty()) {
			providerExecRef := execroot.RootRef{ExecID: result.Communication.ProviderExecID, ExecRN: result.Communication.ProviderExecRN}
			if providerExecRef.ExecID == evalSnap.RootRef.ExecID {
				if providerExecRef.ExecRN != evalSnap.RootRef.ExecRN {
					return fmt.Errorf("provider execution root snapshot changed: expected revision %v, got %v", providerExecRef.ExecRN, evalSnap.RootRef.ExecRN)
				}
			} else {
				result.Mod.ExecRefs = append(result.Mod.ExecRefs, providerExecRef)
			}
		}
		err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			if len(result.Communication.Acts) > 0 ||
				(result.Communication.OffsetNr != nil && !result.Communication.OffsetNr.IsEmpty()) {
				if err := s.commRepo.ModifyRec(txCtx, conn, result.Communication); err != nil {
					s.log.Error("Communication modification failed", execAttr)
					return err
				}
			}
			if err := s.execEvalRepo.ModifyRec(txCtx, conn, result.Mod); err != nil {
				s.log.Error("step taking failed", execAttr)
				return err
			}
			return nil
		})
		if err != nil {
			s.log.Error("step taking failed", execAttr)
			return err
		}
		// next values
		if len(result.Effects.Steps) > 0 {
			nextSpec := result.Effects.Steps[len(result.Effects.Steps)-1]
			execRef = nextSpec.RootRef
			exprSpec = nextSpec.ProcExpr
		}
	}
	s.log.Debug("step taking succeed", execAttr)
	return nil
}

func CollectCtx(chnls iter.Seq[execvar.LinearRec]) []contkey.ADT {
	return nil
}

func convertToCtx(chnlBinds iter.Seq[execvar.LinearRec], typeExprs map[contkey.ADT]typedef.ExprRec) typedef.Context {
	assets := make(map[symbol.ADT]typedef.ExprRec, 1)
	liabs := make(map[symbol.ADT]typedef.ExprRec, 1)
	for bind := range chnlBinds {
		if bind.ChnlBS == execvar.LiabSide {
			liabs[bind.ChnlPH] = typeExprs[bind.ExprCK]
		} else {
			assets[bind.ChnlPH] = typeExprs[bind.ExprCK]
		}
	}
	return typedef.Context{Assets: assets, Liabs: liabs}
}

func errOptimisticUpdate(got seqnum.ADT) error {
	return fmt.Errorf("entity concurrent modification: got revision %v", got)
}

func errMissingPool(want uniqsym.ADT) error {
	return fmt.Errorf("pool missing in env: %v", want)
}

func errMissingSig(want identity.ADT) error {
	return fmt.Errorf("sig missing in env: %v", want)
}

func errMissingRole(want uniqsym.ADT) error {
	return fmt.Errorf("role missing in env: %v", want)
}
