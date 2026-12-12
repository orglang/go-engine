package core

import (
	"context"
	"testing"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolveDescImpRepo struct {
	aliasQN      uniqsym.ADT
	importeeRoot descroot.RootRec
}

func (resolveDescImpRepo) AddRec(context.Context, tx.Conn, descimp.VarRec) error {
	panic("unexpected AddRec")
}

func (r resolveDescImpRepo) GetRecByAliasQN(_ context.Context, _ tx.Conn, aliasQN uniqsym.ADT) (descimp.VarRec, error) {
	if aliasQN.Equal(r.aliasQN) {
		return descimp.VarRec{ImporteePtr: r.importeeRoot.RootPtr}, nil
	}
	return descimp.VarRec{}, descimp.ErrDoesNotExist
}

func (resolveDescImpRepo) GetRecsByImporterPtr(context.Context, tx.Conn, descroot.RootPtr) ([]descimp.VarRec, error) {
	panic("unexpected GetRecsByImporterPtr")
}

func (resolveDescImpRepo) UpsertRecs(context.Context, tx.Conn, []descimp.VarRec) error {
	panic("unexpected UpsertRecs")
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
	svc := service{descImpRepo: resolveDescImpRepo{aliasQN: aliasQN, importeeRoot: importee}, descRootRepo: resolveDescRootRepo{root: importee}}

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
