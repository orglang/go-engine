package proc

import (
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"orglang/go-engine/test/fixture"
)

type DescRef struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type DescResp struct {
	DescRef DescRef `json:"desc_ref"`
}

type TypeDefResp struct {
	TypeID  string  `json:"type_id"`
	DescRef DescRef `json:"desc_ref"`
}

type TermDeclResp struct {
	TermID  string  `json:"term_id"`
	DescRef DescRef `json:"desc_ref"`
}

// CmpOptions returns comparison options for server-generated fields.
func (DescResp) CmpOptions() cmp.Options {
	return cmp.Options{cmpopts.IgnoreFields(DescRef{}, "DescID")}
}

type TypeDefSnap struct {
	TypeID  string      `json:"type_id"`
	DescRef DescRef     `json:"desc_ref"`
	Spec    TypeDefSpec `json:"spec"`
}

// CmpOptions returns comparison options for server-generated fields.
func (TypeDefResp) CmpOptions() cmp.Options {
	return cmp.Options{
		cmpopts.IgnoreFields(TypeDefResp{}, "TypeID"),
		cmpopts.IgnoreFields(DescRef{}, "DescID"),
	}
}

// CmpOptions returns comparison options for server-generated fields.
func (TermDeclResp) CmpOptions() cmp.Options {
	return cmp.Options{
		cmpopts.IgnoreFields(TermDeclResp{}, "TermID"),
		cmpopts.IgnoreFields(DescRef{}, "DescID"),
	}
}

func NewDescRef(opts ...fixture.Option[DescRef]) DescRef {
	ref := DescRef{DescID: "test-desc-1", DescRN: 1}
	for _, opt := range opts {
		opt(&ref)
	}
	return ref
}

func WithDescID(descID string) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescID = descID }
}

func WithDescRN(descRN int64) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescRN = descRN }
}

func NewDescResp(opts ...fixture.Option[DescResp]) DescResp {
	resp := DescResp{DescRef: NewDescRef()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithDescRespRef(ref DescRef) fixture.Option[DescResp] {
	return func(resp *DescResp) { resp.DescRef = ref }
}

func NewTypeDefResp(opts ...fixture.Option[TypeDefResp]) TypeDefResp {
	resp := TypeDefResp{TypeID: "test-type-1", DescRef: NewDescRef()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithTypeDefRespID(typeID string) fixture.Option[TypeDefResp] {
	return func(resp *TypeDefResp) { resp.TypeID = typeID }
}

func WithTypeDefRespRef(ref DescRef) fixture.Option[TypeDefResp] {
	return func(resp *TypeDefResp) { resp.DescRef = ref }
}

func NewTermDeclResp(opts ...fixture.Option[TermDeclResp]) TermDeclResp {
	resp := TermDeclResp{TermID: "test-term-1", DescRef: NewDescRef()}
	for _, opt := range opts {
		opt(&resp)
	}
	return resp
}

func WithTermDeclRespID(termID string) fixture.Option[TermDeclResp] {
	return func(resp *TermDeclResp) { resp.TermID = termID }
}

func WithTermDeclRespRef(ref DescRef) fixture.Option[TermDeclResp] {
	return func(resp *TermDeclResp) { resp.DescRef = ref }
}

func NewTypeDefSnap(opts ...fixture.Option[TypeDefSnap]) TypeDefSnap {
	snap := TypeDefSnap{
		TypeID:  "test-type-1",
		DescRef: NewDescRef(),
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

func WithTypeDefSnapDescRef(ref DescRef) fixture.Option[TypeDefSnap] {
	return func(snap *TypeDefSnap) { snap.DescRef = ref }
}

func WithTypeDefSnapSpec(spec TypeDefSpec) fixture.Option[TypeDefSnap] {
	return func(snap *TypeDefSnap) { snap.Spec = spec }
}
