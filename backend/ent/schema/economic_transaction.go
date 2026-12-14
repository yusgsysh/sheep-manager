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

// EconomicTransaction is one immutable-identity cost or revenue record. Amounts
// are stored as exact integer cents. Corrections keep history: reversals append
// a negated row and mark the original reversed instead of deleting anything.
type EconomicTransaction struct {
	ent.Schema
}

func (EconomicTransaction) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.Enum("type").Values("expense", "revenue"),
		field.UUID("cost_category_id", uuid.UUID{}).Optional(),
		field.UUID("revenue_category_id", uuid.UUID{}).Optional(),
		field.Int64("amount_cents"),
		date("transaction_date"),
		field.Int64("quantity_milli").Default(0),
		field.String("quantity_unit").MaxLen(20).Optional(),
		field.Int64("unit_price_cents").Default(0),
		field.String("description").MaxLen(255).Optional(),
		field.Text("notes").Optional(),
		field.String("supplier").MaxLen(200).Optional(),
		field.String("buyer").MaxLen(200).Optional(),
		field.String("document_ref").MaxLen(200).Optional(),
		field.Enum("status").Values("active", "reversed", "cancelled").Default("active"),
		field.Enum("accounting_status").Values("pending", "posted").Default("posted"),
		field.Enum("payment_status").Values("unpaid", "paid").Default("paid"),
		optionalDate("payment_date"),
		field.Enum("recurrence").Values("one_time", "monthly", "quarterly", "yearly").Default("one_time"),
		field.UUID("recurrence_group_id", uuid.UUID{}).Optional(),
		optionalDate("recurrence_end_date"),
		field.UUID("reversal_of_id", uuid.UUID{}).Optional(),
		field.UUID("sheep_id", uuid.UUID{}).Optional(),
		field.UUID("flock_id", uuid.UUID{}).Optional(),
		field.UUID("batch_id", uuid.UUID{}).Optional(),
		field.String("source_type").MaxLen(50).Optional(),
		field.String("source_id").MaxLen(64).Optional(),
		field.Time("reversed_at").Optional(),
	}, timestamps()...)
}

func (EconomicTransaction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("cost_category", CostCategory.Type).
			Ref("expense_transactions").
			Field("cost_category_id").
			Unique(),
		edge.From("revenue_category", RevenueCategory.Type).
			Ref("revenue_transactions").
			Field("revenue_category_id").
			Unique(),
		edge.From("sheep", Sheep.Type).Ref("economic_transactions").Field("sheep_id").Unique(),
		edge.From("flock", Flock.Type).Ref("transactions").Field("flock_id").Unique(),
		edge.From("batch", ProductionBatch.Type).Ref("transactions").Field("batch_id").Unique(),
		edge.To("allocations", CostAllocation.Type),
		edge.To("valuations", LivestockValuation.Type),
	}
}

func (EconomicTransaction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("transaction_date"),
		index.Fields("type", "transaction_date"),
		index.Fields("status", "transaction_date"),
		index.Fields("accounting_status", "transaction_date"),
		index.Fields("cost_category_id", "transaction_date"),
		index.Fields("revenue_category_id", "transaction_date"),
		index.Fields("sheep_id", "transaction_date"),
		index.Fields("flock_id", "transaction_date"),
		index.Fields("batch_id", "transaction_date"),
		index.Fields("recurrence_group_id"),
		index.Fields("reversal_of_id"),
	}
}

func (EconomicTransaction) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "economic_transactions"}}
}
