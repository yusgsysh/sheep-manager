package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// AdminUser is the single flock administrator. Multiple devices sign in with
// the same account through independent AuthSession rows.
type AdminUser struct {
	ent.Schema
}

func (AdminUser) Fields() []ent.Field {
	return append([]ent.Field{
		uuidID(),
		field.String("username").MaxLen(100).NotEmpty().Unique(),
		field.String("password_hash").NotEmpty().Sensitive(),
	}, timestamps()...)
}

func (AdminUser) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("sessions", AuthSession.Type),
		edge.To("audit_logs", AuditLog.Type),
	}
}
