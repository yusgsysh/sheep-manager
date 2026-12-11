// Package audit writes append-only audit entries inside business transactions.
package audit

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
)

// Record appends an audit entry to the given transaction. A missing or invalid
// actor id simply leaves the actor unset; the entry itself is always written.
func Record(ctx context.Context, tx *ent.Tx, actorID, action, entityType, entityID string, oldValues, newValues map[string]any) error {
	builder := tx.AuditLog.Create().
		SetAction(action).
		SetEntityType(entityType).
		SetEntityID(entityID)
	if id, err := uuid.Parse(actorID); err == nil {
		builder = builder.SetAdminUserID(id)
	}
	if len(oldValues) > 0 {
		builder = builder.SetOldValues(oldValues)
	}
	if len(newValues) > 0 {
		builder = builder.SetNewValues(newValues)
	}
	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf("write audit log: %w", err)
	}
	return nil
}
