package core

import (
	"context"
	"testing"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolveDescImpRepo struct {
	aliasQN      uniqsym.ADT
	importeeRoot descroot.RootRec
}

func (resolveDescImpRepo) AddImportRec(context.Context, tx.Conn, descimp.ImportRec) error {
	panic("unexpected AddImportRec")
}

func (resolveDescImpRepo) GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (descimp.ImportRec, error) {
	panic("unexpected GetImportRecByAliasQN")
}

func (r resolveDescImpRepo) GetImporteeRootRecByAliasQN(_ context.Context, _ tx.Conn, aliasQN uniqsym.ADT) (descroot.RootRec, error) {
	if aliasQN.Equal(r.aliasQN) {
		return r.importeeRoot, nil
	}
	return descroot.RootRec{}, descimp.ErrDoesNotExist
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

	root := descroot.RootRec{DescRef: descroot.New(), DescNS: consumerNS}
	importee := descroot.RootRec{DescRef: descroot.New(), DescNS: importeeNS}
	aliasQN := consumerNS.New("shared")
	svc := service{descImpRepo: resolveDescImpRepo{aliasQN: aliasQN, importeeRoot: importee}}

	importedQN := qualsym.New(symbol.New("Provider")).Qualify(symbol.New("shared"))
	localRef := qualsym.New(symbol.New("Local"))
	resolved, err := svc.resolveDescRoots(context.Background(), tx.Conn{}, root, []qualsym.ADT{localRef, importedQN})
	if err != nil {
		t.Fatalf("resolveDescRoots() error = %v", err)
	}
	if resolved[localRef].DescRef.DescID != root.DescRef.DescID || !resolved[localRef].DescNS.Equal(consumerNS) {
		t.Fatalf("local Description root = %#v", resolved[localRef])
	}

	if resolved[importedQN].DescRef.DescID != importee.DescRef.DescID || !resolved[importedQN].DescNS.Equal(importeeNS) {
		t.Fatalf("imported Description root = %#v", resolved[importedQN])
	}
}
