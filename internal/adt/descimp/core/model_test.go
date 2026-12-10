package core

import (
	"errors"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestNewVarRec(t *testing.T) {
	t.Parallel()

	importerNS, err := uniqsym.ConvertFromString("org.consumer")
	if err != nil {
		t.Fatal(err)
	}
	importeeNS, err := uniqsym.ConvertFromString("org.shared")
	if err != nil {
		t.Fatal(err)
	}
	importer := descroot.RootRec{RootPtr: descroot.New(), DescNS: importerNS}
	importee := descroot.RootRec{RootPtr: descroot.New(), DescNS: importeeNS}

	got, err := newVarRec(importer, importee, VarSpec{DescNS: importeeNS, AliasName: "common"})
	if err != nil {
		t.Fatalf("newVarRec() error = %v", err)
	}
	if got.ImporterPtr != importer.RootPtr || got.ImporteePtr != importee.RootPtr || got.ImportID.IsEmpty() || !got.DescNS.Equal(importeeNS) {
		t.Fatalf("newVarRec() = %#v", got)
	}
	if want := importerNS.New("common"); !got.AliasQN.Equal(want) {
		t.Fatalf("AliasQN = %s, want %s", got.AliasQN, want)
	}

	_, err = newVarRec(importer, importer, VarSpec{DescNS: importerNS, AliasName: "self"})
	if !errors.Is(err, ErrSelfReference) {
		t.Fatalf("self-import error = %v, want %v", err, ErrSelfReference)
	}
}
