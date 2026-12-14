package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CostCategory classifies costs as direct or indirect. System categories are
// seeded by the economics service; users may add their own.
type CostCategory struct {
	ent.Schema
}

func (CostCategory) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("code").MaxLen(50).NotEmpty().Unique(),
		field.String("name").MaxLen(100).NotEmpty(),
		field.Enum("kind").Values("direct", "indirect").Default("direct"),
		field.Bool("is_system").Default(false),
		field.Bool("active").Default(true),
		field.Int("sort_order").Default(100),
	}, timestamps()...)
}

func (CostCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("expense_transactions", EconomicTransaction.Type),
	}
}

func (CostCategory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kind", "active"),
	}
}

func (CostCategory) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "cost_categories"}}
}
