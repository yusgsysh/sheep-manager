package economics

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/costcategory"
	"github.com/yusgsysh/sheep-manager/backend/ent/revenuecategory"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
)

// Categories returns all cost and revenue categories.
func (s *Service) Categories(ctx context.Context) ([]api.CostCategory, []api.RevenueCategory, error) {
	costRows, err := s.client.CostCategory.Query().
		Order(ent.Asc(costcategory.FieldSortOrder), ent.Asc(costcategory.FieldCode)).
		All(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list cost categories: %w", err)
	}
	revenueRows, err := s.client.RevenueCategory.Query().
		Order(ent.Asc(revenuecategory.FieldSortOrder), ent.Asc(revenuecategory.FieldCode)).
		All(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("list revenue categories: %w", err)
	}
	cost := make([]api.CostCategory, 0, len(costRows))
	for _, row := range costRows {
		cost = append(cost, toCostCategory(row))
	}
	revenue := make([]api.RevenueCategory, 0, len(revenueRows))
	for _, row := range revenueRows {
		revenue = append(revenue, toRevenueCategory(row))
	}
	return cost, revenue, nil
}

type CategoryInput struct {
	Name string
	Kind string
}

// CreateCostCategory adds a custom cost category.
func (s *Service) CreateCostCategory(ctx context.Context, actorID string, in CategoryInput) (api.CostCategory, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return api.CostCategory{}, &ValidationError{Fields: map[string]string{"name": "名称不能为空且不超过 100 个字符"}}
	}
	kind := costcategory.Kind(in.Kind)
	if kind == "" {
		kind = costcategory.KindDirect
	}
	if kind != costcategory.KindDirect && kind != costcategory.KindIndirect {
		return api.CostCategory{}, &ValidationError{Fields: map[string]string{"kind": "分类必须为 direct 或 indirect"}}
	}
	var out api.CostCategory
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		code := "custom_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
		row, err := tx.CostCategory.Create().
			SetCode(code).
			SetName(name).
			SetKind(kind).
			SetSortOrder(500).
			Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) {
				return ErrConflict
			}
			return fmt.Errorf("create cost category: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "cost_category.create", "cost_category", row.ID.String(), nil, map[string]any{
			"name": name, "kind": string(kind),
		}); err != nil {
			return err
		}
		out = toCostCategory(row)
		return nil
	})
	return out, err
}

// CreateRevenueCategory adds a custom revenue category.
func (s *Service) CreateRevenueCategory(ctx context.Context, actorID string, in CategoryInput) (api.RevenueCategory, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return api.RevenueCategory{}, &ValidationError{Fields: map[string]string{"name": "名称不能为空且不超过 100 个字符"}}
	}
	var out api.RevenueCategory
	err := database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		code := "custom_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
		row, err := tx.RevenueCategory.Create().
			SetCode(code).
			SetName(name).
			SetSortOrder(500).
			Save(ctx)
		if err != nil {
			if ent.IsConstraintError(err) {
				return ErrConflict
			}
			return fmt.Errorf("create revenue category: %w", err)
		}
		if err := audit.Record(ctx, tx, actorID, "revenue_category.create", "revenue_category", row.ID.String(), nil, map[string]any{
			"name": name,
		}); err != nil {
			return err
		}
		out = toRevenueCategory(row)
		return nil
	})
	return out, err
}

func toCostCategory(row *ent.CostCategory) api.CostCategory {
	return api.CostCategory{
		ID:        row.ID.String(),
		Code:      row.Code,
		Name:      row.Name,
		Kind:      string(row.Kind),
		IsSystem:  row.IsSystem,
		Active:    row.Active,
		SortOrder: row.SortOrder,
	}
}

func toRevenueCategory(row *ent.RevenueCategory) api.RevenueCategory {
	return api.RevenueCategory{
		ID:        row.ID.String(),
		Code:      row.Code,
		Name:      row.Name,
		IsSystem:  row.IsSystem,
		Active:    row.Active,
		SortOrder: row.SortOrder,
	}
}

// lookupCostCategory resolves a cost category by UUID or code.
func lookupCostCategory(ctx context.Context, client *ent.Client, ref string) (*ent.CostCategory, error) {
	if id, err := uuid.Parse(ref); err == nil {
		row, err := client.CostCategory.Get(ctx, id)
		if err != nil {
			if ent.IsNotFound(err) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		return row, nil
	}
	row, err := client.CostCategory.Query().Where(costcategory.CodeEQ(ref)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}

func lookupRevenueCategory(ctx context.Context, client *ent.Client, ref string) (*ent.RevenueCategory, error) {
	if id, err := uuid.Parse(ref); err == nil {
		row, err := client.RevenueCategory.Get(ctx, id)
		if err != nil {
			if ent.IsNotFound(err) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		return row, nil
	}
	row, err := client.RevenueCategory.Query().Where(revenuecategory.CodeEQ(ref)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return row, nil
}
