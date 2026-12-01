package adapter

import (
	"database/sql"
	"testing"

	symbol "orglang/go-engine/internal/adt/symbol/core"
)

func TestConvertFromNullStringMapsNullToZero(t *testing.T) {
	if got, err := ConvertFromNullString(sql.NullString{}); err != nil || got != symbol.Zero {
		t.Fatalf("ConvertFromNullString(NULL) = (%v, %v), want Zero, nil", got, err)
	}
}

func TestConvertToNullStringMapsZeroToNull(t *testing.T) {
	if got := ConvertToNullString(symbol.Zero); got.Valid {
		t.Fatalf("ConvertToNullString(Zero) = %+v, want NULL", got)
	}
}

func TestConvertFromNullStringRejectsValidEmptyString(t *testing.T) {
	if _, err := ConvertFromNullString(sql.NullString{String: "", Valid: true}); err == nil {
		t.Fatal("ConvertFromNullString(valid empty string) error = nil, want error")
	}
}
