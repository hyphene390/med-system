package scheduleusecase

import (
	"context"
	"fmt"
	"strings"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type ScheduleService struct {
	scheduleRepo ScheduleRepository
	taskRepo     TaskRepository
	calc         scheduledomain.RecurrenceCalculator
	now          func() time.Time
}

func NewScheduleService(scheduleRepo ScheduleRepository, taskRepo TaskRepository) *ScheduleService {
	return &ScheduleService{
		scheduleRepo: scheduleRepo,
		taskRepo:     taskRepo,
		calc:         scheduledomain.RecurrenceCalculator{},
		now:          func() time.Time { return time.Now().UTC() },
	}
}

func (s *ScheduleService) Create(ctx context.Context, input CreateScheduleInput) (*scheduledomain.Schedule, error) {
	if err := validateScheduleInput(input.Title, input.Timezone, input.Recurrence); err != nil {
		return nil, err
	}

	now := s.now()

	schedule := &scheduledomain.Schedule{
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Recurrence:  input.Recurrence,
		Timezone:    input.Timezone,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return s.scheduleRepo.Create(ctx, schedule)
}

func (s *ScheduleService) GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidScheduleInput)
	}

	return s.scheduleRepo.GetByID(ctx, id)
}

func (s *ScheduleService) Update(ctx context.Context, id int64, input UpdateScheduleInput) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidScheduleInput)
	}

	existing, err := s.scheduleRepo.GetByID(ctx, id)

	if err != nil {
		return nil, err
	}

	if err := validateScheduleInput(input.Title, input.Timezone, input.Recurrence); err != nil {
		return nil, err
	}

	now := s.now()

	updated := &scheduledomain.Schedule{
		ID:          existing.ID,
		CreatedAt:   existing.CreatedAt,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Recurrence:  input.Recurrence,
		Timezone:    input.Timezone,
		Active:      input.Active,
		UpdatedAt:   now,
	}

	return s.scheduleRepo.Update(ctx, updated)
}

func (s *ScheduleService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidScheduleInput)
	}

	return s.scheduleRepo.Delete(ctx, id)
}

func (s *ScheduleService) List(ctx context.Context) ([]scheduledomain.Schedule, error) {
	return s.scheduleRepo.List(ctx)
}

// SpawnTasks вызывается воркером раз в сутки.
//
// Для каждого активного расписания:
//  1. Определяем окно генерации: [from, horizon] в локальной зоне расписания.
//     from = GeneratedUntil+1 день (или today, если GeneratedUntil == nil).
//     horizon = today + HorizonDays.
//  2. Вычисляем даты вхождений через RecurrenceCalculator.
//  3. Для каждой даты идемпотентно создаём задачу (пропускаем, если уже есть).
//  4. Обновляем GeneratedUntil = horizon.
//
// Если GeneratedUntil уже >= horizon — расписание пропускается (всё сгенерировано).
func (s *ScheduleService) SpawnTasks(ctx context.Context, today time.Time) error {
	schedules, err := s.scheduleRepo.ListActive(ctx)

	if err != nil {
		return fmt.Errorf("list active schedules: %w", err)
	}

	for _, sched := range schedules {
		if err := s.spawnForSchedule(ctx, sched, today); err != nil {
			return fmt.Errorf("spawn for schedule %d: %w", sched.ID, err)
		}
	}
	return nil
}

func (s *ScheduleService) spawnForSchedule(ctx context.Context, sched scheduledomain.Schedule, today time.Time) error {
	loc := sched.Location()
	localToday := today.In(loc)
	localToday = time.Date(localToday.Year(), localToday.Month(), localToday.Day(), 0, 0, 0, 0, loc)
	horizon := localToday.AddDate(0, 0, HorizonDays)

	var from time.Time

	if sched.GeneratedUntil == nil {
		from = localToday
	} else {
		lastGenerated := sched.GeneratedUntil.ToTimeIn(loc)
		if !lastGenerated.Before(horizon) {
			return nil
		}
		from = lastGenerated.AddDate(0, 0, 1)
	}

	dates := s.calc.CalculateDates(sched.Recurrence, from, horizon)

	now := s.now()
	tasks := make([]taskdomain.Task, 0, len(dates))

	for _, d := range dates {
		d := d
		tasks = append(tasks, taskdomain.Task{
			Title:         sched.Title,
			Description:   sched.Description,
			Status:        taskdomain.StatusNew,
			ScheduleID:    &sched.ID,
			ScheduledDate: &d,
			CreatedAt:     now,
			UpdatedAt:     now,
		})
	}

	horizonDate := taskdomain.DateFromTime(horizon)

	return s.scheduleRepo.SpawnTasksForSchedule(ctx, sched.ID, tasks, horizonDate)
}

func validateScheduleInput(title, timezone string, r scheduledomain.Recurrence) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidScheduleInput)
	}

	if timezone != "" {
		if _, err := time.LoadLocation(timezone); err != nil {
			return fmt.Errorf("%w: invalid timezone %q: %s", ErrInvalidScheduleInput, timezone, err)
		}
	}

	if err := r.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidScheduleInput, err)
	}

	return nil
}
