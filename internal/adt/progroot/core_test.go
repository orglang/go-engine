package progroot

import (
	"strings"
	"testing"

	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestNew(t *testing.T) {
	t.Parallel()
	ref := New()
	if ref.ProgID.IsEmpty() || ref.ProgRN == 0 {
		t.Fatalf("New() = %#v, want non-empty identity and revision", ref)
	}
}

func TestTypeQN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		progNS  string
		typeName symbol.ADT
		want    string
	}{
		{name: "namespace and local name", progNS: "org.example", typeName: "Address", want: "org.example.Address"},
		{name: "root namespace", progNS: "", typeName: "Address", want: "Address"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := TypeQN(tt.progNS, tt.typeName)
			if err != nil {
				t.Fatalf("TypeQN() error = %v", err)
			}
			if value := uniqsym.ConvertToString(got); value != tt.want {
				t.Fatalf("TypeQN() = %q, want %q", value, tt.want)
			}
		})
	}
}

func TestTypeQNRejectsInvalidLocalName(t *testing.T) {
	t.Parallel()

	if _, err := TypeQN("org.example", symbol.ADT("nested.Name")); err == nil {
		t.Fatal("expected dotted local name to be rejected")
	}
	if _, err := TypeQN("org.example", symbol.Zero); err == nil {
		t.Fatal("expected empty local name to be rejected")
	}
	if _, err := TypeQN(strings.Repeat("a", 513), "Name"); err == nil {
		t.Fatal("expected oversized qualified name to be rejected")
	}
}
