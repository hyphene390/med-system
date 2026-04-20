package schedule

import (
	"errors"
	"fmt"
	"time"

	date "example.com/taskservice/internal/domain/task"
)

type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenDays      RecurrenceType = "even_days"
	RecurrenceOddDays       RecurrenceType = "odd_days"
)

var ErrInvalidSchedule = errors.New("invalid schedule")

// GeneratedUntil - дата, до которой задачи уже созданы.
// cron генерирует [GeneratedUntil+1 .. today+HorizonDays] и сдвигает это поле вперёд. Если еще ни разу не запускался, то поле будет nil
type Schedule struct {
	ID             int64      `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Recurrence     Recurrence `json:"recurrence"`
	Timezone       string     `json:"timezone"`
	Active         bool       `json:"active"`
	GeneratedUntil *date.Date `json:"generated_until,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (s *Schedule) Location() *time.Location {
	if s.Timezone == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

type Recurrence struct {
	Type       RecurrenceType `json:"type"`
	EveryNDays int            `json:"every_n_days,omitempty"`
	StartDate  date.Date      `json:"start_date,omitempty"`
	DayOfMonth int            `json:"day_of_month,omitempty"`
	Dates      []date.Date    `json:"dates,omitempty"`
}

// Вызывается в сервисе при POST/PUT.
func (r Recurrence) Validate() error {
	switch r.Type {
	case RecurrenceDaily:
		if r.EveryNDays < 1 {
			return fmt.Errorf("%w: every_n_days must be >= 1", ErrInvalidSchedule)
		}
		if r.StartDate.IsZero() {
			return fmt.Errorf("%w: start_date is required for daily recurrence", ErrInvalidSchedule)
		}
	case RecurrenceMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidSchedule)
		}
	case RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("%w: dates must not be empty", ErrInvalidSchedule)
		}
		for _, d := range r.Dates {
			if d.IsZero() {
				return fmt.Errorf("%w: dates contain zero date", ErrInvalidSchedule)
			}
		}
	case RecurrenceEvenDays, RecurrenceOddDays:
	default:
		return fmt.Errorf("%w: unknown recurrence type %q", ErrInvalidSchedule, r.Type)
	}
	return nil
}
