package worker

import (
	"context"
	"log/slog"
	"time"

	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

type ScheduleWorker struct {
	usecase scheduleusecase.ScheduleUsecase
	logger  *slog.Logger
	runAt   time.Duration
}

func NewScheduleWorker(usecase scheduleusecase.ScheduleUsecase, logger *slog.Logger) *ScheduleWorker {
	return &ScheduleWorker{
		usecase: usecase,
		logger:  logger,
		runAt:   5 * time.Minute, // 00:05 UTC
	}
}

func (w *ScheduleWorker) Run(ctx context.Context) {
	w.logger.Info("schedule worker started")
	w.spawn(ctx)

	for {
		next := w.nextRunTime(time.Now().UTC())
		w.logger.Info("schedule worker: next run", "at", next.Format(time.RFC3339))

		select {
		case <-ctx.Done():
			w.logger.Info("schedule worker stopped")
			return
		case <-time.After(time.Until(next)):
			w.spawn(ctx)
		}
	}
}

func (w *ScheduleWorker) spawn(ctx context.Context) {
	today := time.Now().UTC()
	w.logger.Info("schedule worker: spawning", "today_utc", today.Format("2006-01-02"))

	if err := w.usecase.SpawnTasks(ctx, today); err != nil {
		w.logger.Error("schedule worker: spawn failed", "error", err)
		return
	}

	w.logger.Info("schedule worker: spawn done")
}

func (w *ScheduleWorker) nextRunTime(now time.Time) time.Time {
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	candidate := midnight.Add(w.runAt)
	if candidate.After(now) {
		return candidate
	}
	return candidate.Add(24 * time.Hour)
}
