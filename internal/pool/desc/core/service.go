package core

import (
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	descrootcore "orglang/go-engine/internal/pool/descroot/core"
	"orglang/go-engine/internal/lib/tx"
	desctype "orglang/go-engine/internal/pool/desctype/core"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

type service struct {
	rootRepo descroot.Repo
	importRepo descimp.Repo
	typeRepo desctype.TypeRepo
	typeDecRepo desctype.DecRepo
	typeSigRepo desctype.SigRepo
	typeDefRepo desctype.DefRepo
	typeExprRepo desctype.ExprRepo
	termRepo descterm.TermRepo
	termDecRepo descterm.DecRepo
	termSigRepo descterm.SigRepo
	termDefRepo descterm.DefRepo
	termExprRepo descterm.ExprRepo
	transactor tx.Transactor
}

// ServiceDeps contains the repositories required to edit one Pool Description.
type ServiceDeps struct {
	RootRepo descroot.Repo
	ImportRepo descimp.Repo
	TypeRepo desctype.TypeRepo
	TypeDecRepo desctype.DecRepo
	TypeSigRepo desctype.SigRepo
	TypeDefRepo desctype.DefRepo
	TypeExprRepo desctype.ExprRepo
	TermRepo descterm.TermRepo
	TermDecRepo descterm.DecRepo
	TermSigRepo descterm.SigRepo
	TermDefRepo descterm.DefRepo
	TermExprRepo descterm.ExprRepo
	Transactor tx.Transactor
}

func NewService(deps ServiceDeps) descrootcore.API {
	return &service{
		rootRepo: deps.RootRepo, importRepo: deps.ImportRepo,
		typeRepo: deps.TypeRepo, typeDecRepo: deps.TypeDecRepo, typeSigRepo: deps.TypeSigRepo,
		typeDefRepo: deps.TypeDefRepo, typeExprRepo: deps.TypeExprRepo,
		termRepo: deps.TermRepo, termDecRepo: deps.TermDecRepo, termSigRepo: deps.TermSigRepo,
		termDefRepo: deps.TermDefRepo, termExprRepo: deps.TermExprRepo, transactor: deps.Transactor,
	}
}

var _ descrootcore.API = (*service)(nil)
