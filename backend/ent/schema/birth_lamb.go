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

// BirthLamb is one lamb born in a litter. Live lambs may be linked to their own
// sheep profile; stillborn lambs are recorded here only.
type BirthLamb struct {
	ent.Schema
}

func (BirthLamb) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("birth_record_id", uuid.UUID{}),
		field.UUID("lamb_sheep_id", uuid.UUID{}).Optional(),
		field.Enum("sex").Values("male", "female", "unknown"),
		field.Enum("outcome").Values("live", "stillborn"),
		field.Text("notes").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (BirthLamb) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("birth_record", BirthRecord.Type).Ref("lambs").Field("birth_record_id").Unique().Required(),
		edge.From("lamb_sheep", Sheep.Type).Ref("birth_lambs").Field("lamb_sheep_id").Unique(),
	}
}

func (BirthLamb) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("birth_record_id"),
	}
}

func (BirthLamb) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "birth_lambs"},
	}
}
