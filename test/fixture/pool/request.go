package pool

type Option[T any] func(*T)

// TypeDefinitionSpec is the request-side shape used when generated union
// request models are inconvenient to construct in tests.
type TypeDefinitionSpec struct {
	TypeName string   `json:"type_name"`
	Expr     TypeExpr `json:"expr"`
}

type TypeExpr struct {
	Kind     string    `json:"kind"`
	Link     *TypeLink `json:"link,omitempty"`
	ProcQns  []string  `json:"proc_qns,omitempty"`
	ContExpr *TypeExpr `json:"cont_expr,omitempty"`
}

type TypeLink struct {
	TypeQn string `json:"type_qn"`
}

func NewTypeDefinitionSpec() TypeDefinitionSpec {
	return TypeDefinitionSpec{
		TypeName: "test-type-1",
		Expr:     NewTypeExpr(),
	}
}

func NewTypeDefinitionSpecWith(options ...Option[TypeDefinitionSpec]) TypeDefinitionSpec {
	spec := NewTypeDefinitionSpec()
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func NewTypeExpr() TypeExpr {
	return TypeExpr{Kind: "one"}
}

func WithTypeName(name string) Option[TypeDefinitionSpec] {
	return func(spec *TypeDefinitionSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) Option[TypeDefinitionSpec] {
	return func(spec *TypeDefinitionSpec) {
		spec.Expr = expr
	}
}
