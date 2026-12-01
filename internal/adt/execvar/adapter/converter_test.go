package adapter

import (
	"database/sql"
	"testing"

	execvar "orglang/go-engine/internal/adt/execvar/core"
	"orglang/go-engine/internal/adt/symbol"
)

func TestDataToStructMapRejectsDuplicateChannelPlaceholders(t *testing.T) {
	dto := VarRec{ChnlPH: sql.NullString{String: "channel", Valid: true}}
	_, err := DataToStructMap([]VarRec{dto, dto})
	if err == nil {
		t.Fatal("expected duplicate channel placeholder error")
	}
}

func TestDataToLinearMapRejectsDuplicateChannelPlaceholders(t *testing.T) {
	dto := VarRec{ChnlPH: sql.NullString{String: "channel", Valid: true}}
	_, err := DataToLinearMap([]VarRec{dto, dto})
	if err == nil {
		t.Fatal("expected duplicate channel placeholder error")
	}
}

func TestDataFromStructMapUsesStableChannelPlaceholderOrder(t *testing.T) {
	result := DataFromStructMap(map[symbol.ADT]execvar.StructRec{
		"z": {ChnlPH: "z"},
		"a": {ChnlPH: "a"},
	})
	if len(result) != 2 {
		t.Fatalf("expected 2 records, got %d", len(result))
	}
	if result[0].ChnlPH.String != "a" || result[1].ChnlPH.String != "z" {
		t.Fatalf("unexpected order: %q, %q", result[0].ChnlPH.String, result[1].ChnlPH.String)
	}
}

func TestDataFromVarRecRejectsNilRecord(t *testing.T) {
	if _, err := DataFromVarRec(nil); err == nil {
		t.Fatal("DataFromVarRec() error = nil, want nil record error")
	}
}
