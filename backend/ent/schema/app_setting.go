package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// AppSetting stores a JSON-encoded global business setting (gestation days,
// reminder window, timezone, ...).
type AppSetting struct {
	ent.Schema
}

func (AppSetting) Fields() []ent.Field {
	return []ent.Field{
		uuidID(),
		field.String("key").MaxLen(100).NotEmpty().Unique(),
		field.JSON("value", map[string]any{}),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (AppSetting) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "app_settings"},
	}
}
