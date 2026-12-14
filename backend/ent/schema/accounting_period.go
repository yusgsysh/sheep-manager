package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AccountingPeriod locks a calendar month (YYYY-MM) against new postings and
// edits once closed, while keeping every historical row traceable.
type AccountingPeriod struct {
	ent.Schema
}

func (AccountingPeriod) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("month").MaxLen(7).NotEmpty().Unique(),
		field.Enum("status").Values("open", "closed").Default("open"),
		field.Time("closed_at").Optional(),
		field.Text("notes").Optional(),
	}, timestamps()...)
}

func (AccountingPeriod) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status"),
	}
}

func (AccountingPeriod) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "accounting_periods"}}
}
