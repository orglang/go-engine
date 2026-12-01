package proc

import (
	"encoding/json"
	"testing"
)

func checkOneExpr(t *testing.T, got TypeExpr) {
	t.Helper()
	if got.Link != nil || got.ValExpr != nil || got.ContExpr != nil || len(got.Choices) != 0 {
		t.Fatalf("unexpected fields for one expression: %#v", got)
	}
}

func checkBinaryExpr(t *testing.T, got TypeExpr) {
	t.Helper()

	if got.Link != nil || len(got.Choices) != 0 ||
		got.ValExpr == nil || got.ValExpr.Kind != "one" ||
		got.ContExpr == nil || got.ContExpr.Kind != "one" {
		t.Fatalf("unexpected binary expression: %#v", got)
	}
}

func TestTypeExprJSONDecoding(t *testing.T) {
	tests := []struct {
		name  string
		json  string
		kind  string
		check func(*testing.T, TypeExpr)
	}{
		{
			name:  "one",
			json:  `{"kind":"one"}`,
			kind:  "one",
			check: checkOneExpr,
		},
		{
			name: "link",
			json: `{"kind":"link","link":{"type_qn":"test.Type"}}`,
			kind: "link",
			check: func(t *testing.T, got TypeExpr) {
				if got.Link == nil || got.Link.TypeQn != "test.Type" ||
					got.ValExpr != nil || got.ContExpr != nil || len(got.Choices) != 0 {
					t.Fatalf("unexpected link expression: %#v", got)
				}
			},
		},
		{
			name:  "tensor",
			json:  `{"kind":"tensor","val_expr":{"kind":"one"},"cont_expr":{"kind":"one"}}`,
			kind:  "tensor",
			check: checkBinaryExpr,
		},
		{
			name:  "lolli",
			json:  `{"kind":"lolli","val_expr":{"kind":"one"},"cont_expr":{"kind":"one"}}`,
			kind:  "lolli",
			check: checkBinaryExpr,
		},
		{
			name: "plus",
			json: `{"kind":"plus","choices":{"left":{"kind":"one"},"right":{"kind":"link","link":{"type_qn":"test.Right"}}}}`,
			kind: "plus",
			check: func(t *testing.T, got TypeExpr) {
				right := got.Choices["right"]
				if got.Link != nil || got.ValExpr != nil || got.ContExpr != nil ||
					len(got.Choices) != 2 || right.Link == nil || right.Link.TypeQn != "test.Right" {
					t.Fatalf("unexpected choices: %#v", got.Choices)
				}
			},
		},
		{
			name: "with",
			json: `{"kind":"with","choices":{"left":{"kind":"one"},"right":{"kind":"one"}}}`,
			kind: "with",
			check: func(t *testing.T, got TypeExpr) {
				if got.Link != nil || got.ValExpr != nil || got.ContExpr != nil ||
					len(got.Choices) != 2 ||
					got.Choices["left"].Kind != "one" ||
					got.Choices["right"].Kind != "one" {
					t.Fatalf("unexpected choices: %#v", got.Choices)
				}
			},
		},
		{
			name: "up",
			json: `{"kind":"up","cont_expr":{"kind":"down","cont_expr":{"kind":"one"}}}`,
			kind: "up",
			check: func(t *testing.T, got TypeExpr) {
				if got.Link != nil || got.ValExpr != nil || len(got.Choices) != 0 ||
					got.ContExpr == nil || got.ContExpr.Kind != "down" ||
					got.ContExpr.ContExpr == nil || got.ContExpr.ContExpr.Kind != "one" {
					t.Fatalf("unexpected nested expression: %#v", got.ContExpr)
				}
			},
		},
		{
			name: "down",
			json: `{"kind":"down","cont_expr":{"kind":"one"}}`,
			kind: "down",
			check: func(t *testing.T, got TypeExpr) {
				if got.Link != nil || got.ValExpr != nil || len(got.Choices) != 0 ||
					got.ContExpr == nil || got.ContExpr.Kind != "one" {
					t.Fatalf("unexpected continuation: %#v", got.ContExpr)
				}
			},
		},
		{
			name: "unknown",
			json: `{"kind":"future","cont_expr":{"kind":"one"}}`,
			kind: "future",
			check: func(t *testing.T, got TypeExpr) {
				if got.Link != nil || got.ValExpr != nil || len(got.Choices) != 0 ||
					got.ContExpr == nil || got.ContExpr.Kind != "one" {
					t.Fatalf("unexpected unknown expression payload: %#v", got)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TypeExpr
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got.Kind != tt.kind {
				t.Fatalf("kind = %q, want %q", got.Kind, tt.kind)
			}
			if tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
