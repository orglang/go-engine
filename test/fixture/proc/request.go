package proc

type Option[T any] func(*T)

func NewTypeDefinitionSpec() TypeDefinitionSpec {
	return TypeDefinitionSpec{
		TypeName: "test-type-1",
		TypeExpr: NewTypeExpr(),
	}
}

func NewTypeDefinitionSpecWith(options ...Option[TypeDefinitionSpec]) TypeDefinitionSpec {
	spec := NewTypeDefinitionSpec()
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func WithTypeName(name string) Option[TypeDefinitionSpec] {
	return func(spec *TypeDefinitionSpec) {
		spec.TypeName = name
	}
}

func WithTypeExpr(expr TypeExpr) Option[TypeDefinitionSpec] {
	return func(spec *TypeDefinitionSpec) {
		spec.TypeExpr = expr
	}
}
