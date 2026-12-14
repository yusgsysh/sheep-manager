// Package api defines the JSON contract shared by services and handlers.
// Frontend types mirror these structs.
package api

import "time"

// SheepRef is the compact sheep representation embedded in related records.
type SheepRef struct {
	ID        string  `json:"id"`
	SheepCode string  `json:"sheep_code"`
	Name      string  `json:"name,omitempty"`
	Sex       string  `json:"sex"`
	Status    string  `json:"status"`
	PhotoID   *string `json:"photo_id"`
}

// Sheep is the list representation.
type Sheep struct {
	ID                 string           `json:"id"`
	SheepCode          string           `json:"sheep_code"`
	Name               string           `json:"name,omitempty"`
	Sex                string           `json:"sex"`
	BirthDate          *string          `json:"birth_date"`
	Status             string           `json:"status"`
	Notes              string           `json:"notes,omitempty"`
	Breed              string           `json:"breed,omitempty"`
	FlockID            *string          `json:"flock_id"`
	BatchID            *string          `json:"batch_id"`
	BirthWeightGrams   *int             `json:"birth_weight_grams"`
	CurrentWeightGrams *int             `json:"current_weight_grams"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
	PhotoID            *string          `json:"photo_id"`
	ActiveBreeding     *BreedingSummary `json:"active_breeding,omitempty"`
}

// SheepDetail adds every related history to the sheep profile.
type SheepDetail struct {
	Sheep
	Photos          []Photo           `json:"photos"`
	BreedingRecords []BreedingSummary `json:"breeding_records"`
	BirthRecords    []BirthSummary    `json:"birth_records"`
	StatusHistory   []StatusChange    `json:"status_history"`
}

// Photo is one uploaded sheep photo.
type Photo struct {
	ID              string    `json:"id"`
	SheepID         string    `json:"sheep_id"`
	URL             string    `json:"url"`
	ThumbnailURL    string    `json:"thumbnail_url"`
	OriginalName    string    `json:"original_name,omitempty"`
	MimeType        string    `json:"mime_type"`
	FileSize        int64     `json:"file_size"`
	ThumbnailWidth  int       `json:"thumbnail_width,omitempty"`
	ThumbnailHeight int       `json:"thumbnail_height,omitempty"`
	IsCurrent       bool      `json:"is_current"`
	Notes           string    `json:"notes,omitempty"`
	UploadedAt      time.Time `json:"uploaded_at"`
}

// BreedingSummary is one mating record.
type BreedingSummary struct {
	ID                string     `json:"id"`
	SheepID           string     `json:"sheep_id"`
	MatingDate        string     `json:"mating_date"`
	GestationDays     int        `json:"gestation_days"`
	CalculatedDueDate string     `json:"calculated_due_date"`
	DueDate           string     `json:"due_date"`
	DueDateAdjusted   bool       `json:"due_date_adjusted"`
	ConfirmedAt       *time.Time `json:"confirmed_at,omitempty"`
	Status            string     `json:"status"`
	Notes             string     `json:"notes,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DaysUntil         int        `json:"days_until"`
	Bucket            string     `json:"bucket"`
	Sheep             *SheepRef  `json:"sheep,omitempty"`
}

// DueDateChange records one manual due-date adjustment.
type DueDateChange struct {
	OldDueDate string    `json:"old_due_date"`
	NewDueDate string    `json:"new_due_date"`
	Reason     string    `json:"reason,omitempty"`
	ChangedAt  time.Time `json:"changed_at"`
}

// BreedingDetail adds due-date history and the resulting birth.
type BreedingDetail struct {
	BreedingSummary
	DueDateHistory []DueDateChange `json:"due_date_history"`
	Birth          *BirthSummary   `json:"birth,omitempty"`
}

// BirthSummary is one production record.
type BirthSummary struct {
	ID               string    `json:"id"`
	BreedingRecordID string    `json:"breeding_record_id"`
	SheepID          string    `json:"sheep_id"`
	ActualBirthDate  string    `json:"actual_birth_date"`
	TotalLambs       int       `json:"total_lambs"`
	LiveLambs        int       `json:"live_lambs"`
	DeadLambs        int       `json:"dead_lambs"`
	Notes            string    `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Sheep            *SheepRef `json:"sheep,omitempty"`
}

// BirthLamb is one lamb in a litter.
type BirthLamb struct {
	ID        string    `json:"id"`
	Sex       string    `json:"sex"`
	Outcome   string    `json:"outcome"`
	Notes     string    `json:"notes,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	LambSheep *SheepRef `json:"lamb_sheep,omitempty"`
}

