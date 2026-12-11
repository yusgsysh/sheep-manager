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

// AuditLog is an append-only record of important business changes.
type AuditLog struct {
	ent.Schema
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.UUID("admin_user_id", uuid.UUID{}).Optional(),
		field.String("action").MaxLen(50).NotEmpty(),
		field.String("entity_type").MaxLen(50).NotEmpty(),
		field.String("entity_id").MaxLen(64).NotEmpty(),
		field.JSON("old_values", map[string]any{}).Optional(),
		field.JSON("new_values", map[string]any{}).Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}

func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("admin_user", AdminUser.Type).Ref("audit_logs").Field("admin_user_id").Unique(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at"),
		index.Fields("entity_id", "created_at"),
		index.Fields("entity_type", "entity_id", "created_at"),
	}
}

func (AuditLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "audit_logs"},
	}
}
