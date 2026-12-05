package core

import "orglang/go-engine/internal/adt/typevar"

// ConvertSpecToRec resolves a symbolic signature into its immutable record.
func ConvertSpecToRec(spec SigSpec) (SigRec, error) {
	vars := make([]typevar.VarRec, len(spec.Vars))
	for i, variable := range spec.Vars {
		vars[i] = typevar.VarRec{Name: variable.Name}
	}
	return NewSigRec(spec.TypeName, vars)
}

// ConvertRecToSpec returns the symbolic form of a signature record.
func ConvertRecToSpec(rec SigRec) SigSpec {
	vars := make([]typevar.VarSpec, len(rec.Vars))
	for i, variable := range rec.Vars {
		vars[i] = typevar.VarSpec{Name: variable.Name}
	}
	return SigSpec{TypeName: rec.TypeName, Vars: vars}
}
