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

type resolveDescRootRepo struct{ importee descroot.RootRec }

func (r resolveDescRootRepo) AddRec(context.Context, tx.Conn, descroot.RootRec) error {
	panic("unexpected AddRec")
}

func (r resolveDescRootRepo) GetRecByID(_ context.Context, _ tx.Conn, id identity.ADT) (descroot.RootRec, error) {
	if id == r.importee.DescRef.DescID {
		return r.importee, nil
	}
	panic("unexpected GetRecByID")
}

func (resolveDescRootRepo) GetRecByNS(context.Context, tx.Conn, uniqsym.ADT) (descroot.RootRec, error) {
	panic("unexpected GetRecByNS")
}

func (resolveDescRootRepo) TouchRef(context.Context, tx.Conn, descroot.RootRef) error {
	panic("unexpected TouchRef")
}

type resolveDescImpRepo struct{ importRec descimp.ImportRec }

func (resolveDescImpRepo) AddImportRec(context.Context, tx.Conn, descimp.ImportRec) error {
	panic("unexpected AddImportRec")
}

func (r resolveDescImpRepo) GetImportRecByAliasQN(_ context.Context, _ tx.Conn, aliasQN uniqsym.ADT) (descimp.ImportRec, error) {
	if aliasQN.Equal(r.importRec.AliasQN) {
		return r.importRec, nil
	}
	return descimp.ImportRec{}, descimp.ErrDoesNotExist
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

	aliasQN := consumerNS.New("shared")
	importeeRef := descroot.New()
	root := descroot.RootRec{DescRef: descroot.New(), DescNS: consumerNS}
	importee := descroot.RootRec{DescRef: importeeRef, DescNS: importeeNS}
	svc := service{
		descRootRepo: resolveDescRootRepo{importee: importee},
		descImpRepo:  resolveDescImpRepo{importRec: descimp.ImportRec{ImporteeRef: importeeRef, AliasQN: aliasQN}},
	}

	localQN := descroot.TypeQN(consumerNS, "Local")
	importedQN := qualsym.New(symbol.New("Provider")).Qualify(symbol.New("shared"))
	localRef := qualsym.New(symbol.New("Local"))
	resolved, queryQNs, err := svc.resolveTypeQNs(context.Background(), tx.Conn{}, root, []qualsym.ADT{localRef, importedQN})
	if err != nil {
		t.Fatalf("resolveTypeQNs() error = %v", err)
	}
	if !resolved[localRef].QN.Equal(localQN) || resolved[localRef].DescID != root.DescRef.DescID {
		t.Fatalf("local Type resolution = %#v", resolved[localRef])
	}

	wantImportedQN := descroot.TypeQN(importeeNS, "Provider")
	if !resolved[importedQN].QN.Equal(wantImportedQN) || resolved[importedQN].DescID != importeeRef.DescID {
		t.Fatalf("imported Type resolution = %#v, want QN %s and Description %s", resolved[importedQN], uniqsym.ConvertToString(wantImportedQN), importeeRef.DescID)
	}
	if len(queryQNs) != 2 || !queryQNs[0].Equal(localQN) || !queryQNs[1].Equal(wantImportedQN) {
		t.Fatalf("queryQNs = %v, want local and resolved imported Type QNs", queryQNs)
	}
}
