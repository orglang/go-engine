package descroot

import (
	"context"
	"errors"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	"orglang/go-engine/internal/lib/tx"
)

func TestNew(t *testing.T) {
	t.Parallel()
	ref := New()
	if ref.DescID.IsEmpty() || ref.DescRN == 0 {
		t.Fatalf("New() = %#v, want non-empty identity and revision", ref)
	}
}

func TestTypeQN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		descNS   string
		typeName symbol.ADT
		want     string
	}{
		{name: "namespace and local name", descNS: "org.example", typeName: "Address", want: "org.example.Address"},
		{name: "root namespace", descNS: "", typeName: "Address", want: "Address"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ns uniqsym.ADT
			var err error
			if tt.descNS != "" {
				ns, err = uniqsym.ConvertFromString(tt.descNS)
				if err != nil {
					t.Fatalf("ConvertFromString() error = %v", err)
				}
			}
			got := TypeQN(ns, tt.typeName)
			if value := uniqsym.ConvertToString(got); value != tt.want {
				t.Fatalf("TypeQN() = %q, want %q", value, tt.want)
			}
		})
	}
}

func TestImportQN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		descNS    string
		aliasName symbol.ADT
		want      string
	}{
		{name: "namespace and alias", descNS: "org.example", aliasName: "common", want: "org.example.common"},
		{name: "root namespace", aliasName: "common", want: "common"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ns uniqsym.ADT
			var err error
			if tt.descNS != "" {
				ns, err = uniqsym.ConvertFromString(tt.descNS)
				if err != nil {
					t.Fatalf("ConvertFromString() error = %v", err)
				}
			}
			got := ImportQN(ns, tt.aliasName)
			if value := uniqsym.ConvertToString(got); value != tt.want {
				t.Fatalf("ImportQN() = %q, want %q", value, tt.want)
			}
		})
	}
}

type importSpecRepo struct {
	source RootRec
}

func (r importSpecRepo) AddRec(context.Context, tx.Conn, RootRec) error { panic("unexpected AddRec") }
func (r importSpecRepo) GetRec(context.Context, tx.Conn, identity.ADT) (RootRec, error) {
	panic("unexpected GetRec")
}
func (r importSpecRepo) GetRecByNS(_ context.Context, _ tx.Conn, descNS uniqsym.ADT) (RootRec, error) {
	if descNS.Equal(r.source.DescNS) {
		return r.source, nil
	}
	return RootRec{}, ErrDoesNotExist
}
func (r importSpecRepo) AddImportRec(context.Context, tx.Conn, identity.ADT, ImportRec) error {
	panic("unexpected AddImportRec")
}
func (r importSpecRepo) GetImportRecByAliasQN(context.Context, tx.Conn, uniqsym.ADT) (ImportRec, error) {
	panic("unexpected GetImportRecByAliasQN")
}
func (r importSpecRepo) TouchRef(context.Context, tx.Conn, RootRef) error {
	panic("unexpected TouchRef")
}

func TestResolveImportSpec(t *testing.T) {
	t.Parallel()

	importerNS, err := uniqsym.ConvertFromString("org.consumer")
	if err != nil {
		t.Fatal(err)
	}
	sourceNS, err := uniqsym.ConvertFromString("org.shared")
	if err != nil {
		t.Fatal(err)
	}
	importer := RootRec{DescRef: New(), DescNS: importerNS}
	source := RootRec{DescRef: New(), DescNS: sourceNS}
	got, err := ResolveImportSpec(context.Background(), tx.Conn{}, importSpecRepo{source: source}, importer, ImportSpec{
		DescNS: sourceNS, AliasName: "common",
	})
	if err != nil {
		t.Fatalf("ResolveImportSpec() error = %v", err)
	}
	if got.DescRef != source.DescRef {
		t.Fatalf("ResolveImportSpec() DescRef = %#v, want %#v", got.DescRef, source.DescRef)
	}
	wantAliasQN := ImportQN(importerNS, "common")
	if !got.AliasQN.Equal(wantAliasQN) {
		t.Fatalf("ResolveImportSpec() AliasQN = %s, want %s", got.AliasQN, wantAliasQN)
	}

	_, err = ResolveImportSpec(context.Background(), tx.Conn{}, importSpecRepo{source: importer}, importer, ImportSpec{
		DescNS: importerNS, AliasName: "self",
	})
	if !errors.Is(err, ErrImportSelfReference) {
		t.Fatalf("ResolveImportSpec() self-import error = %v, want %v", err, ErrImportSelfReference)
	}
}
