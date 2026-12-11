package audit_test

import (
	"context"
	"testing"
	"time"

	"github.com/yusgsysh/sheep-manager/backend/internal/modules/audit"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestListFiltersOrdersAndPaginates(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	service := audit.NewService(client)
	base := time.Date(2026, time.May, 10, 8, 0, 0, 0, time.UTC)
	rows := []struct {
		action     string
		entityType string
		entityID   string
		createdAt  time.Time
	}{
		{action: "sheep.create", entityType: "sheep", entityID: "s1", createdAt: base},
		{action: "sheep.update", entityType: "sheep", entityID: "s1", createdAt: base.Add(time.Hour)},
		{action: "settings.update", entityType: "app_settings", entityID: "business", createdAt: base.Add(2 * time.Hour)},
	}
	for i, row := range rows {
		if _, err := client.AuditLog.Create().
			SetAction(row.action).
			SetEntityType(row.entityType).
			SetEntityID(row.entityID).
			SetOldValues(map[string]any{"position": i}).
			SetNewValues(map[string]any{"position": i + 1}).
			SetCreatedAt(row.createdAt).
			Save(ctx); err != nil {
			t.Fatal(err)
		}
	}

	items, total, err := service.List(ctx, "", "", 2, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 3 || len(items) != 2 {
		t.Fatalf("List total=%d items=%d, want 3 and 2", total, len(items))
	}
	if items[0].Action != "settings.update" || items[1].Action != "sheep.update" {
		t.Fatalf("newest-first order = %+v", items)
	}
	if items[1].CreatedAt.Location() != time.UTC || !items[1].CreatedAt.Equal(base.Add(time.Hour)) {
		t.Fatalf("created_at was not normalized to UTC: %v", items[1].CreatedAt)
	}

	page, total, err := service.List(ctx, "", "", 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(page) != 2 || page[0].Action != "sheep.update" || page[1].Action != "sheep.create" {
		t.Fatalf("offset page = %+v total=%d", page, total)
	}

	filtered, total, err := service.List(ctx, "sheep", "s1", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(filtered) != 2 {
		t.Fatalf("filtered total=%d items=%d, want 2 and 2", total, len(filtered))
	}
	for _, item := range filtered {
		if item.EntityType != "sheep" || item.EntityID != "s1" {
			t.Fatalf("filter returned unrelated row: %+v", item)
		}
	}

	// entity_id is useful on its own (for example from an entity detail page).
	byID, total, err := service.List(ctx, "", "business", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(byID) != 1 || byID[0].Action != "settings.update" {
		t.Fatalf("entity-id filter = %+v total=%d", byID, total)
	}
}

func TestListReturnsEmptySlice(t *testing.T) {
	ctx := context.Background()
	client, _ := testutil.Client(t)
	items, total, err := audit.NewService(client).List(ctx, "", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if items == nil || len(items) != 0 || total != 0 {
		t.Fatalf("empty List = %#v total=%d, want non-nil empty slice and zero", items, total)
	}
}
