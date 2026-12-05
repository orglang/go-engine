package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type DescTerm struct{ ent.Schema }

func (DescTerm) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("term_id").Immutable(),
		field.String("desc_id"),
		field.Int64("sig_ck").StorageKey("sig_ck").Optional().Nillable().Immutable(),
		field.Int64("expr_ck").Optional().Nillable(),
	}
}

func (DescTerm) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "pool_desc_terms"}}
}
