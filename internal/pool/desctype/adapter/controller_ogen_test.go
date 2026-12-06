package adapter

import (
	"testing"

	ogenapi "orglang/go-engine/internal/app/web/api/ogen"
)

func TestOgenTypeSigToCore(t *testing.T) {
	got, err := OgenTypeSigToCore(ogenapi.PoolTypeSigSpec{
		TypeName: ogenapi.AnySymbol("Currency"),
		Vars: []ogenapi.AnyTypeVarSpec{
			{Name: ogenapi.AnySymbol("Amount")},
		},
	})
	if err != nil {
		t.Fatalf("convert Ogen type signature: %v", err)
	}
	if string(got.TypeName) != "Currency" {
		t.Fatalf("unexpected type name: %q", got.TypeName)
	}
	if len(got.Vars) != 1 || string(got.Vars[0].Name) != "Amount" {
		t.Fatalf("unexpected type variables: %#v", got.Vars)
	}
}
