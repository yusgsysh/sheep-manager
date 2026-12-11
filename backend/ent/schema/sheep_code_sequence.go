package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// SheepCodeSequence is the singleton allocator for permanent sheep codes. The
// migration seeds it from existing codes and each allocation updates it in the
// same transaction as the sheep insert.
type SheepCodeSequence struct {
	ent.Schema
}

func (SheepCodeSequence) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").Default(1).Immutable(),
		field.Int64("next_value").Positive(),
	}
}

func (SheepCodeSequence) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sheep_code_sequences"},
	}
}
