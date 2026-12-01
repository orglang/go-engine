package core

import (
	"testing"

	execvar "orglang/go-engine/internal/adt/execvar/core"
)

func TestExtractExprCKsRejectsDuplicateChannelPlaceholders(t *testing.T) {
	_, err := ExtractExprCKs([]execvar.StructRec{
		{ChnlPH: "channel"},
		{ChnlPH: "channel"},
	})
	if err == nil {
		t.Fatal("expected duplicate channel placeholder error")
	}
}
