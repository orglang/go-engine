package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type TermDec struct{ ent.Schema }

func (TermDec) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").StorageKey("term_id").Immutable(),
		field.String("desc_id"),
		field.Int64("sig_ck").StorageKey("sig_ck").Immutable(),
		field.Int64("expr_ck").Optional(),
	}
}

func (TermDec) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "proc_desc_terms"}}
}
