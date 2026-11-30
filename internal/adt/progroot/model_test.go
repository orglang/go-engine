package progroot

import (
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
		name     string
		progNS   string
		typeName symbol.ADT
		want     string
	}{
		{name: "namespace and local name", progNS: "org.example", typeName: "Address", want: "org.example.Address"},
		{name: "root namespace", progNS: "", typeName: "Address", want: "Address"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ns uniqsym.ADT
			var err error
			if tt.progNS != "" {
				ns, err = uniqsym.ConvertFromString(tt.progNS)
				if err != nil {
					t.Fatalf("ConvertFromString() error = %v", err)
				}
			}
			got := TypeQN(ns, tt.typeName)
			if value := uniqsym.ConvertToString(got); value != tt.want {
				t.Fatalf("TypeQN() = %q, want %q", value, tt.want)
			}
		})
	}
}
