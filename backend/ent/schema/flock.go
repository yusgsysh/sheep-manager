package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Flock is a user-defined group of sheep used as a costing and reporting
// dimension. It is intentionally lightweight and does not change sheep
// lifecycle rules.
type Flock struct {
	ent.Schema
}

func (Flock) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("name").MaxLen(100).NotEmpty().Unique(),
		field.String("location").MaxLen(120).Optional(),
		field.Text("notes").Optional(),
		field.Bool("active").Default(true),
	}, timestamps()...)
}

func (Flock) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sheep", Sheep.Type),
		edge.To("transactions", EconomicTransaction.Type),
		edge.To("allocations", CostAllocation.Type),
	}
}

func (Flock) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "flocks"}}
}
