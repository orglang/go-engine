package adapter

import (
	"database/sql"
	"testing"

	contkey "orglang/go-engine/internal/adt/contkey/core"
)

func TestConvertFromNullIntMapsNullToZero(t *testing.T) {
	if got := ConvertFromNullInt(sql.NullInt64{}); got != contkey.Zero {
		t.Fatalf("ConvertFromNullInt(NULL) = %v, want Zero", got)
	}
	if got := ConvertFromNullInt(sql.NullInt64{Int64: 0, Valid: true}); got != contkey.Zero {
		t.Fatalf("ConvertFromNullInt(0) = %v, want Zero", got)
	}
}
