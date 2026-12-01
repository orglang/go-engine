package proc

import "orglang/go-engine/test/fixture"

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

func NewTypeExpr(opts ...fixture.Option[TypeExpr]) TypeExpr {
	expr := TypeExpr{Kind: "one"}
	for _, opt := range opts {
		opt(&expr)
	}
	return expr
}

func WithTypeExprKind(kind string) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.Kind = kind }
}

func WithTypeExprLink(link TypeLink) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.Link = &link }
}

func WithTypeExprValExpr(valExpr TypeExpr) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.ValExpr = &valExpr }
}

func WithTypeExprContExpr(contExpr TypeExpr) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.ContExpr = &contExpr }
}

func WithTypeExprChoices(choices map[string]TypeExpr) fixture.Option[TypeExpr] {
	return func(expr *TypeExpr) { expr.Choices = choices }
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
