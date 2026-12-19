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
	execvar "orglang/go-engine/internal/adt/execvar/core"

	procdescterm "orglang/go-engine/internal/proc/descterm/core"
	procexeceval "orglang/go-engine/internal/proc/execeval/core"
)

type API interface {
	Run(context.Context, EvalSpec) (execroot.EvalPtr, error)
	Take(context.Context, StepSpec) error
	Spawn(context.Context, StepSpec) (execroot.EvalPtr, error)
	ListExecutions(context.Context, identity.ADT) ([]execroot.EvalPtr, error)
}

type Broker interface {
	Subscribe(api API)
	SendSpec(StepSpec) error
}

type service struct {
	execEvalRepo     Repo
	execEvalBroker   Broker
	execVarRepo      VarRepo
	commRepo         execcomm.Repo
	exprRepo         desctype.ExprRepo
	procEvalRepo     procexeceval.Repo
	procTermRepo     procdescterm.TermRepo
	termRepo         descterm.TermRepo
	decRepo          descterm.DecRepo
	sigRepo          descterm.SigRepo
	execRootRepo     execroot.Repo
	procExecRootRepo execroot.Repo
	transactor       tx.Transactor
	log              *slog.Logger
}

func newAPI() API { return new(service) }

type ServiceDeps struct {
	ExecEvalRepo     Repo
	ExecEvalBroker   Broker
	ExecVarRepo      VarRepo
	ExecCommRepo     execcomm.Repo
	ExprRepo         desctype.ExprRepo
	ProcEvalRepo     procexeceval.Repo
	ProcTermRepo     procdescterm.TermRepo
	TermRepo         descterm.TermRepo
	DecRepo          descterm.DecRepo
	SigRepo          descterm.SigRepo
	ExecRootRepo     execroot.Repo
	ProcExecRootRepo execroot.Repo
	Transactor       tx.Transactor
	Logger           *slog.Logger
}

func NewService(deps ServiceDeps) API {
	name := slog.String("name", reflect.TypeFor[service]().Name())
	return &service{
		execEvalRepo:     deps.ExecEvalRepo,
		execEvalBroker:   deps.ExecEvalBroker,
		execVarRepo:      deps.ExecVarRepo,
		commRepo:         deps.ExecCommRepo,
		exprRepo:         deps.ExprRepo,
		procEvalRepo:     deps.ProcEvalRepo,
		procTermRepo:     deps.ProcTermRepo,
		termRepo:         deps.TermRepo,
		decRepo:          deps.DecRepo,
		sigRepo:          deps.SigRepo,
		execRootRepo:     deps.ExecRootRepo,
		procExecRootRepo: deps.ProcExecRootRepo,
		transactor:       deps.Transactor,
		log:              deps.Logger.With(name),
	}
}
