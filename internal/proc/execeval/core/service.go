package core

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"reflect"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	execroot "orglang/go-engine/internal/adt/execroot/core"
	execvar "orglang/go-engine/internal/adt/execvar/core"
	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
	commact "orglang/go-engine/internal/proc/commact/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
	execcomm "orglang/go-engine/internal/proc/execcomm/core"
	execstep "orglang/go-engine/internal/proc/execstep/core"
)

type API interface {
	Take(context.Context, execstep.StepSpec) error
	RetrieveSnap(context.Context, execroot.RootPtr) (EvalVarsSnap, error)
	ListExecutions(context.Context, identity.ADT) ([]execroot.RootPtr, error)
}
type service struct {
	execEvalRepo Repo
	commRepo     execcomm.Repo
	termRepo     descterm.TermRepo
	decRepo      descterm.DecRepo
	typeRepo     desctype.TypeRepo
	exprRepo     desctype.ExprRepo
	transactor   tx.Transactor
	log          *slog.Logger
}

func newAPI() API { return new(service) }
func NewService(execEvalRepo Repo, commRepo execcomm.Repo, termRepo descterm.TermRepo, decRepo descterm.DecRepo, typeRepo desctype.TypeRepo, exprRepo desctype.ExprRepo, transactor tx.Transactor, log *slog.Logger) API {
	name := slog.String("name", reflect.TypeFor[service]().Name())
	return &service{execEvalRepo: execEvalRepo, commRepo: commRepo, termRepo: termRepo, decRepo: decRepo, typeRepo: typeRepo, exprRepo: exprRepo, transactor: transactor, log: log.With(name)}
}
func (s *service) RetrieveSnap(ctx context.Context, ref execroot.RootPtr) (EvalVarsSnap, error) {
	rec, err := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (EvalSnap, error) {
		return s.execEvalRepo.GetSnapByRootPtr(txCtx, conn, ref)
	})
	if err != nil {
		return EvalVarsSnap{}, err
	}
	return EvalVarsSnap{
		EvalID:     rec.EvalPtr.EvalID,
		ExecPtr:    rec.EvalPtr.RootPtr,
		LinearVars: execvar.IndexValuesByKey(ChnlPH, rec.LinearVars),
	}, nil
}
func ErrMissingChnl(want symbol.ADT) error { return fmt.Errorf("channel missing in cfg: %v", want) }

