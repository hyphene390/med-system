package scheduleusecase

import (
	"context"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

// На сколько дней вперед генерируем задачи
const HorizonDays = 60

type ScheduleRepository interface {
	Create(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, s *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	ListActive(ctx context.Context) ([]scheduledomain.Schedule, error)
	SpawnTasksForSchedule(ctx context.Context, scheduleID int64, tasks []taskdomain.Task, until taskdomain.Date) error
}

type TaskRepository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type ScheduleUsecase interface {
	Create(ctx context.Context, input CreateScheduleInput) (*scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, id int64, input UpdateScheduleInput) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	SpawnTasks(ctx context.Context, today time.Time) error
}

type CreateScheduleInput struct {
	Title       string
	Description string
	Recurrence  scheduledomain.Recurrence
	Timezone    string
}

type UpdateScheduleInput struct {
	Title       string
	Description string
	Recurrence  scheduledomain.Recurrence
	Timezone    string
	Active      bool
}
