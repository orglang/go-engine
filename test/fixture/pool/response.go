package pool

type DescriptionRef struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type DescriptionResponse struct {
	DescRef DescriptionRef `json:"desc_ref"`
}

type TypeDefinitionResponse struct {
	TypeID  string         `json:"type_id"`
	DescRef DescriptionRef `json:"desc_ref"`
}

type TermDeclarationResponse struct {
	TermID  string         `json:"term_id"`
	DescRef DescriptionRef `json:"desc_ref"`
}

type ExecutionRootRef struct {
	ExecID string `json:"exec_id"`
	ExecRN int64  `json:"exec_rn"`
}

func NewDescriptionRef() DescriptionRef {
	return DescriptionRef{DescID: "test-description-1", DescRN: 1}
}

func NewDescriptionRefWith(options ...Option[DescriptionRef]) DescriptionRef {
	ref := NewDescriptionRef()
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithDescID(descID string) Option[DescriptionRef] {
	return func(ref *DescriptionRef) { ref.DescID = descID }
}

func WithDescRN(descRN int64) Option[DescriptionRef] {
	return func(ref *DescriptionRef) { ref.DescRN = descRN }
}

func NewDescriptionResponse() DescriptionResponse {
	return DescriptionResponse{DescRef: NewDescriptionRef()}
}

func NewDescriptionResponseWith(options ...Option[DescriptionResponse]) DescriptionResponse {
	response := NewDescriptionResponse()
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithDescriptionResponseRef(ref DescriptionRef) Option[DescriptionResponse] {
	return func(response *DescriptionResponse) { response.DescRef = ref }
}

func NewTypeDefinitionResponse() TypeDefinitionResponse {
	return TypeDefinitionResponse{TypeID: "test-type-1", DescRef: NewDescriptionRef()}
}

func NewTypeDefinitionResponseWith(options ...Option[TypeDefinitionResponse]) TypeDefinitionResponse {
	response := NewTypeDefinitionResponse()
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTypeDefinitionResponseID(typeID string) Option[TypeDefinitionResponse] {
	return func(response *TypeDefinitionResponse) { response.TypeID = typeID }
}

func WithTypeDefinitionResponseRef(ref DescriptionRef) Option[TypeDefinitionResponse] {
	return func(response *TypeDefinitionResponse) { response.DescRef = ref }
}

func NewTermDeclarationResponse() TermDeclarationResponse {
	return TermDeclarationResponse{TermID: "test-term-1", DescRef: NewDescriptionRef()}
}

func NewTermDeclarationResponseWith(options ...Option[TermDeclarationResponse]) TermDeclarationResponse {
	response := NewTermDeclarationResponse()
	for _, option := range options {
		option(&response)
	}
	return response
}

func WithTermDeclarationResponseID(termID string) Option[TermDeclarationResponse] {
	return func(response *TermDeclarationResponse) { response.TermID = termID }
}

func WithTermDeclarationResponseRef(ref DescriptionRef) Option[TermDeclarationResponse] {
	return func(response *TermDeclarationResponse) { response.DescRef = ref }
}

func NewExecutionRootRef() ExecutionRootRef {
	return ExecutionRootRef{ExecID: "test-execution-1", ExecRN: 1}
}

func NewExecutionRootRefWith(options ...Option[ExecutionRootRef]) ExecutionRootRef {
	ref := NewExecutionRootRef()
	for _, option := range options {
		option(&ref)
	}
	return ref
}

func WithExecutionID(execID string) Option[ExecutionRootRef] {
	return func(ref *ExecutionRootRef) { ref.ExecID = execID }
}

func WithExecutionRN(execRN int64) Option[ExecutionRootRef] {
	return func(ref *ExecutionRootRef) { ref.ExecRN = execRN }
}
