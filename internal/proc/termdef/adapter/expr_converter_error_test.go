package adapter

import (
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	termdef "orglang/go-engine/internal/proc/termdef/core"
)

func TestDataFromExprRecRejectsNilContinuation(t *testing.T) {
	_, err := dataFromExprRec(termdef.ExprWaitRec{ExprCK: contkey.One})
	if err == nil {
		t.Fatal("dataFromExprRec() error = nil, want nil continuation error")
	}
}
