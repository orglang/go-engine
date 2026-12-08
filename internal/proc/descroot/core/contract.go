package core

import (
	"context"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	"orglang/go-engine/internal/adt/uniqsym"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/lib/tx"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

type API interface {
	CreateDescription(context.Context, CreateDescriptionSpec) (descroot.RootRef, error)
}

type CreateDescriptionSpec struct {
	DescNS           uniqsym.ADT
	Imports          []descimp.ImportSpec
	TypeDeclarations []typesig.SigSpec
	TypeDefinitions  []TypeDefinitionSpec
	TermDeclarations []termsig.SigSpec
	TermDefinitions  []TermDefinitionSpec
}

type TypeDefinitionSpec struct {
	Name symbol.ADT
	Expr desctype.ExprSpec
}

type TermDefinitionSpec struct {
	Name symbol.ADT
	Expr descterm.ExprSpec
}

type service struct {
	rootRepo descroot.Repo
	importRepo descimp.Repo
	importService descimp.API
	typeAPI desctype.TxAPI
	termAPI descterm.TxAPI
	transactor tx.Transactor
}
