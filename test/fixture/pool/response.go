package pool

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

type ExecRootRef struct {
	ExecID string `json:"exec_id"`
	ExecRN int64  `json:"exec_rn"`
}

// CmpOptions returns comparison options for server-generated fields.
func (DescResp) CmpOptions() cmp.Options {
	return cmp.Options{cmpopts.IgnoreFields(DescRef{}, "DescID")}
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

// CmpOptions returns comparison options for server-generated fields.
func (ExecRootRef) CmpOptions() cmp.Options {
	return cmp.Options{cmpopts.IgnoreFields(ExecRootRef{}, "ExecID")}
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

func NewExecRootRef(opts ...fixture.Option[ExecRootRef]) ExecRootRef {
	ref := ExecRootRef{ExecID: "test-exec-1", ExecRN: 1}
	for _, opt := range opts {
		opt(&ref)
	}
	return ref
}

func WithExecID(execID string) fixture.Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecID = execID }
}

func WithExecRN(execRN int64) fixture.Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecRN = execRN }
}
