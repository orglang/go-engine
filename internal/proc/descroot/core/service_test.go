package core

import (
	"testing"

	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/symbol"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	termsig "orglang/go-engine/internal/adt/termsig/core"
)

func TestValidateNamesAllowsInitialDeclarationAndDefinitionPairs(t *testing.T) {
	spec := EditDescSpec{
		TypeDeclarations: []typesig.SigSpec{{TypeName: symbol.New("Channel")}},
		TypeDefinitions:  []TypeDefinitionSpec{{Name: symbol.New("Channel")}},
		TermDeclarations: []termsig.SigSpec{{TermName: symbol.New("Run")}},
		TermDefinitions:  []TermDefinitionSpec{{Name: symbol.New("Run")}},
		Imports:          []descimp.ImportSpec{{AliasName: symbol.New("Library")}},
	}
	if err := validateNames(spec); err != nil {
		t.Fatalf("valid declaration/definition pairs rejected: %v", err)
	}
}

func TestValidateNamesRejectsTypeTermCollision(t *testing.T) {
	spec := EditDescSpec{
		TypeDeclarations: []typesig.SigSpec{{TypeName: symbol.New("Shared")}},
		TermDefinitions:  []TermDefinitionSpec{{Name: symbol.New("Shared")}},
	}
	if err := validateNames(spec); err == nil {
		t.Fatal("expected Type/Term name collision to be rejected")
	}
}

func TestValidateNamesRejectsDuplicateImportAlias(t *testing.T) {
	spec := EditDescSpec{
		Imports: []descimp.ImportSpec{
			{AliasName: symbol.New("Lib")},
			{AliasName: symbol.New("Lib")},
		},
	}
	if err := validateNames(spec); err == nil {
		t.Fatal("expected duplicate import alias to be rejected")
	}
}

func TestValidateNamesRejectsImportAliasCollision(t *testing.T) {
	spec := EditDescSpec{
		TypeDeclarations: []typesig.SigSpec{{TypeName: symbol.New("Lib")}},
		Imports:          []descimp.ImportSpec{{AliasName: symbol.New("Lib")}},
	}
	if err := validateNames(spec); err == nil {
		t.Fatal("expected import alias/local Type collision to be rejected")
	}
}

func TestHasChanges(t *testing.T) {
	if hasChanges(EditDescSpec{}) {
		t.Fatal("empty edit must not advance an existing Description revision")
	}
	if !hasChanges(EditDescSpec{TypeDeclarations: []typesig.SigSpec{{TypeName: symbol.New("Channel")}}}) {
		t.Fatal("edit with a Type Declaration must advance the Description revision")
	}
}
