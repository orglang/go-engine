package adapter

import (
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	"orglang/go-engine/internal/adt/symbol"
	descterm "orglang/go-engine/internal/proc/descterm/core"
)

func TestDefinitionToOgenPreservesNestedContinuation(t *testing.T) {
	dto, err := DefinitionToOgen(descterm.DefSpec{TermExpr: descterm.ExprWaitSpec{
		ContChnlPH: symbol.ADT("next"),
		ContExpr:   descterm.ExprCloseSpec{ContChnlPH: symbol.ADT("done")},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := dto.OneOf.Type; got != ogenapi.ProcTermDefWaitSpecProcTermDefinitionSpecSum {
		t.Fatalf("unexpected root variant: got %q", got)
	}
	cont := dto.OneOf.ProcTermDefWaitSpec.ContExpr
	if cont == nil {
		t.Fatal("missing wait continuation")
	}
	if got := cont.OneOf.Type; got != ogenapi.ProcTermDefCloseSpecProcTermDefinitionSpecSum {
		t.Fatalf("unexpected continuation variant: got %q", got)
	}
}
