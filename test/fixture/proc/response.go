package proc

type DescriptionRef struct {
	DescID string `json:"desc_id"`
	DescRN int64  `json:"desc_rn"`
}

type DescriptionResponse struct {
	DescRef DescriptionRef `json:"desc_ref"`
}

type TypeDefinitionResponse struct {
	TypeID  string        `json:"type_id"`
	DescRef DescriptionRef `json:"desc_ref"`
}

type TermDeclarationResponse struct {
	TermID  string        `json:"term_id"`
	DescRef DescriptionRef `json:"desc_ref"`
}

type TypeDefinitionSnapshot struct {
	TypeID  string               `json:"type_id"`
	DescRef DescriptionRef       `json:"desc_ref"`
	Spec    TypeDefinitionSpec   `json:"spec"`
}

type TypeDefinitionSpec struct {
	TypeName string   `json:"type_name"`
	TypeExpr TypeExpr `json:"type_expr"`
}
