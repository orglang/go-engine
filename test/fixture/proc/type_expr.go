package proc

// TypeExpr mirrors the Proc.Type.ExprSpec API response without depending on
// generated client models. Kind is the JSON discriminator; fields for all
// variants intentionally coexist in this recursive representation.
type TypeExpr struct {
	Kind     string              `json:"kind"`
	Link     *TypeLink           `json:"link,omitempty"`
	ValExpr  *TypeExpr           `json:"val_expr,omitempty"`
	ContExpr *TypeExpr           `json:"cont_expr,omitempty"`
	Choices  map[string]TypeExpr `json:"choices,omitempty"`
}

type TypeLink struct {
	TypeQn string `json:"type_qn"`
}

func NewTypeExpr() TypeExpr {
	return TypeExpr{Kind: "one"}
}
