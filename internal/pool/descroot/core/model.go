package core

import (
	"orglang/go-engine/internal/adt/descroot"
	termsig "orglang/go-engine/internal/adt/termsig/core"
	typesig "orglang/go-engine/internal/adt/typesig/core"
	descterm "orglang/go-engine/internal/pool/descterm/core"
	desctype "orglang/go-engine/internal/pool/desctype/core"
)

// DescSpec independently describes the shared declaration and Pool-specific definition layers.
type DescSpec struct {
	Decl *descroot.DeclSpec
	Def  *DefSpec
}

// DefSpec applies Pool-specific Type and Term changes; nil collections preserve existing facets.
type DefSpec struct {
	Types []TypeSpec
	Terms []TermSpec
}

// TypeSpec independently updates a Pool Type Declaration and Definition.
type TypeSpec struct {
	Decl *typesig.SigSpec
	Def  *desctype.DefSpec
}

// TermSpec independently updates a Pool Term Declaration and Definition.
type TermSpec struct {
	Decl *termsig.SigSpec
	Def  *descterm.DefSpec
}
