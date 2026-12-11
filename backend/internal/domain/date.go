// Package domain holds pure business rules that can be tested without a
// database: calendar-date arithmetic, due dates and reminder classification.
package domain

import (
	"fmt"
	"time"
)

const (
	// DateLayout is the wire and storage format for business dates.
	DateLayout = "2006-01-02"
	// MonthLayout is the format used by the calendar endpoint.
	MonthLayout = "2006-01"

	DefaultGestationDays      = 147
	DefaultReminderDaysBefore = 5
)

// Bucket classifies an active due date relative to today.
type Bucket string

const (
	BucketOverdue  Bucket = "overdue"
	BucketToday    Bucket = "today"
	BucketUpcoming Bucket = "upcoming"
	BucketLater    Bucket = "later"
)

// ParseDate parses a strict YYYY-MM-DD calendar date in UTC. Business dates are
// calendar values, never instants, so no timezone conversion is applied here.
func ParseDate(value string) (time.Time, error) {
	t, err := time.ParseInLocation(DateLayout, value, time.UTC)
	if err != nil || t.Format(DateLayout) != value {
		return time.Time{}, fmt.Errorf("invalid date %q, expected YYYY-MM-DD", value)
	}
	return t, nil
}

// FormatDate renders a calendar date as YYYY-MM-DD.
func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

// Today returns the current calendar date in the given location, at midnight
// UTC so it can be compared and formatted as a plain date.
func Today(loc *time.Location) string {
	if loc == nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	return FormatDate(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC))
}

// AddDays adds a number of calendar days to a date and returns YYYY-MM-DD.
func AddDays(date string, days int) (string, error) {
	t, err := ParseDate(date)
	if err != nil {
		return "", err
	}
	return FormatDate(t.AddDate(0, 0, days)), nil
}

// DueDate calculates mating date + gestation days.
func DueDate(matingDate string, gestationDays int) (string, error) {
	if gestationDays <= 0 {
		return "", fmt.Errorf("gestation days must be positive")
	}
	return AddDays(matingDate, gestationDays)
}

// DaysUntil returns the number of calendar days from today to due. Negative
// values mean the due date has passed.
func DaysUntil(today, due string) int {
	t, err := ParseDate(today)
	if err != nil {
		return 0
	}
	d, err := ParseDate(due)
	if err != nil {
		return 0
	}
	// Dates are UTC midnights, so the division is exact.
	return int(d.Sub(t).Hours() / 24)
}

// ClassifyDue buckets an active due date.
func ClassifyDue(today, due string, reminderDays int) Bucket {
	if reminderDays < 0 {
		reminderDays = 0
	}
	days := DaysUntil(today, due)
	switch {
	case days < 0:
		return BucketOverdue
	case days == 0:
		return BucketToday
	case days <= reminderDays:
		return BucketUpcoming
	default:
		return BucketLater
	}
}

// MonthBounds parses YYYY-MM and returns the first and last day of the month.
func MonthBounds(month string) (string, string, error) {
	t, err := time.ParseInLocation(MonthLayout, month, time.UTC)
	if err != nil {
		return "", "", fmt.Errorf("invalid month %q, expected YYYY-MM", month)
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	last := first.AddDate(0, 1, -1)
	return FormatDate(first), FormatDate(last), nil
}

// TodayMonth returns the YYYY-MM of the current date in the given location.
func TodayMonth(loc *time.Location) string {
	return Today(loc)[:7]
}
