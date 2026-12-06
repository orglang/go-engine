package qualsym

import "orglang/go-engine/internal/adt/symbol"

// ADT represents a symbol optionally qualified by one symbol, such as an import alias.
type ADT struct {
	sym       symbol.ADT
	qualifier symbol.ADT
}

// New creates an unqualified symbol reference.
func New(sym symbol.ADT) ADT {
	if sym == symbol.Zero {
		panic("invalid value")
	}
	return ADT{sym: sym}
}

// Qualify returns the symbol qualified by qualifier.
func (a ADT) Qualify(qualifier symbol.ADT) ADT {
	if a.sym == symbol.Zero || qualifier == symbol.Zero {
		panic("invalid value")
	}
	a.qualifier = qualifier
	return a
}

// Sym returns the referenced symbol.
func (a ADT) Sym() symbol.ADT { return a.sym }

// Qualifier returns the optional qualifier. Zero means the current Description.
func (a ADT) Qualifier() symbol.ADT { return a.qualifier }

// IsQualified reports whether the reference has a qualifier.
func (a ADT) IsQualified() bool { return a.qualifier != symbol.Zero }

// Equal reports whether two qualified symbols are equal.
func (a ADT) Equal(b ADT) bool {
	return a.sym == b.sym && a.qualifier == b.qualifier
}

func (a ADT) String() string { return ConvertToString(a) }
