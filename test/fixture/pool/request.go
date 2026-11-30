package pool

// TypeDefinitionSpecOption customizes a deterministic type-definition fixture.
type TypeDefinitionSpecOption func(*TypeDefinitionSpec)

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

func NewTypeDefinitionSpec(options ...TypeDefinitionSpecOption) TypeDefinitionSpec {
	spec := TypeDefinitionSpec{
		TypeName: "test-type-1",
		Expr:     TypeExpr{Kind: "one"},
	}
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func WithTypeName(name string) TypeDefinitionSpecOption {
	return func(spec *TypeDefinitionSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) TypeDefinitionSpecOption {
	return func(spec *TypeDefinitionSpec) {
		spec.Expr = expr
	}
}
