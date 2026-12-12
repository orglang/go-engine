package descroot

import (
	"errors"
	"testing"

	identity "orglang/go-engine/internal/adt/identity/core"
	seqnum "orglang/go-engine/internal/adt/seqnum/core"
	"orglang/go-engine/internal/adt/uniqsym"
)

func TestRootRecValidateRef(t *testing.T) {
	ns, err := uniqsym.ConvertFromString("org.example")
	if err != nil {
		t.Fatal(err)
	}
	otherNS, err := uniqsym.ConvertFromString("org.other")
	if err != nil {
		t.Fatal(err)
	}
	rec := RootRec{
		RootPtr: RootPtr{DescID: identity.New(), DescRN: seqnum.New()},
		DescNS:  ns,
	}

	tests := []struct {
		name string
		ref  RootRef
		want error
	}{
		{name: "matching reference", ref: RootRef{DescNS: ns, DescRN: rec.RootPtr.DescRN}},
		{name: "stale revision", ref: RootRef{DescNS: ns, DescRN: rec.RootPtr.DescRN.Next()}, want: ErrConcurrentModification},
		{name: "different namespace", ref: RootRef{DescNS: otherNS, DescRN: rec.RootPtr.DescRN}, want: ErrConcurrentModification},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := rec.ValidateRef(tt.ref)
			if !errors.Is(err, tt.want) {
				t.Fatalf("ValidateRef() error = %v, want %v", err, tt.want)
			}
		})
	}
}
