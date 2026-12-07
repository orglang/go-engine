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
	aliasQN     uniqsym.ADT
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

func TestResolveTypeQNs(t *testing.T) {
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

	localQN := descroot.TypeQN(consumerNS, "Local")
	importedQN := qualsym.New(symbol.New("Provider")).Qualify(symbol.New("shared"))
	localRef := qualsym.New(symbol.New("Local"))
	resolved, err := svc.resolveTypeQNs(context.Background(), tx.Conn{}, root, []qualsym.ADT{localRef, importedQN})
	if err != nil {
		t.Fatalf("resolveTypeQNs() error = %v", err)
	}
	if !descroot.TypeQN(resolved[localRef].DescNS, localRef.Name()).Equal(localQN) || resolved[localRef].DescRef.DescID != root.DescRef.DescID {
		t.Fatalf("local Type resolution = %#v", resolved[localRef])
	}

	wantImportedQN := descroot.TypeQN(importeeNS, "Provider")
	if !descroot.TypeQN(resolved[importedQN].DescNS, importedQN.Name()).Equal(wantImportedQN) || resolved[importedQN].DescRef.DescID != importee.DescRef.DescID {
		t.Fatalf("imported Type resolution = %#v, want QN %s and Description %s", resolved[importedQN], uniqsym.ConvertToString(wantImportedQN), importee.DescRef.DescID)
	}
}
