package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// BirthRecord is the single production result for a breeding record. The
// one-to-one edge plus the database unique index prevents double registration.
type BirthRecord struct {
	ent.Schema
}

func (BirthRecord) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.UUID("breeding_record_id", uuid.UUID{}),
		field.UUID("sheep_id", uuid.UUID{}),
		date("actual_birth_date"),
		field.Text("notes").Optional(),
	}, timestamps()...)
}

func (BirthRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("breeding_record", BreedingRecord.Type).Ref("birth_record").Field("breeding_record_id").Unique().Required(),
		edge.From("sheep", Sheep.Type).Ref("birth_records").Field("sheep_id").Unique().Required(),
		edge.To("lambs", BirthLamb.Type),
	}
}

func (BirthRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("actual_birth_date", "created_at"),
	}
}

func (BirthRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "birth_records"},
	}
}
