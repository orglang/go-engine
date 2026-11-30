package proc

// TypeDefinitionSpecOption customizes a deterministic type-definition fixture.
type TypeDefinitionSpecOption func(*TypeDefinitionSpec)

// NewTypeDefinitionSpec returns a readable default type definition.
func NewTypeDefinitionSpec(options ...TypeDefinitionSpecOption) TypeDefinitionSpec {
	spec := TypeDefinitionSpec{
		TypeName: "test-type-1",
		TypeExpr: TypeExpr{Kind: "one"},
	}
	for _, option := range options {
		option(&spec)
	}
	return spec
}

func WithTypeName(name string) TypeDefinitionSpecOption {
	return func(spec *TypeDefinitionSpec) { spec.TypeName = name }
}

func WithTypeExpr(expr TypeExpr) TypeDefinitionSpecOption {
	return func(spec *TypeDefinitionSpec) { spec.TypeExpr = expr }
}
