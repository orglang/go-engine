package api

import (
	"strings"
	"testing"
)

func TestDecodeJSONRejectsDuplicateObjectNames(t *testing.T) {
	var dto struct {
		Choices map[string]any `json:"choices"`
	}
	err := DecodeJSON(strings.NewReader(`{"choices":{"same":{"kind":"one"},"same":{"kind":"link"}}}`), &dto)
	if err == nil {
		t.Fatal("expected duplicate JSON object name to be rejected")
	}
}

func TestDecodeJSONAcceptsUniqueObjectNames(t *testing.T) {
	var dto struct {
		Choices map[string]any `json:"choices"`
	}
	err := DecodeJSON(strings.NewReader(`{"choices":{"first":{"kind":"one"},"second":{"kind":"link"}}}`), &dto)
	if err != nil {
		t.Fatalf("unexpected JSON decode error: %v", err)
	}
	if len(dto.Choices) != 2 {
		t.Fatalf("expected 2 choices, got %d", len(dto.Choices))
	}
}

func testQualifiedNameValidation(t *testing.T, validate func(string) error) {
	t.Helper()

	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{name: "simple", value: "alpha", valid: true},
		{name: "qualified", value: "alpha.beta_2", valid: true},
		{name: "maximum length", value: strings.Repeat("a", 512), valid: true},
		{name: "empty", value: "", valid: false},
		{name: "empty segment", value: "alpha..beta", valid: false},
		{name: "whitespace", value: "alpha beta", valid: false},
		{name: "slash", value: "alpha/beta", valid: false},
		{name: "hyphen", value: "alpha-beta", valid: false},
		{name: "too long", value: strings.Repeat("a", 513), valid: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validate(test.value)
			if test.valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !test.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
