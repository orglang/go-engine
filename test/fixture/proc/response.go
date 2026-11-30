package proc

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

type TypeDefinitionSnapshot struct {
	TypeID  string             `json:"type_id"`
	DescRef DescriptionRef     `json:"desc_ref"`
	Spec    TypeDefinitionSpec `json:"spec"`
}

type TypeDefinitionSpec struct {
	TypeName string   `json:"type_name"`
	TypeExpr TypeExpr `json:"type_expr"`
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

func NewTypeDefinitionSnapshot() TypeDefinitionSnapshot {
	return TypeDefinitionSnapshot{
		TypeID:  "test-type-1",
		DescRef: NewDescriptionRef(),
		Spec:    NewTypeDefinitionSpec(),
	}
}

func NewTypeDefinitionSnapshotWith(options ...Option[TypeDefinitionSnapshot]) TypeDefinitionSnapshot {
	snapshot := NewTypeDefinitionSnapshot()
	for _, option := range options {
		option(&snapshot)
	}
	return snapshot
}

func WithSnapshotTypeID(typeID string) Option[TypeDefinitionSnapshot] {
	return func(snapshot *TypeDefinitionSnapshot) { snapshot.TypeID = typeID }
}

func WithSnapshotDescriptionRef(ref DescriptionRef) Option[TypeDefinitionSnapshot] {
	return func(snapshot *TypeDefinitionSnapshot) { snapshot.DescRef = ref }
}

func WithSnapshotSpec(spec TypeDefinitionSpec) Option[TypeDefinitionSnapshot] {
	return func(snapshot *TypeDefinitionSnapshot) { snapshot.Spec = spec }
}
