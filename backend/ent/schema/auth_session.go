package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuthSession is one signed-in device. Only a hash of the refresh token is
// persisted; rotating the token replaces the hash in place.
type AuthSession struct {
	ent.Schema
}

func (AuthSession) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.String("refresh_token_hash").MaxLen(64).NotEmpty().Sensitive(),
		field.String("device_name").MaxLen(120).Optional(),
		field.String("user_agent").MaxLen(512).Optional(),
		field.String("ip_address").MaxLen(64).Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("last_used_at").Default(time.Now),
		field.Time("expires_at"),
		field.Time("revoked_at").Optional(),
	}
}

func (AuthSession) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", AdminUser.Type).Ref("sessions").Unique().Required(),
	}
}

func (AuthSession) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("expires_at"),
	}
}
