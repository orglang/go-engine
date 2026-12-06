package adapter

import (
	"testing"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
	descterm "orglang/go-engine/internal/pool/descterm/core"
)

func TestTermVarFromOgen(t *testing.T) {
	got, err := termVarFromOgen(ogenapi.AnyTermVarSpec{
		CommPh: ogenapi.AnySymbol("liability"),
		TypeQn: ogenapi.AnyUniqsym("acme.currency"),
	})
	if err != nil { t.Fatalf("convert term variable: %v", err) }
	if symbol.ConvertToString(got.ChnlPH) != "liability" || uniqsym.ConvertToString(got.TypeQN) != "acme.currency" {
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
	if err != nil { t.Fatalf("convert definition: %v", err) }
	if _, ok := got.(descterm.ExprReleaseSpec); !ok {
		t.Fatalf("unexpected definition type: %T", got)
	}
}
