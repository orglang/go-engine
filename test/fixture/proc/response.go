package proc

import (
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"orglang/go-engine/test/fixture"
)

type DescPtr struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type DescResp struct {
	DescPtr DescPtr `json:"desc_ptr"`
}

type TypeDefResp struct {
	TypeID  string  `json:"type_id"`
	DescPtr DescPtr `json:"desc_ptr"`
}

type TermDeclResp struct {
	TermID  string  `json:"term_id"`
	DescPtr DescPtr `json:"desc_ptr"`
}

// CmpOptions returns comparison options for server-generated fields.
func (DescResp) CmpOptions() cmp.Options {
	return cmp.Options{cmpopts.IgnoreFields(DescPtr{}, "DescID")}
}

type TypeDefSnap struct {
	TypeID  string      `json:"type_id"`
	DescPtr DescPtr     `json:"desc_ptr"`
	Spec    TypeDefSpec `json:"type_def"`
}

// CmpOptions returns comparison options for server-generated fields.
func (TypeDefResp) CmpOptions() cmp.Options {
	return cmp.Options{
		cmpopts.IgnoreFields(TypeDefResp{}, "TypeID"),
		cmpopts.IgnoreFields(DescPtr{}, "DescID"),
	}
}

// CmpOptions returns comparison options for server-generated fields.
func (TermDeclResp) CmpOptions() cmp.Options {
	return cmp.Options{
		cmpopts.IgnoreFields(TermDeclResp{}, "TermID"),
		cmpopts.IgnoreFields(DescPtr{}, "DescID"),
	}
}

func NewDescPtr(opts ...fixture.Option[DescPtr]) DescPtr {
	ref := DescPtr{DescID: "test-desc-1", DescRN: 1}
	for _, opt := range opts {
		opt(&ref)
	}
	return ref
}

func WithDescID(descID string) fixture.Option[DescPtr] {
	return func(ref *DescPtr) { ref.DescID = descID }
}

func WithDescRN(descRN int64) fixture.Option[DescPtr] {
	return func(ref *DescPtr) { ref.DescRN = descRN }
}

func NewDescResp(opts ...fixture.Option[DescResp]) DescResp {
	resp := DescResp{DescPtr: NewDescPtr()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithDescRespRef(ref DescPtr) fixture.Option[DescResp] {
	return func(resp *DescResp) { resp.DescPtr = ref }
}

func NewTypeDefResp(opts ...fixture.Option[TypeDefResp]) TypeDefResp {
	resp := TypeDefResp{TypeID: "test-type-1", DescPtr: NewDescPtr()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithTypeDefRespID(typeID string) fixture.Option[TypeDefResp] {
	return func(resp *TypeDefResp) { resp.TypeID = typeID }
}

func WithTypeDefRespRef(ref DescPtr) fixture.Option[TypeDefResp] {
	return func(resp *TypeDefResp) { resp.DescPtr = ref }
}

func NewTermDeclResp(opts ...fixture.Option[TermDeclResp]) TermDeclResp {
	resp := TermDeclResp{TermID: "test-term-1", DescPtr: NewDescPtr()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithTermDeclRespID(termID string) fixture.Option[TermDeclResp] {
	return func(resp *TermDeclResp) { resp.TermID = termID }
}

func WithTermDeclRespRef(ref DescPtr) fixture.Option[TermDeclResp] {
	return func(resp *TermDeclResp) { resp.DescPtr = ref }
}

func NewTypeDefSnap(opts ...fixture.Option[TypeDefSnap]) TypeDefSnap {
	snap := TypeDefSnap{
		TypeID:  "test-type-1",
		DescPtr: NewDescPtr(),
		Spec:    NewTypeDefSpec(),
	}
	for _, opt := range opts {
		opt(&snap)
	}
	return snap
}

func WithTypeDefSnapID(typeID string) fixture.Option[TypeDefSnap] {
	return func(snap *TypeDefSnap) { snap.TypeID = typeID }
}

func WithTypeDefSnapDescPtr(ref DescPtr) fixture.Option[TypeDefSnap] {
	return func(snap *TypeDefSnap) { snap.DescPtr = ref }
}

func WithTypeDefSnapSpec(spec TypeDefSpec) fixture.Option[TypeDefSnap] {
	return func(snap *TypeDefSnap) { snap.Spec = spec }
}
