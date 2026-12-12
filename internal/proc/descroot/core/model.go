package core

import (
	descimp "orglang/go-engine/internal/adt/descimp/core"
	"orglang/go-engine/internal/adt/descroot"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	descterm "orglang/go-engine/internal/proc/descterm/core"
	desctype "orglang/go-engine/internal/proc/desctype/core"
)

// DescSpec independently describes the declaration, imports, and definition layers.
type DescSpec struct {
	Decl    *descroot.DeclSpec
	Imports []descimp.VarSpec
	Def     *DefSpec
}

// DefSpec applies the supplied Type and Term facets; nil collections preserve existing facets.
type DefSpec struct {
	Types []TypeSpec
	Terms []TermSpec
}

// TypeSpec independently updates a Type Declaration and Definition.
type TypeSpec struct {
	Decl *typesig.SigSpec
	Def  *desctype.DefSpec
}

// TermSpec independently updates a Term Declaration and Definition.
type TermSpec struct {
	Decl *termsig.SigSpec
	Def  *descterm.DefSpec
}
