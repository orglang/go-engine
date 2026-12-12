package core

import (
	"context"
	"testing"

	"orglang/go-engine/internal/adt/impvar"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolveImpVarRepo struct {
	aliasQN      uniqsym.ADT
	importeeRoot descroot.RootRec
}

func (r resolveImpVarRepo) GetVarByAliasQN(_ context.Context, _ tx.Conn, aliasQN uniqsym.ADT) (impvar.Var, error) {
	if aliasQN.Equal(r.aliasQN) {
		return impvar.Var{Rec: impvar.VarRec{ImporteeID: r.importeeRoot.RootPtr.DescID}}, nil
	}
	return impvar.Var{}, impvar.ErrDoesNotExist
}

func (resolveImpVarRepo) GetVarsByImporterID(context.Context, tx.Conn, identity.ADT) ([]impvar.Var, error) {
	panic("unexpected GetVarsByImporterID")
}

func (resolveImpVarRepo) UpsertVars(context.Context, tx.Conn, uniqsym.ADT, []impvar.Var) error {
	panic("unexpected UpsertVars")
}

type resolveDescRootRepo struct {
	descroot.Repo
	root descroot.RootRec
}

func (r resolveDescRootRepo) GetRecByID(context.Context, tx.Conn, identity.ADT) (descroot.RootRec, error) {
	return r.root, nil
}

func TestResolveDescRoots(t *testing.T) {
	t.Parallel()

	consumerNS, err := uniqsym.ConvertFromString("org.consumer")
	if err != nil {
		t.Fatal(err)
	}
	importeeNS, err := uniqsym.ConvertFromString("org.shared")
	if err != nil {
		t.Fatal(err)
	}

	root := descroot.RootRec{RootPtr: descroot.New(), DescNS: consumerNS}
	importee := descroot.RootRec{RootPtr: descroot.New(), DescNS: importeeNS}
	aliasQN := consumerNS.New("shared")
	svc := service{impVarRepo: resolveImpVarRepo{aliasQN: aliasQN, importeeRoot: importee}, descRootRepo: resolveDescRootRepo{root: importee}}

	importedQN := qualsym.New(symbol.New("Provider")).Qualify(symbol.New("shared"))
	localRef := qualsym.New(symbol.New("Local"))
	resolved, err := svc.resolveDescRoots(context.Background(), tx.Conn{}, root, []qualsym.ADT{localRef, importedQN})
	if err != nil {
		t.Fatalf("resolveDescRoots() error = %v", err)
	}
	if resolved[localRef].RootPtr.DescID != root.RootPtr.DescID || !resolved[localRef].DescNS.Equal(consumerNS) {
		t.Fatalf("local Description root = %#v", resolved[localRef])
	}

	if resolved[importedQN].RootPtr.DescID != importee.RootPtr.DescID || !resolved[importedQN].DescNS.Equal(importeeNS) {
		t.Fatalf("imported Description root = %#v", resolved[importedQN])
	}
}
