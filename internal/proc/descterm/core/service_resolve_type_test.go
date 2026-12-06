package core

import (
	"context"
	"testing"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolveDescRootRepo struct{ source descroot.RootRec }

func (r resolveDescRootRepo) AddRec(context.Context, tx.Conn, descroot.RootRec) error {
	panic("unexpected AddRec")
}

func (r resolveDescRootRepo) GetRecByID(_ context.Context, _ tx.Conn, id identity.ADT) (descroot.RootRec, error) {
	if id == r.source.DescRef.DescID {
		return r.source, nil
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
	sourceNS, err := uniqsym.ConvertFromString("org.shared")
	if err != nil {
		t.Fatal(err)
	}

	aliasQN := consumerNS.New("shared")
	sourceRef := descroot.New()
	root := descroot.RootRec{DescRef: descroot.New(), DescNS: consumerNS}
	source := descroot.RootRec{DescRef: sourceRef, DescNS: sourceNS}
	svc := service{
		descRootRepo: resolveDescRootRepo{source: source},
		descImpRepo:  resolveDescImpRepo{importRec: descimp.ImportRec{DescRef: sourceRef, AliasQN: aliasQN}},
	}

	localQN := descroot.TypeQN(consumerNS, "Local")
	importedQN := aliasQN.New("Provider")
	resolved, queryQNs, err := svc.resolveTypeQNs(context.Background(), tx.Conn{}, root, []uniqsym.ADT{localQN, importedQN})
	if err != nil {
		t.Fatalf("resolveTypeQNs() error = %v", err)
	}
	if !resolved[localQN].QN.Equal(localQN) || resolved[localQN].DescID != root.DescRef.DescID {
		t.Fatalf("local Type resolution = %#v", resolved[localQN])
	}

	wantImportedQN := descroot.TypeQN(sourceNS, "Provider")
	if !resolved[importedQN].QN.Equal(wantImportedQN) || resolved[importedQN].DescID != sourceRef.DescID {
		t.Fatalf("imported Type resolution = %#v, want QN %s and Description %s", resolved[importedQN], uniqsym.ConvertToString(wantImportedQN), sourceRef.DescID)
	}
	if len(queryQNs) != 2 || !queryQNs[0].Equal(localQN) || !queryQNs[1].Equal(wantImportedQN) {
		t.Fatalf("queryQNs = %v, want local and resolved imported Type QNs", queryQNs)
	}
}
