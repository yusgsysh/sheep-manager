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

// SheepPhoto is an immutable uploaded file. Replacing the current photo only
// flips is_current; the old file and row stay in history.
type SheepPhoto struct {
	ent.Schema
}

func (SheepPhoto) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("sheep_id", uuid.UUID{}),
		field.String("storage_key").MaxLen(500).NotEmpty().Unique(),
		field.String("original_name").MaxLen(255).Optional(),
		field.String("mime_type").MaxLen(100).NotEmpty(),
		field.Int64("file_size"),
		field.Bool("is_current").Default(false),
		field.Text("notes").Optional(),
		field.Time("uploaded_at"),
	}
}

func (SheepPhoto) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sheep", Sheep.Type).Ref("photos").Field("sheep_id").Unique().Required(),
	}
}

func (SheepPhoto) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sheep_id"),
	}
}

func (SheepPhoto) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "sheep_photos"},
	}
}
