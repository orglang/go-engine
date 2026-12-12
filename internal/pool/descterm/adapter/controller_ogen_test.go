package adapter

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
	"orglang/go-engine/internal/adt/qualsym"
	"orglang/go-engine/internal/adt/symbol"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	"orglang/go-engine/internal/adt/termvar"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func TestControllerOgenRejectsNilRequests(t *testing.T) {
	h := newControllerOgen(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := h.CreatePoolTermDeclaration(context.Background(), nil, ogenapi.CreatePoolTermDeclarationParams{}); err == nil {
		t.Fatal("CreatePoolTermDeclaration(nil) error = nil, want error")
	}
	if _, err := h.CreatePoolTermDefinition(context.Background(), nil, ogenapi.CreatePoolTermDefinitionParams{}); err == nil {
		t.Fatal("CreatePoolTermDefinition(nil) error = nil, want error")
	}
	if _, err := h.ExtendPoolDefinition(context.Background(), nil, ogenapi.ExtendPoolDefinitionParams{}); err == nil {
		t.Fatal("ExtendPoolDefinition(nil) error = nil, want error")
	}
}

func TestTermVarFromOgen(t *testing.T) {
	got, err := OgenTermVarToCore(ogenapi.AnyTermVarSpec{
		CommPh: ogenapi.AnySymbol("liability"),
		TypeQn: ogenapi.AnyUniqsym("acme.currency"),
	})
	if err != nil {
		t.Fatalf("convert term variable: %v", err)
	}
	if got.ChnlPH != "liability" || qualsym.ConvertToString(got.TypeQN) != "acme.currency" {
		t.Fatalf("unexpected term variable: %#v", got)
	}
}

func TestDefinitionSpecFromOgen(t *testing.T) {
	dto := ogenapi.PoolTermDefinitionSpec{
		OneOf: ogenapi.NewPoolTermDefReleaseSpecPoolTermDefinitionSpecSum(
			ogenapi.PoolTermDefReleaseSpec{CommPh: ogenapi.AnySymbol("payment")},
		),
	}
	got, err := DefinitionSpecFromOgen(dto)
	if err != nil {
		t.Fatalf("convert definition: %v", err)
	}
	if _, ok := got.(descterm.ExprReleaseSpec); !ok {
		t.Fatalf("unexpected definition type: %T", got)
	}
}

func TestPoolTermDecSnapToOgen(t *testing.T) {
	termID, descID, assetTypeID, liabilityTypeID := identity.New(), identity.New(), identity.New(), identity.New()
	assetPH, _ := symbol.ConvertFromString("asset")
	liabilityPH, _ := symbol.ConvertFromString("liability")
	termName, _ := symbol.ConvertFromString("Transfer")
	assetQN, _ := uniqsym.ConvertFromString("acme.currency")
	liabilityQN, _ := uniqsym.ConvertFromString("acme.account")
	snap := descterm.DecSnap{
		DecRec: descterm.DecRec{TermPtr: descterm.TermPtr{RootPtr: descroot.RootPtr{DescID: descID}, TermID: termID}},
		Sig: termsig.SigRec{
			TermName: termName,
			ValExprs: []termvar.VarRec{{TypeID: assetTypeID, ChnlPH: assetPH}},
			ContExpr: termvar.VarRec{TypeID: liabilityTypeID, ChnlPH: liabilityPH},
		},
		TypeQNs: map[identity.ADT]uniqsym.ADT{assetTypeID: assetQN, liabilityTypeID: liabilityQN},
	}
	got := poolDecSnapToOgen(snap)
	if got.TermID != ogenapi.AnyIdentity(identity.ConvertToString(termID)) {
		t.Fatalf("term ID = %q, want %q", got.TermID, termID)
	}
	if got.Spec.TermName != ogenapi.AnySymbol("Transfer") {
		t.Fatalf("term name = %q, want Transfer", got.Spec.TermName)
	}
	if got.Spec.AssetVars[0].TypeQn != ogenapi.AnyUniqsym("acme.currency") {
		t.Fatalf("asset type = %q, want acme.currency", got.Spec.AssetVars[0].TypeQn)
	}
	if got.Spec.LiabVar.TypeQn != ogenapi.AnyUniqsym("acme.account") {
		t.Fatalf("liability type = %q, want acme.account", got.Spec.LiabVar.TypeQn)
	}
}
