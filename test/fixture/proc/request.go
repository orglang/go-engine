package proc

type Option[T any] func(*T)

type TypeDefSpec struct {
	TypeName string   `json:"type_name"`
	TypeExpr TypeExpr `json:"type_expr"`
}

func NewTypeDefSpec(options ...Option[TypeDefSpec]) TypeDefSpec {
	spec := TypeDefSpec{
		TypeName: "test-type-1",
		TypeExpr: NewTypeExpr(),
	}
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func WithTypeName(name string) Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) Option[TypeDefSpec] {
	return func(spec *TypeDefSpec) {
		spec.TypeExpr = expr
	}
}
