// Package audit exposes the append-only audit log for inspection.
package audit

import (
	"context"
	"fmt"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/auditlog"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
)

// Service reads audit entries.
type Service struct {
	client *ent.Client
}

// NewService builds the audit query service.
func NewService(client *ent.Client) *Service {
	return &Service{client: client}
}

// List returns audit entries newest first, optionally filtered by entity.
func (s *Service) List(ctx context.Context, entityType, entityID string, limit, offset int) ([]api.AuditLog, int, error) {
	query := s.client.AuditLog.Query()
	if entityType != "" {
		query = query.Where(auditlog.EntityTypeEQ(entityType))
	}
	if entityID != "" {
		query = query.Where(auditlog.EntityIDEQ(entityID))
	}
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count audit logs: %w", err)
	}
	rows, err := query.
		Order(ent.Desc(auditlog.FieldCreatedAt), ent.Desc(auditlog.FieldID)).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit logs: %w", err)
	}
	out := make([]api.AuditLog, 0, len(rows))
	for _, row := range rows {
		out = append(out, api.AuditLog{
			ID:         row.ID.String(),
			Action:     row.Action,
			EntityType: row.EntityType,
			EntityID:   row.EntityID,
			OldValues:  row.OldValues,
			NewValues:  row.NewValues,
			CreatedAt:  row.CreatedAt.UTC(),
		})
	}
	return out, total, nil
}
