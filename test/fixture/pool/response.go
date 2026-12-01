package pool

import "orglang/go-engine/test/fixture"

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

func NewDescRef(options ...fixture.Option[DescRef]) DescRef {
	ref := DescRef{DescID: "test-desc-1", DescRN: 1}
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithDescID(descID string) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescID = descID }
}

func WithDescRN(descRN int64) fixture.Option[DescRef] {
	return func(ref *DescRef) { ref.DescRN = descRN }
}

func NewDescResp(options ...fixture.Option[DescResp]) DescResp {
	response := DescResp{DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithDescRespRef(ref DescRef) fixture.Option[DescResp] {
	return func(response *DescResp) { response.DescRef = ref }
}

func NewTypeDefResp(options ...fixture.Option[TypeDefResp]) TypeDefResp {
	response := TypeDefResp{TypeID: "test-type-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTypeDefRespID(typeID string) fixture.Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.TypeID = typeID }
}

func WithTypeDefRespRef(ref DescRef) fixture.Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.DescRef = ref }
}

func NewTermDeclResp(options ...fixture.Option[TermDeclResp]) TermDeclResp {
	response := TermDeclResp{TermID: "test-term-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTermDeclRespID(termID string) fixture.Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.TermID = termID }
}

func WithTermDeclRespRef(ref DescRef) fixture.Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.DescRef = ref }
}

func NewExecRootRef(options ...fixture.Option[ExecRootRef]) ExecRootRef {
	ref := ExecRootRef{ExecID: "test-exec-1", ExecRN: 1}
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithExecID(execID string) fixture.Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecID = execID }
}

func WithExecRN(execRN int64) fixture.Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecRN = execRN }
}
