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

func NewTypeDefSpec(opts ...fixture.Option[TypeDefSpec]) TypeDefSpec {
	spec := TypeDefSpec{
		TypeName: "test-type-1",
		Expr:     NewTypeExpr(),
	}
	for _, opt := range opts {
		opt(&spec)
	}
	return spec
}

func NewTypeExpr(opts ...fixture.Option[TypeExpr]) TypeExpr {
	expr := TypeExpr{Kind: "one"}
	for _, opt := range opts {
		opt(&expr)
	}
	return expr
}

func WithExprKind(kind string) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.Kind = kind }
}

func WithExprLink(link TypeLink) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.Link = &link }
}

func WithExprProcQns(procQns ...string) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.ProcQns = procQns }
}

func WithExprContExpr(contExpr TypeExpr) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.ContExpr = &contExpr }
}

func NewTypeLink(opts ...fixture.Option[TypeLink]) TypeLink {
	var link TypeLink
	for _, opt := range opts {
		opt(&link)
	}
	return link
}

func WithTypeLinkQn(typeQn string) fixture.Option[TypeLink] {
	return func(link *TypeLink) { link.TypeQn = typeQn }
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
