package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// DescBind maps a qualified description name to its persisted description ID.
type DescBind struct{ ent.Schema }

func (DescBind) Fields() []ent.Field {
	return []ent.Field{
		field.String("id").
			StorageKey("desc_qn").
			Immutable().
			SchemaType(map[string]string{dialect.Postgres: "ltree"}),
		field.String("desc_id").Optional(),
		field.Int16("kind").Optional(),
	}
}

func (DescBind) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "proc_desc_binds"}}
}
