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

// LivestockValuation is an append-only ledger of biological asset value. Cost
// transactions accumulate sheep value, manual adjustments and estimates are
// recorded explicitly, and sale/death/cull appends a write-off entry.
type LivestockValuation struct {
	ent.Schema
}

func (LivestockValuation) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("sheep_id", uuid.UUID{}),
		date("valuation_date"),
		field.Enum("entry_type").
			Values("purchase", "self_raised", "cost_accumulation", "manual_adjustment", "write_off", "reversal").
			Default("manual_adjustment"),
		field.Int64("amount_cents"),
		field.Int64("estimated_sale_value_cents").Optional(),
		field.Text("basis").Optional(),
		field.String("source_type").MaxLen(50).Optional(),
		field.String("source_id").MaxLen(64).Optional(),
		field.UUID("transaction_id", uuid.UUID{}).Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (LivestockValuation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sheep", Sheep.Type).Ref("valuations").Field("sheep_id").Unique().Required(),
		edge.From("transaction", EconomicTransaction.Type).Ref("valuations").Field("transaction_id").Unique(),
	}
}

func (LivestockValuation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sheep_id", "valuation_date"),
		index.Fields("valuation_date"),
		index.Fields("transaction_id"),
	}
}

func (LivestockValuation) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "livestock_valuations"}}
}
