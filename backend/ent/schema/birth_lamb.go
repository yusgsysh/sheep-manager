package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// BirthLamb is one lamb born in a litter. Live lambs may be linked to their own
// sheep profile; stillborn lambs are recorded here only.
type BirthLamb struct {
	ent.Schema
}

func (BirthLamb) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.Enum("sex").Values("male", "female", "unknown"),
		field.Enum("outcome").Values("live", "stillborn"),
		field.Text("notes").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (BirthLamb) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("birth_record", BirthRecord.Type).Ref("lambs").Unique().Required(),
		edge.From("lamb_sheep", Sheep.Type).Ref("birth_lambs").Unique(),
	}
}

func (BirthLamb) Indexes() []ent.Index {
	return []ent.Index{
		index.Edges("birth_record"),
	}
}

func (BirthLamb) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "birth_lambs"},
	}
}
