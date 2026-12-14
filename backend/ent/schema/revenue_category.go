package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// RevenueCategory classifies operating revenue.
type RevenueCategory struct {
	ent.Schema
}

func (RevenueCategory) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("code").MaxLen(50).NotEmpty().Unique(),
		field.String("name").MaxLen(100).NotEmpty(),
		field.Bool("is_system").Default(false),
		field.Bool("active").Default(true),
		field.Int("sort_order").Default(100),
	}, timestamps()...)
}

func (RevenueCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("revenue_transactions", EconomicTransaction.Type),
	}
}

func (RevenueCategory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("active"),
	}
}

func (RevenueCategory) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "revenue_categories"}}
}
