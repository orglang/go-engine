package core

import (
	"errors"
	"fmt"
	"slices"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
	"orglang/go-engine/internal/adt/typevar"
)

// SigSpec is the symbolic specification of a Type Declaration signature.
type SigSpec struct {
	TypeName symbol.ADT
	Vars     []typevar.VarSpec
}

// SigRec is the immutable, content-addressed Type Declaration signature.
type SigRec struct {
	TypeName symbol.ADT
	Vars     []typevar.VarRec
}

// ContentKey calculates the canonical key of a type signature. Variable order
// is insignificant; duplicate or empty variable names are rejected.
func ContentKey(name symbol.ADT, vars []typevar.VarRec) (contkey.ADT, []byte, error) {
	if name == symbol.Zero {
		return contkey.Zero, nil, errors.New("empty type name")
	}

	names := make([]string, len(vars))
	seen := make(map[string]struct{}, len(vars))
	for i, variable := range vars {
		if variable.Name == symbol.Zero {
			return contkey.Zero, nil, fmt.Errorf("empty type variable name at index %d", i)
		}
		value := string(variable.Name)
		if _, exists := seen[value]; exists {
			return contkey.Zero, nil, fmt.Errorf("duplicate type variable name %q", value)
		}
		seen[value] = struct{}{}
		names[i] = value
	}
	slices.Sort(names)

	return contkey.HashJSON(struct {
		Kind     string   `json:"kind"`
		TypeName string   `json:"type_name"`
		Vars     []string `json:"vars"`
	}{
		Kind: "type_signature_v1", TypeName: string(name), Vars: names,
	})
}

// NewSigRec validates the signature and stores variables in canonical order.
func NewSigRec(name symbol.ADT, vars []typevar.VarRec) (SigRec, error) {
	if _, _, err := ContentKey(name, vars); err != nil {
		return SigRec{}, err
	}
	canonical := append([]typevar.VarRec(nil), vars...)
	slices.SortFunc(canonical, func(a, b typevar.VarRec) int {
		switch {
		case a.Name < b.Name:
			return -1
		case a.Name > b.Name:
			return 1
		default:
			return 0
		}
	})
	return SigRec{TypeName: name, Vars: canonical}, nil
}
