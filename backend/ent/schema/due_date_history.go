package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DueDateHistory keeps the reason and previous value of every manual due-date
// adjustment so the change can be explained later.
type DueDateHistory struct {
	ent.Schema
}

func (DueDateHistory) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("breeding_record_id", uuid.UUID{}),
		date("old_due_date"),
		date("new_due_date"),
		field.Text("reason").Optional(),
		field.Time("changed_at").Default(time.Now),
	}
}

func (DueDateHistory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("breeding_record", BreedingRecord.Type).Ref("due_date_history").Field("breeding_record_id").Unique().Required(),
	}
}

func (DueDateHistory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("breeding_record_id", "changed_at"),
	}
}

func (DueDateHistory) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "due_date_history"},
	}
}
