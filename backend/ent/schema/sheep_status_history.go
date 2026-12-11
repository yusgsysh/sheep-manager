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

// SheepStatusHistory records every lifecycle transition (sold, deceased,
// culled). The sheep row itself is never deleted.
type SheepStatusHistory struct {
	ent.Schema
}

func (SheepStatusHistory) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("sheep_id", uuid.UUID{}),
		field.Enum("previous_status").Values("active", "sold", "deceased", "culled"),
		field.Enum("new_status").Values("sold", "deceased", "culled", "active"),
		field.Time("changed_at").Default(time.Now),
		field.Text("notes").Optional(),
	}
}

func (SheepStatusHistory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sheep", Sheep.Type).Ref("status_history").Field("sheep_id").Unique().Required(),
	}
}

func (SheepStatusHistory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sheep_id", "changed_at"),
	}
}

func (SheepStatusHistory) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sheep_status_history"},
	}
}
