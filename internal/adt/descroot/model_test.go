package descroot

import (
	"testing"

	symbol "orglang/go-engine/internal/adt/symbol/core"
	uniqsym "orglang/go-engine/internal/adt/uniqsym/core"
)

func TestNew(t *testing.T) {
	t.Parallel()
	ref := New()
	if ref.DescID.IsEmpty() || ref.DescRN == 0 {
		t.Fatalf("New() = %#v, want non-empty identity and revision", ref)
	}
}

func TestTypeQN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		descNS   string
		typeName symbol.ADT
		want     string
	}{
		{name: "namespace and local name", descNS: "org.example", typeName: "Address", want: "org.example.Address"},
		{name: "root namespace", descNS: "", typeName: "Address", want: "Address"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ns uniqsym.ADT
			var err error
			if tt.descNS != "" {
				ns, err = uniqsym.ConvertFromString(tt.descNS)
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