// BirthDetail adds the lamb details.
type BirthDetail struct {
	BirthSummary
	Lambs []BirthLamb `json:"lambs"`
}

// StatusChange is one lifecycle transition.
type StatusChange struct {
	PreviousStatus string    `json:"previous_status"`
	NewStatus      string    `json:"new_status"`
	ChangedAt      time.Time `json:"changed_at"`
	Notes          string    `json:"notes,omitempty"`
}

// Reminder is a due (or overdue) breeding record shown on the dashboard.
type Reminder struct {
	BreedingID string  `json:"breeding_id"`
	SheepID    string  `json:"sheep_id"`
	SheepCode  string  `json:"sheep_code"`
	Name       string  `json:"name,omitempty"`
	PhotoID    *string `json:"photo_id"`
	MatingDate string  `json:"mating_date"`
	DueDate    string  `json:"due_date"`
	Status     string  `json:"status"`
	DaysUntil  int     `json:"days_until"`
}

// ReminderGroups are the three dashboard due-date buckets.
type ReminderGroups struct {
	Today    []Reminder `json:"today"`
	Upcoming []Reminder `json:"upcoming"`
	Overdue  []Reminder `json:"overdue"`
}

// DashboardCounts are the dashboard statistics.
type DashboardCounts struct {
	Active           int     `json:"active"`
	Male             int     `json:"male"`
	Female           int     `json:"female"`
	UnknownSex       int     `json:"unknown_sex"`
	Lambs            int     `json:"lambs"`
	Sold             int     `json:"sold"`
	Deceased         int     `json:"deceased"`
	Culled           int     `json:"culled"`
	PendingBreeding  int     `json:"pending_breeding"`
	Confirmed        int     `json:"confirmed_pregnant"`
	DueToday         int     `json:"due_today"`
	DueUpcoming      int     `json:"due_upcoming"`
	Overdue          int     `json:"overdue"`
	MonthExpected    int     `json:"month_expected"`
	MonthBirths      int     `json:"month_births"`
	TotalBirths      int     `json:"total_births"`
	TotalLambs       int     `json:"total_lambs"`
	TotalLive        int     `json:"total_live"`
	TotalDead        int     `json:"total_dead"`
	AvgLambsPerBirth float64 `json:"avg_lambs_per_birth"`
}

// Settings are the configurable global business parameters.
type Settings struct {
	DefaultGestationDays int    `json:"default_gestation_days"`
	ReminderDaysBefore   int    `json:"reminder_days_before"`
	Timezone             string `json:"timezone"`
}

// DashboardSummary is the whole home screen in one response.
type DashboardSummary struct {
	Today     string          `json:"today"`
	Settings  Settings        `json:"settings"`
	Counts    DashboardCounts `json:"counts"`
	Reminders ReminderGroups  `json:"reminders"`
	Pending   []Reminder      `json:"pending"`
}

// CalendarEvent is one due date or actual birth on a calendar day.
type CalendarEvent struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	SheepID   string `json:"sheep_id"`
	SheepCode string `json:"sheep_code"`
	Name      string `json:"name,omitempty"`
	Status    string `json:"status,omitempty"`
	Date      string `json:"date"`
}

// CalendarDay groups events by ISO date.
type CalendarDay struct {
	Date   string          `json:"date"`
	Events []CalendarEvent `json:"events"`
}

// CalendarMonth is a month of events keyed by YYYY-MM-DD.
type CalendarMonth struct {
	Month string                     `json:"month"`
	Days  map[string][]CalendarEvent `json:"days"`
}

// AuditLog is one append-only audit entry.
type AuditLog struct {
	ID         string         `json:"id"`
	Action     string         `json:"action"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	OldValues  map[string]any `json:"old_values,omitempty"`
	NewValues  map[string]any `json:"new_values,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}
