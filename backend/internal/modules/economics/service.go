// Package economics implements farm cost/revenue bookkeeping, biological asset
// valuation, period locking and profitability analytics on top of the existing
// sheep and production records.
package economics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/accountingperiod"
	"github.com/yusgsysh/sheep-manager/backend/ent/costcategory"
	"github.com/yusgsysh/sheep-manager/backend/ent/revenuecategory"
	"github.com/yusgsysh/sheep-manager/backend/internal/database"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/settings"
)

// ErrNotFound is returned when an economic record does not exist.
var ErrNotFound = errors.New("economic record not found")

// ErrConflict is returned for invalid lifecycle transitions or duplicates.
var ErrConflict = errors.New("operation conflicts with the current state")

// ErrPeriodClosed is returned when a write targets a closed accounting month.
var ErrPeriodClosed = errors.New("accounting period is closed")

// ValidationError reports per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string { return "validation failed" }

// Service owns all economic operations.
type Service struct {
	client   *ent.Client
	settings *settings.Service
}

// NewService builds the economics service and seeds the built-in categories.
func NewService(ctx context.Context, client *ent.Client, settingsService *settings.Service) (*Service, error) {
	s := &Service{client: client, settings: settingsService}
	if err := s.seedCategories(ctx); err != nil {
		return nil, err
	}
	return s, nil
}

type defaultCostCategory struct {
	Code string
	Name string
	Kind costcategory.Kind
}

type defaultRevenueCategory struct {
	Code string
	Name string
}

var defaultCostCategories = []defaultCostCategory{
	{"purchase", "购羊成本", costcategory.KindDirect},
	{"feed", "饲料成本", costcategory.KindDirect},
	{"forage", "草料及牧草成本", costcategory.KindDirect},
	{"medicine", "药品及疫苗成本", costcategory.KindDirect},
	{"veterinary", "防疫和治疗费用", costcategory.KindDirect},
	{"labor", "人工成本", costcategory.KindDirect},
	{"breeding", "配种及繁殖成本", costcategory.KindDirect},
	{"transport", "运输费用", costcategory.KindDirect},
	{"land_rent", "场地租赁", costcategory.KindIndirect},
	{"utilities", "水电费用", costcategory.KindIndirect},
	{"depreciation", "设备折旧", costcategory.KindIndirect},
	{"pen_maintenance", "圈舍维护", costcategory.KindIndirect},
	{"management", "管理费用", costcategory.KindIndirect},
	{"other_operating", "其他运营支出", costcategory.KindIndirect},
}

var defaultRevenueCategories = []defaultRevenueCategory{
	{"live_sheep", "活羊销售"},
	{"mutton", "羊肉销售"},
	{"lamb", "羔羊销售"},
	{"wool_byproduct", "羊毛及其他副产品销售"},
	{"cull_sheep", "淘汰羊销售"},
	{"other", "其他经营收入"},
}

func (s *Service) seedCategories(ctx context.Context) error {
	return database.WithTx(ctx, s.client, func(tx *ent.Tx) error {
		for index, item := range defaultCostCategories {
			exists, err := tx.CostCategory.Query().Where(costcategory.CodeEQ(item.Code)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("check cost category: %w", err)
			}
			if exists {
				continue
			}
			if _, err := tx.CostCategory.Create().
				SetCode(item.Code).
				SetName(item.Name).
				SetKind(item.Kind).
				SetIsSystem(true).
				SetSortOrder((index + 1) * 10).
				Save(ctx); err != nil {
				return fmt.Errorf("seed cost category %s: %w", item.Code, err)
			}
		}
		for index, item := range defaultRevenueCategories {
			exists, err := tx.RevenueCategory.Query().Where(revenuecategory.CodeEQ(item.Code)).Exist(ctx)
			if err != nil {
				return fmt.Errorf("check revenue category: %w", err)
			}
			if exists {
				continue
			}
			if _, err := tx.RevenueCategory.Create().
				SetCode(item.Code).
				SetName(item.Name).
				SetIsSystem(true).
				SetSortOrder((index + 1) * 10).
				Save(ctx); err != nil {
				return fmt.Errorf("seed revenue category %s: %w", item.Code, err)
			}
		}
		return nil
	})
}

// periodClosed reports whether the calendar month containing date is locked.
func periodClosed(ctx context.Context, client *ent.Client, date string) (bool, error) {
	if len(date) < 7 {
		return false, nil
	}
	month := date[:7]
	exists, err := client.AccountingPeriod.Query().
		Where(accountingperiod.MonthEQ(month), accountingperiod.StatusEQ(accountingperiod.StatusClosed)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("check accounting period: %w", err)
	}
	return exists, nil
}

func requireOpenPeriod(ctx context.Context, client *ent.Client, date string) error {
	closed, err := periodClosed(ctx, client, date)
	if err != nil {
		return err
	}
	if closed {
		return ErrPeriodClosed
	}
	return nil
}

func validDate(value string) bool {
	_, err := domain.ParseDate(value)
	return err == nil
}

func validMonth(value string) bool {
	if len(value) != 7 {
		return false
	}
	_, _, err := domain.MonthBounds(value)
	return err == nil
}

func trim(value string) string { return strings.TrimSpace(value) }

func (s *Service) nowUTC() time.Time { return time.Now().UTC() }
