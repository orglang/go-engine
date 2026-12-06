package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

func TestDownRecRoundTrip(t *testing.T) {
	t.Parallel()

	want := desctype.DownRec{
		ExprCK:   contkey.Three,
		ContExpr: desctype.OneRec{ExprCK: contkey.One},
	}

	dto := dataFromExprRec(want)
	got, err := dataToExprRec(dto)
	if err != nil {
		t.Fatalf("dataToExprRec() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch: got %#v, want %#v", got, want)
	}
}
