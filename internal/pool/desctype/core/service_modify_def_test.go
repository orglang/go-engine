package core

import (
	"context"
	"testing"

	"orglang/go-engine/internal/adt/descroot"
	identity "orglang/go-engine/internal/adt/identity/core"
)

func TestModifyDefRejectsEmptyExpression(t *testing.T) {
	_, err := (&service{}).ModifyDef(context.Background(), descroot.RootPtr{}, identity.New(), nil)
	if err == nil {
		t.Fatal("expected empty Type Definition expression to be rejected")
	}
}
