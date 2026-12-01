package pool

import "orglang/go-engine/test/fixture"

// TypeDefSpec is the request-side shape used when generated union
// request models are inconvenient to construct in tests.
type TypeDefSpec struct {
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

func NewTypeDefSpec(options ...fixture.Option[TypeDefSpec]) TypeDefSpec {
	spec := TypeDefSpec{
		TypeName: "test-type-1",
		Expr:     NewTypeExpr(),
	}
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func NewTypeExpr() TypeExpr {
	return TypeExpr{Kind: "one"}
}

func WithTypeName(name string) fixture.Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) fixture.Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.Expr = expr
	}
}
