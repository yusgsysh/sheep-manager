package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// uuidID returns the textual UUID primary key used by every entity. The
// explicit column type keeps SQLite storage textual and PostgreSQL native.
func uuidID() ent.Field {
	return field.UUID("id", uuid.UUID{}).
		Default(uuid.New).
		SchemaType(map[string]string{
			dialect.Postgres: "uuid",
			dialect.SQLite:   "text",
		})
}

// date returns a business date stored as an ISO-8601 calendar date
// (YYYY-MM-DD). Keeping dates as plain strings avoids UTC/local shifts at
// midnight; the application interprets them in APP_TIMEZONE.
func date(name string) ent.Field {
	return field.String(name).MaxLen(10)
}

func optionalDate(name string) ent.Field {
	return field.String(name).MaxLen(10).Optional()
}

// timestamps returns the standard created_at / updated_at pair.
func timestamps() []ent.Field {
	return []ent.Field{
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
