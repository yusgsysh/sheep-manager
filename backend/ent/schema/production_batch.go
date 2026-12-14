package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ProductionBatch is a feeding/fattening cohort used to measure input,
// output and ROI across a bounded period of production.
type ProductionBatch struct {
	ent.Schema
}

func (ProductionBatch) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("code").MaxLen(50).NotEmpty().Unique(),
		field.String("name").MaxLen(100).NotEmpty(),
		date("start_date"),
		optionalDate("end_date"),
		field.Enum("status").Values("active", "closed").Default("active"),
		field.Text("notes").Optional(),
	}, timestamps()...)
}

func (ProductionBatch) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sheep", Sheep.Type),
		edge.To("transactions", EconomicTransaction.Type),
		edge.To("allocations", CostAllocation.Type),
	}
}

func (ProductionBatch) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status", "start_date"),
	}
}

func (ProductionBatch) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "production_batches"}}
}
