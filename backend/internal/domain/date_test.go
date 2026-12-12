package domain

import (
	"testing"
	"time"
)

func TestDueDateAndBuckets(t *testing.T) {
	due, err := DueDate("2026-12-01", 147)
	if err != nil {
		t.Fatalf("DueDate: %v", err)
	}
	if due != "2027-04-27" {
		t.Fatalf("due date = %s, want 2027-04-27", due)
	}

	cases := []struct {
		due  string
		want Bucket
	}{
		{"2027-04-21", BucketOverdue},
		{"2027-04-22", BucketToday},
		{"2027-04-23", BucketUpcoming},
		{"2027-04-27", BucketUpcoming},
		{"2027-04-28", BucketLater},
	}
	for _, tc := range cases {
		if got := ClassifyDue("2027-04-22", tc.due, 5); got != tc.want {
			t.Errorf("ClassifyDue(%s) = %s, want %s", tc.due, got, tc.want)
		}
	}
}

func TestDaysUntil(t *testing.T) {
	if got := DaysUntil("2027-04-22", "2027-04-27"); got != 5 {
		t.Fatalf("DaysUntil = %d, want 5", got)
	}
	if got := DaysUntil("2027-04-27", "2027-04-22"); got != -5 {
		t.Fatalf("DaysUntil = %d, want -5", got)
	}
}

func TestAddDaysCrossesMonthAndYear(t *testing.T) {
	got, err := AddDays("2026-12-31", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != "2027-01-01" {
		t.Fatalf("AddDays = %s, want 2027-01-01", got)
	}
}

func TestMonthBounds(t *testing.T) {
	first, last, err := MonthBounds("2028-02")
	if err != nil {
		t.Fatal(err)
	}
	// 2028 is a leap year.
	if first != "2028-02-01" || last != "2028-02-29" {
		t.Fatalf("bounds = %s..%s", first, last)
	}
	if _, _, err := MonthBounds("2028-13"); err == nil {
		t.Fatal("expected invalid month error")
	}
}

func TestParseDateRejectsNonDate(t *testing.T) {
	for _, value := range []string{"", "2026-1-1", "01/02/2026", "2026-02-30"} {
		if _, err := ParseDate(value); err == nil {
			t.Errorf("ParseDate(%q) should fail", value)
		}
	}
}

func TestDueDateRejectsNonPositiveGestation(t *testing.T) {
	for _, days := range []int{0, -1} {
		if _, err := DueDate("2026-12-01", days); err == nil {
			t.Errorf("DueDate gestation=%d should fail", days)
		}
	}
}

func TestClassifyDueReminderBoundaries(t *testing.T) {
	today := "2027-04-22"
	cases := []struct {
		due      string
		reminder int
		want     Bucket
	}{
		{"2027-04-21", 5, BucketOverdue},
		{"2027-04-22", 5, BucketToday},
		{"2027-04-23", 5, BucketUpcoming},
		{"2027-04-27", 5, BucketUpcoming},
		{"2027-04-28", 5, BucketLater},
		{"2027-04-23", 0, BucketLater},
		{"2027-04-23", -1, BucketLater},
	}
	for _, tc := range cases {
		if got := ClassifyDue(today, tc.due, tc.reminder); got != tc.want {
			t.Errorf("ClassifyDue(%s, reminder=%d) = %s, want %s", tc.due, tc.reminder, got, tc.want)
		}
	}
}

func TestFormatDateAndToday(t *testing.T) {
	date := time.Date(2026, 12, 12, 23, 59, 59, 0, time.UTC)
	if got := FormatDate(date); got != "2026-12-12" {
		t.Fatalf("FormatDate = %s", got)
	}
	today := Today(time.UTC)
	if _, err := ParseDate(today); err != nil {
		t.Fatalf("Today returned invalid date %q: %v", today, err)
	}
	if len(today) != len(DateLayout) {
		t.Fatalf("Today = %q", today)
	}
	if month := TodayMonth(time.UTC); len(month) != len(MonthLayout) || month != today[:7] {
		t.Fatalf("TodayMonth = %q, Today = %q", month, today)
	}
}

func TestAddDaysRejectsInvalidDate(t *testing.T) {
	if _, err := AddDays("2026-02-30", 1); err == nil {
		t.Fatal("AddDays accepted an invalid calendar date")
	}
}
