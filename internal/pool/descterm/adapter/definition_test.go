package adapter

import (
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/adt/symbol"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func TestDefinitionToOgenPreservesNestedContinuation(t *testing.T) {
	dto, err := DefinitionToOgen(descterm.DefSpec{TermExpr: descterm.ExprAcquireSpec{
		CommChnlPH: symbol.ADT("request"),
		ContExpr:   descterm.ExprReleaseSpec{CommChnlPH: symbol.ADT("release")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := dto.OneOf.Type; got != ogenapi.PoolTermDefAcquireSpecPoolTermDefinitionSpecSum {
		t.Fatalf("unexpected root variant: got %q", got)
	}
	cont := dto.OneOf.PoolTermDefAcquireSpec.ContExpr
	if cont == nil {
		t.Fatal("missing acquire continuation")
	}
	if got := cont.OneOf.Type; got != ogenapi.PoolTermDefReleaseSpecPoolTermDefinitionSpecSum {
		t.Fatalf("unexpected continuation variant: got %q", got)
	}
}
