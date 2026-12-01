package adapter

import (
	"reflect"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/uniqsym"
	termdef "orglang/go-engine/internal/pool/termdef/core"
)

func TestDataFromExprRecSortsUnorderedSpawnProcessNames(t *testing.T) {
	first, err := uniqsym.ConvertFromString("example.first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := uniqsym.ConvertFromString("example.second")
	if err != nil {
		t.Fatal(err)
	}
	proc, err := uniqsym.ConvertFromString("example.worker")
	if err != nil {
		t.Fatal(err)
	}

	dto, err := dataFromExprRec(termdef.ExprSpawnRec{
		ExprCK:      contkey.One,
		ProcTermQN:  proc,
		ProcExecQNs: []uniqsym.ADT{second, first},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.first", "example.second"}
	if got := dto.States[0].Spec.ProcExecQNs; !reflect.DeepEqual(got, want) {
		t.Fatalf("persisted ProcExecQNs = %v, want %v", got, want)
	}
}
