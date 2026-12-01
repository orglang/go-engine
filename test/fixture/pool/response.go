package pool

type Option[T any] func(*T)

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

func NewDescRef(options ...Option[DescRef]) DescRef {
	ref := DescRef{DescID: "test-desc-1", DescRN: 1}
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithDescID(descID string) Option[DescRef] {
	return func(ref *DescRef) { ref.DescID = descID }
}

func WithDescRN(descRN int64) Option[DescRef] {
	return func(ref *DescRef) { ref.DescRN = descRN }
}

func NewDescResp(options ...Option[DescResp]) DescResp {
	response := DescResp{DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithDescRespRef(ref DescRef) Option[DescResp] {
	return func(response *DescResp) { response.DescRef = ref }
}

func NewTypeDefResp(options ...Option[TypeDefResp]) TypeDefResp {
	response := TypeDefResp{TypeID: "test-type-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTypeDefRespID(typeID string) Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.TypeID = typeID }
}

func WithTypeDefRespRef(ref DescRef) Option[TypeDefResp] {
	return func(response *TypeDefResp) { response.DescRef = ref }
}

func NewTermDeclResp(options ...Option[TermDeclResp]) TermDeclResp {
	response := TermDeclResp{TermID: "test-term-1", DescRef: NewDescRef()}
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTermDeclRespID(termID string) Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.TermID = termID }
}

func WithTermDeclRespRef(ref DescRef) Option[TermDeclResp] {
	return func(response *TermDeclResp) { response.DescRef = ref }
}

func NewExecRootRef(options ...Option[ExecRootRef]) ExecRootRef {
	ref := ExecRootRef{ExecID: "test-exec-1", ExecRN: 1}
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithExecID(execID string) Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecID = execID }
}

func WithExecRN(execRN int64) Option[ExecRootRef] {
	return func(ref *ExecRootRef) { ref.ExecRN = execRN }
}
