package dashboard_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yusgsysh/sheep-manager/backend/ent"
	"github.com/yusgsysh/sheep-manager/backend/ent/birthlamb"
	"github.com/yusgsysh/sheep-manager/backend/ent/breedingrecord"
	"github.com/yusgsysh/sheep-manager/backend/ent/sheep"
	"github.com/yusgsysh/sheep-manager/backend/internal/api"
	"github.com/yusgsysh/sheep-manager/backend/internal/domain"
	"github.com/yusgsysh/sheep-manager/backend/internal/modules/dashboard"
	"github.com/yusgsysh/sheep-manager/backend/internal/testutil"
)

func TestSummaryCombinesCountsAndReminderGroups(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := dashboard.NewService(client, settingsService)
	today := settingsService.Today()

	mother := testutil.Sheep(t, client, "SHEEP-001", "母羊", sheep.SexFemale, sheep.StatusActive)
	testutil.Sheep(t, client, "SHEEP-002", "公羊", sheep.SexMale, sheep.StatusActive)
	testutil.Sheep(t, client, "SHEEP-003", "未知", sheep.SexUnknown, sheep.StatusActive)
	testutil.Sheep(t, client, "SHEEP-004", "已售", sheep.SexFemale, sheep.StatusSold)
	testutil.Sheep(t, client, "SHEEP-005", "死亡", sheep.SexMale, sheep.StatusDeceased)
	testutil.Sheep(t, client, "SHEEP-006", "淘汰", sheep.SexFemale, sheep.StatusCulled)
	lambDate, _ := domain.AddDays(today, -10)
	if _, err := client.Sheep.Create().
		SetSheepCode("SHEEP-007").SetName("羔羊").SetSex(sheep.SexFemale).
		SetStatus(sheep.StatusActive).SetBirthDate(lambDate).Save(ctx); err != nil {
		t.Fatal(err)
	}

	monthFirst, monthLast, err := domain.MonthBounds(today[:7])
	if err != nil {
		t.Fatal(err)
	}
	mating, _ := domain.AddDays(today, -147)
	testutil.Breeding(t, client, mother.ID, mating, today, breedingrecord.StatusConfirmed)
	overdue, _ := domain.AddDays(today, -1)
	upcoming, _ := domain.AddDays(today, 2)
	testutil.Breeding(t, client, mother.ID, overdue, overdue, breedingrecord.StatusPendingConfirmation)
	testutil.Breeding(t, client, mother.ID, upcoming, upcoming, breedingrecord.StatusPendingConfirmation)
	inactive := testutil.Sheep(t, client, "SHEEP-008", "停用母羊", sheep.SexFemale, sheep.StatusSold)
	testutil.Breeding(t, client, inactive.ID, today, today, breedingrecord.StatusConfirmed)

	// One birth in the current month with one live and one stillborn lamb.
	birthDue, _ := domain.AddDays(monthFirst, -1)
	birthMating, _ := domain.AddDays(birthDue, -147)
	birthBreeding := testutil.Breeding(t, client, mother.ID, birthMating, birthDue, breedingrecord.StatusBirthed)
	birth, err := client.BirthRecord.Create().
		SetBreedingRecordID(birthBreeding.ID).
		SetSheepID(mother.ID).
		SetActualBirthDate(monthFirst).
		Save(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, outcome := range []birthlamb.Outcome{birthlamb.OutcomeLive, birthlamb.OutcomeStillborn} {
		if _, err := client.BirthLamb.Create().
			SetBirthRecordID(birth.ID).SetSex(birthlamb.SexFemale).SetOutcome(outcome).Save(ctx); err != nil {
			t.Fatal(err)
		}
	}

	summary, err := service.Summary(ctx)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	counts := summary.Counts
	if counts.Active != 4 || counts.Female != 2 || counts.Male != 1 || counts.UnknownSex != 1 || counts.Lambs != 1 {
		t.Fatalf("flock counts = %+v", counts)
	}
	if counts.Sold != 2 || counts.Deceased != 1 || counts.Culled != 1 {
		t.Fatalf("status counts = %+v", counts)
	}
	if counts.PendingBreeding != 2 || counts.Confirmed != 2 {
		t.Fatalf("breeding lifecycle counts = %+v", counts)
	}
	if counts.Overdue != 1 || counts.DueToday != 1 || counts.DueUpcoming != 1 {
		t.Fatalf("reminder counts = %+v, groups=%+v", counts, summary.Reminders)
	}
	if len(summary.Reminders.Overdue) != 1 || len(summary.Reminders.Today) != 1 || len(summary.Reminders.Upcoming) != 1 {
		t.Fatalf("reminder groups = %+v", summary.Reminders)
	}
	if summary.Reminders.Overdue[0].DaysUntil != -1 || summary.Reminders.Today[0].DaysUntil != 0 || summary.Reminders.Upcoming[0].DaysUntil != 2 {
		t.Fatalf("reminder day offsets = %+v", summary.Reminders)
	}
	if counts.TotalBirths != 1 || counts.MonthBirths != 1 || counts.TotalLambs != 2 || counts.TotalLive != 1 || counts.TotalDead != 1 || counts.AvgLambsPerBirth != 2 {
		t.Fatalf("birth counts = %+v", counts)
	}
	if len(summary.Pending) != 2 {
		t.Fatalf("pending records = %d, want 2", len(summary.Pending))
	}

	// MonthExpected includes every open active-owner record due this month,
	// including records outside the short upcoming reminder window.
	wantMonthExpected := 0
	for _, due := range []string{today, overdue, upcoming} {
		if due >= monthFirst && due <= monthLast {
			wantMonthExpected++
		}
	}
	if counts.MonthExpected != wantMonthExpected {
		t.Fatalf("month expected = %d, want %d (today=%s month=%s..%s)", counts.MonthExpected, wantMonthExpected, today, monthFirst, monthLast)
	}
}

func TestRemindersDoesNotRunSummaryQueries(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := dashboard.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "母羊", sheep.SexFemale, sheep.StatusActive)
	today := settingsService.Today()
	testutil.Breeding(t, client, mother.ID, today, today, breedingrecord.StatusConfirmed)

	var queries atomic.Int64
	client.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, query ent.Query) (ent.Value, error) {
			queries.Add(1)
			return next.Query(ctx, query)
		})
	}))

	if _, err := service.Reminders(ctx); err != nil {
		t.Fatalf("Reminders: %v", err)
	}
	reminderQueries := queries.Load()
	queries.Store(0)
	if _, err := service.Summary(ctx); err != nil {
		t.Fatalf("Summary: %v", err)
	}
	summaryQueries := queries.Load()
	if reminderQueries == 0 || summaryQueries <= reminderQueries {
		t.Fatalf("query counts: reminders=%d summary=%d; reminders must not run the full summary", reminderQueries, summaryQueries)
	}
}

