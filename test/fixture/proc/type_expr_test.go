package proc

import (
	"encoding/json"
	"testing"
)

func TestTypeExprJSONDecoding(t *testing.T) {
	tests := []struct {
		name string
		json string
		kind string
		check func(*testing.T, TypeExpr)
	}{
		{name: "one", json: `{"kind":"one"}`, kind: "one"},
		{name: "link", json: `{"kind":"link","link":{"type_qn":"test.Type"}}`, kind: "link", check: func(t *testing.T, got TypeExpr) {
			if got.Link == nil || got.Link.TypeQn != "test.Type" { t.Fatalf("unexpected link: %#v", got.Link) }
		}},
		{name: "tensor", json: `{"kind":"tensor","val_expr":{"kind":"one"},"cont_expr":{"kind":"one"}}`, kind: "tensor"},
		{name: "lolli", json: `{"kind":"lolli","val_expr":{"kind":"one"},"cont_expr":{"kind":"one"}}`, kind: "lolli"},
		{name: "plus", json: `{"kind":"plus","choices":{"left":{"kind":"one"},"right":{"kind":"link","link":{"type_qn":"test.Right"}}}}`, kind: "plus"},
		{name: "with", json: `{"kind":"with","choices":{"left":{"kind":"one"},"right":{"kind":"one"}}}`, kind: "with"},
		{name: "up", json: `{"kind":"up","cont_expr":{"kind":"down","cont_expr":{"kind":"one"}}}`, kind: "up"},
		{name: "down", json: `{"kind":"down","cont_expr":{"kind":"one"}}`, kind: "down"},
		{name: "unknown", json: `{"kind":"future","cont_expr":{"kind":"one"}}`, kind: "future"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TypeExpr
			if err := json.Unmarshal([]byte(tt.json), &got); err != nil { t.Fatalf("decode: %v", err) }
			if got.Kind != tt.kind { t.Fatalf("kind = %q, want %q", got.Kind, tt.kind) }
			if tt.check != nil { tt.check(t, got) }
			if tt.name == "up" && (got.ContExpr == nil || got.ContExpr.ContExpr == nil) { t.Fatal("nested expression was not decoded") }
		})
	}
}
