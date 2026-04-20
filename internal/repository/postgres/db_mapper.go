package postgres

import (
	"encoding/json"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

func (r scheduleRow) toDomain() (*scheduledomain.Schedule, error) {
	var rec scheduledomain.Recurrence

	if err := json.Unmarshal(r.Recurrence, &rec); err != nil {
		return nil, err
	}

	var generated *taskdomain.Date

	if r.GeneratedUntil != nil {
		d := taskdomain.DateFromTime(*r.GeneratedUntil)
		generated = &d
	}

	sch := scheduledomain.Schedule{
		ID:             r.ID,
		Title:          r.Title,
		Description:    r.Description,
		Recurrence:     rec,
		Timezone:       r.Timezone,
		Active:         r.Active,
		GeneratedUntil: generated,
		CreatedAt:      r.CreatedAt.UTC(),
		UpdatedAt:      r.UpdatedAt.UTC(),
	}

	return &sch, nil
}
