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

// BreedingRecord is one mating. A ewe may have many records over her life;
// records are never overwritten by a later mating.
type BreedingRecord struct {
	ent.Schema
}

func (BreedingRecord) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.UUID("sheep_id", uuid.UUID{}),
		date("mating_date"),
		field.Int("gestation_days").Default(147).Positive(),
		date("calculated_due_date"),
		date("due_date"),
		field.Bool("due_date_adjusted").Default(false),
		field.Time("confirmed_at").Optional(),
		field.Enum("status").
			Values("pending_confirmation", "confirmed", "not_pregnant", "birthed", "cancelled").
			Default("pending_confirmation"),
		field.Text("notes").Optional(),
	}, timestamps()...)
}

func (BreedingRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sheep", Sheep.Type).Ref("breeding_records").Field("sheep_id").Unique().Required(),
		edge.To("birth_record", BirthRecord.Type).Unique(),
		edge.To("due_date_history", DueDateHistory.Type),
	}
}

func (BreedingRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sheep_id", "mating_date"),
		index.Fields("status", "due_date"),
		index.Fields("created_at"),
	}
}

func (BreedingRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "breeding_records"},
	}
}
