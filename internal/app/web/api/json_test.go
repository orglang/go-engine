package api

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDecodeJSONRejectsDuplicateChoiceLabels(t *testing.T) {
	var dto struct {
		Expr json.RawMessage `json:"expr"`
	}
	input := `{"expr":{"kind":"plus","choices":{"same":{"kind":"one"},"same":{"kind":"link"}}}}`
	if err := DecodeJSON(strings.NewReader(input), &dto); err == nil {
		t.Fatal("expected duplicate choice label to be rejected")
	}
}

func TestDecodeJSONAcceptsUniqueChoiceLabels(t *testing.T) {
	var dto struct {
		Expr json.RawMessage `json:"expr"`
	}
	input := `{"expr":{"kind":"plus","choices":{"first":{"kind":"one"},"second":{"kind":"link"}}}}`
	if err := DecodeJSON(strings.NewReader(input), &dto); err != nil {
		t.Fatalf("unexpected JSON decode error: %v", err)
	}
	if len(dto.Expr) == 0 {
		t.Fatal("expected expression to be decoded")
	}
}
