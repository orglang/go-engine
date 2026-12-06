package core

import (
	"context"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

type resolveDescRootRepo struct {
	importRec descroot.ImportRec
	source    descroot.RootRec
}

func (r resolveDescRootRepo) AddRec(context.Context, tx.Conn, descroot.RootRec) error { panic("unexpected AddRec") }
func (r resolveDescRootRepo) GetRec(_ context.Context, _ tx.Conn, id identity.ADT) (descroot.RootRec, error) {
	if id == r.source.DescRef.DescID {
		return r.source, nil
	}
	panic("unexpected GetRec")
}
func (r resolveDescRootRepo) GetRecByNS(context.Context, tx.Conn, uniqsym.ADT) (descroot.RootRec, error) {
	panic("unexpected GetRecByNS")
}
func (r resolveDescRootRepo) AddImportRec(context.Context, tx.Conn, identity.ADT, descroot.ImportRec) error {
	panic("unexpected AddImportRec")
}
func (r resolveDescRootRepo) GetImportRecByAliasQN(_ context.Context, _ tx.Conn, aliasQN uniqsym.ADT) (descroot.ImportRec, error) {
	if aliasQN.Equal(r.importRec.AliasQN) {
		return r.importRec, nil
	}
	return descroot.ImportRec{}, descroot.ErrImportDoesNotExist
}
func (r resolveDescRootRepo) TouchRef(context.Context, tx.Conn, descroot.RootRef) error {
	panic("unexpected TouchRef")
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
	aliasQN := descroot.ImportQN(consumerNS, "shared")
	sourceRef := descroot.New()
	root := descroot.RootRec{DescRef: descroot.New(), DescNS: consumerNS}
	source := descroot.RootRec{DescRef: sourceRef, DescNS: sourceNS}
	svc := service{descRootRepo: resolveDescRootRepo{
		importRec: descroot.ImportRec{DescRef: sourceRef, AliasQN: aliasQN},
		source:    source,
	}}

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
