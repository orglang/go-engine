package uniqsym

import (
	"hash/fnv"

	contkey "orglang/go-engine/internal/adt/contkey/core"
	"orglang/go-engine/internal/adt/symbol"
)

type ADT struct {
	sym symbol.ADT
	ns  *ADT
}

func New(sym symbol.ADT) ADT {
	return ADT{sym, nil}
}

func (a ADT) New(sym symbol.ADT) ADT {
	return ADT{sym, &a}
}

// symbol
func (a ADT) Sym() symbol.ADT {
	return a.sym
}

// namespace
func (a ADT) NS() ADT {
	if a.ns == nil {
		return empty
	}
	return *a.ns
}

func (a ADT) Key() (contkey.ADT, error) {
	if a == empty {
		panic("invalid value")
	}
	h := fnv.New32a()
	_, err := h.Write([]byte(ConvertToString(a)))
	if err != nil {
		return contkey.Zero, err
	}
	return contkey.ADT(h.Sum32()), nil
}

func (a ADT) Equal(b ADT) bool {
	if a.sym != b.sym {
		return false
	}
	if a.ns == nil || b.ns == nil {
		return a.ns == nil && b.ns == nil
	}
	return a.ns.Equal(*b.ns)
}

func (a ADT) String() string {
	return ConvertToString(a)
}

const (
	sepKey = 1
)

var (
	empty ADT
)
