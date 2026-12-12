package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Sheep is the permanent flock record. The sheep_code is generated once by
// the system and never changes, including after the animal leaves the flock.
type Sheep struct {
	ent.Schema
}

func (Sheep) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("sheep_code").MaxLen(32).NotEmpty().Unique().Immutable(),
		field.String("name").MaxRuneLen(100).Optional(),
		field.Enum("sex").Values("male", "female", "unknown"),
		optionalDate("birth_date"),
		field.Enum("status").Values("active", "sold", "deceased", "culled").Default("active"),
		field.Text("notes").Optional(),
	}, timestamps()...)
}

func (Sheep) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("photos", SheepPhoto.Type),
		edge.To("breeding_records", BreedingRecord.Type),
		edge.To("birth_records", BirthRecord.Type),
		edge.To("status_history", SheepStatusHistory.Type),
		edge.To("birth_lambs", BirthLamb.Type),
	}
}

func (Sheep) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "sex"),
		index.Fields("birth_date"),
		index.Fields("created_at"),
	}
}

func (Sheep) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sheep"},
	}
}
