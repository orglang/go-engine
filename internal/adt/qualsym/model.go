package qualsym

import "orglang/go-engine/internal/adt/symbol"

// ADT represents a symbol optionally qualified by one symbol, such as an import alias.
type ADT struct {
	name      symbol.ADT
	qualifier symbol.ADT
}

// New creates an unqualified symbol reference.
func New(name symbol.ADT) ADT {
	if name == symbol.Zero {
		panic("invalid value")
	}
	return ADT{name: name}
}

// Qualify returns the symbol qualified by qualifier.
func (a ADT) Qualify(qualifier symbol.ADT) ADT {
	if a.name == symbol.Zero || qualifier == symbol.Zero {
		panic("invalid value")
	}
	a.qualifier = qualifier
	return a
}

// Name returns the referenced symbol.
func (a ADT) Name() symbol.ADT { return a.name }

// Qualifier returns the optional qualifier. Zero means the current Description.
func (a ADT) Qualifier() symbol.ADT { return a.qualifier }

// IsQualified reports whether the reference has a qualifier.
func (a ADT) IsQualified() bool { return a.qualifier != symbol.Zero }

// Equal reports whether two qualified symbols are equal.
func (a ADT) Equal(b ADT) bool {
	return a.name == b.name && a.qualifier == b.qualifier
}

func (a ADT) String() string { return ConvertToString(a) }
