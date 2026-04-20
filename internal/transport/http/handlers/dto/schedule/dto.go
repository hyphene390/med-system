package scheduledto

import (
	"time"
)

// Request

type CreateScheduleRequest struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Recurrence  RecurrenceDTO `json:"recurrence"`
	Timezone    string        `json:"timezone"`
}

type UpdateScheduleRequest struct {
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Recurrence  RecurrenceDTO `json:"recurrence"`
	Timezone    string        `json:"timezone"`
	Active      bool          `json:"active"`
}

type RecurrenceDTO struct {
	Type       string   `json:"type"`
	EveryNDays int      `json:"every_n_days,omitempty"`
	StartDate  string   `json:"start_date,omitempty"`
	DayOfMonth int      `json:"day_of_month,omitempty"`
	Dates      []string `json:"dates,omitempty"`
}

// Response

type ScheduleDTO struct {
	ID             int64         `json:"id"`
	Title          string        `json:"title"`
	Description    string        `json:"description"`
	Recurrence     RecurrenceDTO `json:"recurrence"`
	Timezone       string        `json:"timezone"`
	Active         bool          `json:"active"`
	GeneratedUntil *string       `json:"generated_until,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}
