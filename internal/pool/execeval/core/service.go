package core

import (
	"context"
	"log/slog"
	"reflect"

	"orglang/go-engine/internal/lib/tx"

	execroot "orglang/go-engine/internal/adt/execroot/core"
	identity "orglang/go-engine/internal/adt/identity/core"

	descterm "orglang/go-engine/internal/pool/descterm/core"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	execcomm "orglang/go-engine/internal/pool/execcomm/core"
	execstep "orglang/go-engine/internal/pool/execstep/core"
	execvar "orglang/go-engine/internal/pool/execvar/core"

	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

type API interface {
	Run(context.Context, EvalSpec) (execroot.RootRef, error) // aka Create
	Take(context.Context, execstep.StepSpec) error
	Spawn(context.Context, execstep.StepSpec) (execroot.RootRef, error)
	ListExecutions(context.Context, identity.ADT) ([]execroot.RootRef, error)
}

type Broker interface {
	Subscribe(api API)
	SendSpec(execstep.StepSpec) error
}

type service struct {
	execEvalRepo   Repo
	execEvalBroker Broker
	execVarRepo    execvar.Repo
	commRepo       execcomm.Repo
	exprRepo       desctype.ExprRepo
	procEvalRepo   procexeceval.Repo
	termRepo       descterm.TermRepo
	decRepo        descterm.DecRepo
	sigRepo        descterm.SigRepo
	execRootRepo   execroot.Repo
	transactor     tx.Transactor
	log            *slog.Logger
}

// for compilation purposes
func newAPI() API {
	return new(service)
}

type ServiceDeps struct {
	ExecEvalRepo   Repo
	ExecEvalBroker Broker
	ExecVarRepo    execvar.Repo
	ExecCommRepo   execcomm.Repo
	ExprRepo       desctype.ExprRepo
	ProcEvalRepo   procexeceval.Repo
	TermRepo       descterm.TermRepo
	DecRepo        descterm.DecRepo
	SigRepo        descterm.SigRepo
	ExecRootRepo   execroot.Repo
	Transactor     tx.Transactor
	Logger         *slog.Logger
}

func NewService(deps ServiceDeps) API {
	name := slog.String("name", reflect.TypeFor[service]().Name())
	return &service{
		deps.ExecEvalRepo, deps.ExecEvalBroker, deps.ExecVarRepo,
		deps.ExecCommRepo, deps.ExprRepo, deps.ProcEvalRepo, deps.TermRepo, deps.DecRepo, deps.SigRepo,
		deps.ExecRootRepo,
		deps.Transactor, deps.Logger.With(name),
	}
}
