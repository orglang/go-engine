package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// TermSig stores one immutable content-addressed signature node.
type TermSig struct { ent.Schema }

func (TermSig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").StorageKey("sig_ck").Unique().Immutable(),
		field.Int16("kind"),
		field.JSON("spec", json.RawMessage{}).Optional(),
	}
}

func (TermSig) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table:"proc_term_sigs"}}
}