func (s *service) Take(ctx context.Context, spec execstep.StepSpec) (err error) {
	execAttr := slog.Any("proc", spec.ExecPtr)
	s.log.Debug("step taking started", execAttr, slog.Any("expr", spec.ProcExpr))
	execPtr := spec.ExecPtr
	exprSpec := spec.ProcExpr
	for exprSpec != nil {
		evalSnap, getErr1 := s.RetrieveSnap(ctx, execPtr)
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
				term, e := s.termRepo.GetTermByPtr(txCtx, conn, descterm.TermPtr{TermID: id})
				if e != nil {
					return struct{}{}, e
				}
				if _, e = s.decRepo.GetDecByPtr(txCtx, conn, term.TermPtr); e != nil {
					return struct{}{}, e
				}
				typeQNs = append(typeQNs, term.TermQN)
			}
			return struct{}{}, nil
		})
		if getErr2 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("decs", decIDs))
			return getErr2
		}
		typeDefs, getErr3 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (map[uniqsym.ADT]desctype.DefRec, error) {
			recs, e := s.typeRepo.GetTypesByQNs(txCtx, conn, typeQNs)
			if e != nil {
				return nil, e
			}
			defs := make(map[uniqsym.ADT]desctype.DefRec, len(typeQNs))
			for _, qn := range typeQNs {
				rec, ok := recs[qn]
				if !ok {
					return nil, fmt.Errorf("%w: %v", desctype.ErrTypeMissing, qn)
				}
				if rec.ExprCK.IsEmpty() {
					return nil, fmt.Errorf("%w: %v", desctype.ErrDefMissing, qn)
				}
				defs[qn] = desctype.DefRec{TypePtr: rec.TypePtr, TypeQN: rec.TypeQN, ExprCK: rec.ExprCK.Get()}
			}
			return defs, nil
		})
		if getErr3 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("types", typeQNs))
			return getErr3
		}
		envIDs := desctype.CollectEnv(maps.Values(typeDefs))
		ctxIDs := CollectCtx(maps.Values(evalSnap.LinearVars))
		typeExprs, getErr4 := tx.Implicit(ctx, s.transactor, func(txCtx context.Context, conn tx.Conn) (map[contkey.ADT]desctype.ExprRec, error) {
			result := make(map[contkey.ADT]desctype.ExprRec, len(envIDs)+len(ctxIDs))
			for _, key := range append(envIDs, ctxIDs...) {
				expr, e := s.exprRepo.GetExprByCK(txCtx, conn, key)
				if e != nil {
					return nil, e
				}
				rec, e := desctype.ConvertSpecToRec(expr)
				if e != nil {
					return nil, e
				}
				result[key] = rec
			}
			return result, nil
		})
		if getErr4 != nil {
			s.log.Error("step taking failed", execAttr, slog.Any("env", envIDs), slog.Any("ctx", ctxIDs))
			return getErr4
		}
		procTypeEnv := TypeEnv{TypeDefs: typeDefs, TypeExprs: typeExprs}
		procCtx := convertToCtx(maps.Values(evalSnap.LinearVars), typeExprs)
		if err = s.checkType(procTypeEnv, procCtx, evalSnap, exprSpec); err != nil {
			s.log.Error("step taking failed", execAttr)
			return err
		}
		result, e := s.takeWith(ctx, procTypeEnv, evalSnap, exprSpec)
		if e != nil {
			s.log.Error("step taking failed", execAttr)
			return e
		}
		for i := range result.Mod.LinearVars {
			if result.Mod.LinearVars[i].ExecPtr.ExecID == evalSnap.EvalPtr.RootPtr.ExecID {
				result.Mod.LinearVars[i].EvalID = evalSnap.EvalPtr.EvalID
			}
		}
		if len(result.Communication.Acts) > 0 || (result.Communication.OffsetNr != nil && !result.Communication.OffsetNr.IsEmpty()) {
			providerRootPtr := execroot.RootPtr{ExecID: result.Communication.ProviderExecID, ExecRN: result.Communication.ProviderExecRN}
			if providerRootPtr.ExecID == evalSnap.EvalPtr.RootPtr.ExecID {
				if providerRootPtr.ExecRN != evalSnap.EvalPtr.RootPtr.ExecRN {
					return fmt.Errorf("provider execution root snapshot changed: expected revision %v, got %v", providerRootPtr.ExecRN, evalSnap.EvalPtr.RootPtr.ExecRN)
				}
			} else {
				result.Mod.ExecPtrs = append(result.Mod.ExecPtrs, providerRootPtr)
			}
		}
		err = s.transactor.ExplicitTx(ctx, func(txCtx context.Context, conn tx.Conn) error {
			if len(result.Communication.Acts) > 0 || (result.Communication.OffsetNr != nil && !result.Communication.OffsetNr.IsEmpty()) {
				if e := s.commRepo.ModifyRec(txCtx, conn, result.Communication); e != nil {
					s.log.Error("Communication modification failed", execAttr)
					return e
				}
			}
			if e := s.execEvalRepo.ModifyRec(txCtx, conn, result.Mod); e != nil {
				s.log.Error("step taking failed", execAttr)
				return e
			}
			return nil
		})
		if err != nil {
			s.log.Error("step taking failed", execAttr)
			return err
		}
		if len(result.Effects.Steps) > 0 {
			next := result.Effects.Steps[len(result.Effects.Steps)-1]
			execPtr = next.ExecPtr
			exprSpec = next.ProcExpr
		} else {
			exprSpec = nil
		}
	}
	s.log.Debug("step taking succeed", execAttr)
	return nil
}
func CollectCtx(chnls iter.Seq[execvar.LinearRec]) []contkey.ADT {
	ids := make([]contkey.ADT, 0)
	for chnl := range chnls {
		ids = append(ids, chnl.ExprCK)
	}
	return ids
}
func convertToCtx(chnlBinds iter.Seq[execvar.LinearRec], typeExprs map[contkey.ADT]desctype.ExprRec) desctype.Context {
	assets := make(map[symbol.ADT]desctype.ExprRec, 1)
	liabs := make(map[symbol.ADT]desctype.ExprRec, 1)
	for bind := range chnlBinds {
		if bind.ChnlSide == execvar.LiabSide {
			liabs[bind.ChnlPH] = typeExprs[bind.ExprCK]
		} else {
			assets[bind.ChnlPH] = typeExprs[bind.ExprCK]
		}
	}
	return desctype.Context{Assets: assets, Liabs: liabs}
}
func errOptimisticUpdate(got seqnum.ADT) error {
	return fmt.Errorf("entity concurrent modification: got revision %v", got)
}
func errMissingPool(want uniqsym.ADT) error { return fmt.Errorf("pool missing in env: %v", want) }
func errMissingSig(want identity.ADT) error { return fmt.Errorf("sig missing in env: %v", want) }
func errMissingRole(want uniqsym.ADT) error { return fmt.Errorf("role missing in env: %v", want) }