func TestOverdueRemindersAreCappedAndPaginated(t *testing.T) {
	ctx := context.Background()
	client, settingsService := testutil.Client(t)
	service := dashboard.NewService(client, settingsService)
	mother := testutil.Sheep(t, client, "SHEEP-001", "母羊", sheep.SexFemale, sheep.StatusActive)
	today := settingsService.Today()

	const overdueCount = 105
	for i := range overdueCount {
		due, _ := domain.AddDays(today, -(overdueCount - i))
		mating, _ := domain.AddDays(due, -147)
		testutil.Breeding(t, client, mother.ID, mating, due, breedingrecord.StatusConfirmed)
	}
	testutil.Breeding(t, client, mother.ID, today, today, breedingrecord.StatusConfirmed)
	upcoming, _ := domain.AddDays(today, 2)
	testutil.Breeding(t, client, mother.ID, upcoming, upcoming, breedingrecord.StatusConfirmed)

	summary, err := service.Summary(ctx)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	if summary.Counts.Overdue != overdueCount || len(summary.Reminders.Overdue) != 100 {
		t.Fatalf("summary overdue total=%d items=%d, want 105 and 100", summary.Counts.Overdue, len(summary.Reminders.Overdue))
	}
	if len(summary.Reminders.Today) != 1 || len(summary.Reminders.Upcoming) != 1 {
		t.Fatalf("non-overdue reminders were unexpectedly paginated: %+v", summary.Reminders)
	}
	firstDue, _ := domain.AddDays(today, -overdueCount)
	lastDefaultDue, _ := domain.AddDays(today, -6)
	if summary.Reminders.Overdue[0].DueDate != firstDue || summary.Reminders.Overdue[99].DueDate != lastDefaultDue {
		t.Fatalf("default overdue page range = %s..%s, want %s..%s", summary.Reminders.Overdue[0].DueDate, summary.Reminders.Overdue[99].DueDate, firstDue, lastDefaultDue)
	}

	page, total, err := service.RemindersPage(ctx, 2, 100)
	if err != nil {
		t.Fatalf("RemindersPage: %v", err)
	}
	if total != overdueCount || len(page.Overdue) != 2 {
		t.Fatalf("page total=%d items=%d, want 105 and 2", total, len(page.Overdue))
	}
	wantFirst, _ := domain.AddDays(today, -5)
	wantSecond, _ := domain.AddDays(today, -4)
	if page.Overdue[0].DueDate != wantFirst || page.Overdue[1].DueDate != wantSecond {
		t.Fatalf("second overdue page = %s, %s; want %s, %s", page.Overdue[0].DueDate, page.Overdue[1].DueDate, wantFirst, wantSecond)
	}
	if len(page.Today) != 1 || len(page.Upcoming) != 1 {
		t.Fatalf("today/upcoming missing from later page: %+v", page)
	}

	// The HTTP response keeps the original ReminderGroups shape; pagination
	// metadata is additive and carried in headers.
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := dashboard.NewHandler(service)
	handler.Register(router.Group("/api/v1"))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard/reminders?overdue_limit=999&overdue_offset=104", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET reminders = %d: %s", response.Code, response.Body.String())
	}
	var body api.ReminderGroups
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	lastDue, _ := domain.AddDays(today, -1)
	if len(body.Overdue) != 1 || body.Overdue[0].DueDate != lastDue {
		t.Fatalf("last overdue page = %+v, want due date %s", body.Overdue, lastDue)
	}
	if response.Header().Get("X-Overdue-Total") != strconv.Itoa(overdueCount) ||
		response.Header().Get("X-Overdue-Limit") != "200" ||
		response.Header().Get("X-Overdue-Offset") != "104" {
		t.Fatalf("pagination headers = %v", response.Header())
	}
}
