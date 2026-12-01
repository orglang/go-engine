package adapter

import (
	"database/sql"
	"testing"

	"orglang/go-engine/internal/adt/symbol"
)

func TestConvertFromNullStringMapsNullToZero(t *testing.T) {
	if got, err := ConvertFromNullString(sql.NullString{}); err != nil || got != symbol.Zero {
		t.Fatalf("ConvertFromNullString(NULL) = (%v, %v), want Zero, nil", got, err)
	}
}

func TestConvertToNullStringKeepsZeroAsValidEmptyString(t *testing.T) {
	got := ConvertToNullString(symbol.Zero)
	if !got.Valid || got.String != "" {
		t.Fatalf("ConvertToNullString(Zero) = %+v, want valid empty string", got)
	}
}
