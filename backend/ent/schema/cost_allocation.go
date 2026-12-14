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

// CostAllocation splits a cost transaction across sheep, flocks or batches.
// Amounts are exact cents and must sum to the transaction amount.
type CostAllocation struct {
	ent.Schema
}

func (CostAllocation) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("transaction_id", uuid.UUID{}),
		field.Enum("target_type").Values("sheep", "flock", "batch"),
		field.UUID("sheep_id", uuid.UUID{}).Optional(),
		field.UUID("flock_id", uuid.UUID{}).Optional(),
		field.UUID("batch_id", uuid.UUID{}).Optional(),
		field.Int64("amount_cents"),
		field.Text("note").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (CostAllocation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("transaction", EconomicTransaction.Type).Ref("allocations").Field("transaction_id").Unique().Required(),
		edge.From("sheep", Sheep.Type).Ref("cost_allocations").Field("sheep_id").Unique(),
		edge.From("flock", Flock.Type).Ref("allocations").Field("flock_id").Unique(),
		edge.From("batch", ProductionBatch.Type).Ref("allocations").Field("batch_id").Unique(),
	}
}

func (CostAllocation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("transaction_id"),
		index.Fields("sheep_id"),
		index.Fields("flock_id"),
		index.Fields("batch_id"),
		index.Fields("target_type"),
	}
}

func (CostAllocation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "cost_allocations"}}
}
