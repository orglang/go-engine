package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// TypeSig stores one immutable content-addressed Type signature.
type TypeSig struct{ ent.Schema }

func (TypeSig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").StorageKey("sig_ck").Unique().Immutable(),
		field.Int16("kind"),
		field.JSON("spec", json.RawMessage{}),
	}
}

func (TypeSig) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "pool_type_sigs"}}
}
