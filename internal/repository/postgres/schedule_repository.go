package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) Create(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	recurrenceJSON, err := json.Marshal(s.Recurrence)
	if err != nil {
		return nil, err
	}

	const query = `
		INSERT INTO task_schedules
			(title, description, recurrence, timezone, active, generated_until, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, title, description, recurrence, timezone, active, generated_until, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query,
		s.Title, s.Description, recurrenceJSON, s.Timezone, s.Active,
		dateToNullable(s.GeneratedUntil),
		s.CreatedAt, s.UpdatedAt,
	)
	return scanSchedule(row)
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, recurrence, timezone, active, generated_until, created_at, updated_at
		FROM task_schedules WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	s, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return s, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error) {
	recurrenceJSON, err := json.Marshal(s.Recurrence)
	if err != nil {
		return nil, err
	}

	const query = `
		UPDATE task_schedules
		SET title = $1, description = $2, recurrence = $3, timezone = $4,
		    active = $5, updated_at = $6
		WHERE id = $7
		RETURNING id, title, description, recurrence, timezone, active, generated_until, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query,
		s.Title, s.Description, recurrenceJSON, s.Timezone,
		s.Active, s.UpdatedAt, s.ID,
	)
	updated, err := scanSchedule(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *ScheduleRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM task_schedules WHERE id = $1`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *ScheduleRepository) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, recurrence, timezone, active, generated_until, created_at, updated_at
		FROM task_schedules ORDER BY id DESC
	`
	return r.listByQuery(ctx, query)
}

func (r *ScheduleRepository) ListActive(ctx context.Context) ([]scheduledomain.Schedule, error) {
	const query = `
		SELECT id, title, description, recurrence, timezone, active, generated_until, created_at, updated_at
		FROM task_schedules WHERE active = TRUE ORDER BY id DESC
	`
	return r.listByQuery(ctx, query)
}

func (r *ScheduleRepository) listByQuery(ctx context.Context, query string) ([]scheduledomain.Schedule, error) {
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []scheduledomain.Schedule

	for rows.Next() {
		s, err := scanSchedule(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *s)
	}
	return result, rows.Err()
}

func (r *ScheduleRepository) SpawnTasksForSchedule(
	ctx context.Context,
	scheduleID int64,
	tasks []taskdomain.Task,
	until taskdomain.Date,
) error {

	const insertTask = `
        INSERT INTO tasks (title, description, status, schedule_id, scheduled_date, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        ON CONFLICT (schedule_id, scheduled_date)
        WHERE schedule_id IS NOT NULL AND scheduled_date IS NOT NULL
        DO NOTHING
    `
	const updateHorizon = `
        UPDATE task_schedules SET generated_until = $1 WHERE id = $2
    `

	tx, err := r.pool.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	for _, task := range tasks {
		var scheduledDate *time.Time
		if task.ScheduledDate != nil {
			t := task.ScheduledDate.ToTime()
			scheduledDate = &t
		}

		if _, err := tx.Exec(ctx, insertTask,
			task.Title, task.Description, task.Status,
			task.ScheduleID, scheduledDate,
			task.CreatedAt, task.UpdatedAt,
		); err != nil {
			return err
		}
	}

	if _, err = tx.Exec(ctx, updateHorizon, until.ToTime(), scheduleID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type scheduleScanner interface {
	Scan(dest ...any) error
}

func scanSchedule(sc scheduleScanner) (*scheduledomain.Schedule, error) {
	var row scheduleRow

	if err := sc.Scan(
		&row.ID,
		&row.Title,
		&row.Description,
		&row.Recurrence,
		&row.Timezone,
		&row.Active,
		&row.GeneratedUntil,
		&row.CreatedAt,
		&row.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return row.toDomain()
}

func dateToNullable(d *taskdomain.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := d.ToTime()
	return &t
}
