package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	typedef "orglang/go-engine/internal/pool/typedef/core"
)

func TestDownRecRoundTrip(t *testing.T) {
	t.Parallel()

	want := typedef.DownRec{
		ExprCK:   contkey.Three,
		ContExpr: typedef.OneRec{ExprCK: contkey.One},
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
