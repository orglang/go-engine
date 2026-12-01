package proc

import "orglang/go-engine/test/fixture"

type TypeDefSpec struct {
	TypeName string   `json:"type_name"`
	TypeExpr TypeExpr `json:"type_expr"`
}

func NewTypeDefSpec(options ...fixture.Option[TypeDefSpec]) TypeDefSpec {
	spec := TypeDefSpec{
		TypeName: "test-type-1",
		TypeExpr: NewTypeExpr(),
	}
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func WithTypeName(name string) fixture.Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) fixture.Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.TypeExpr = expr
	}
}
