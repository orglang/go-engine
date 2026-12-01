package adapter

import (
	"database/sql"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
)

func TestConvertFromNullStringMapsNullToEmptyIdentity(t *testing.T) {
	got, err := ConvertFromNullString(sql.NullString{})
	if err != nil {
		t.Fatal(err)
	}
	if !got.IsEmpty() || got != identity.Empty() {
		t.Fatalf("ConvertFromNullString(NULL) = %v, want Empty", got)
	}
}

func TestConvertToNullStringMapsEmptyIdentityToNull(t *testing.T) {
	if got := ConvertToNullString(identity.Empty()); got.Valid {
		t.Fatalf("ConvertToNullString(Empty) = %+v, want NULL", got)
	}
}
