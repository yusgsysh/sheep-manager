package domain

import "testing"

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
