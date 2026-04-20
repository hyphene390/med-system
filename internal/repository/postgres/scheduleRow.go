package postgres

import "time"

type scheduleRow struct {
	ID             int64
	Title          string
	Description    string
	Recurrence     []byte
	Timezone       string
	Active         bool
	GeneratedUntil *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
