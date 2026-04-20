package handlers

import (
	"fmt"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
	scheduledto "example.com/taskservice/internal/transport/http/handlers/dto/schedule"
	scheduleusecase "example.com/taskservice/internal/usecase/schedule"
)

// CREATE (POST)
func MapCreateScheduleRequestToInput(req scheduledto.CreateScheduleRequest) (scheduleusecase.CreateScheduleInput, error) {
	rec, err := MapRecurrenceDTOToDomain(req.Recurrence)

	if err != nil {
		return scheduleusecase.CreateScheduleInput{}, err
	}

	return scheduleusecase.CreateScheduleInput{
		Title:       req.Title,
		Description: req.Description,
		Recurrence:  rec,
		Timezone:    req.Timezone,
	}, nil
}

// UPDATE (PUT)
func MapUpdateScheduleRequestToInput(req scheduledto.UpdateScheduleRequest) (scheduleusecase.UpdateScheduleInput, error) {
	rec, err := MapRecurrenceDTOToDomain(req.Recurrence)

	if err != nil {
		return scheduleusecase.UpdateScheduleInput{}, err
	}

	return scheduleusecase.UpdateScheduleInput{
		Title:       req.Title,
		Description: req.Description,
		Recurrence:  rec,
		Timezone:    req.Timezone,
		Active:      req.Active,
	}, nil
}

func MapRecurrenceDTOToDomain(d scheduledto.RecurrenceDTO) (scheduledomain.Recurrence, error) {
	var r scheduledomain.Recurrence

	r.Type = scheduledomain.RecurrenceType(d.Type)
	r.EveryNDays = d.EveryNDays
	r.DayOfMonth = d.DayOfMonth

	if d.StartDate != "" {
		parsed, err := time.Parse("2006-01-02", d.StartDate)
		if err != nil {
			return scheduledomain.Recurrence{}, fmt.Errorf("invalid start_date: %w", err)
		}
		v := taskdomain.DateFromTime(parsed)
		r.StartDate = v
	}

	for _, ds := range d.Dates {
		parsed, err := time.Parse("2006-01-02", ds)
		if err != nil {
			return scheduledomain.Recurrence{}, fmt.Errorf("invalid date %q: %w", ds, err)
		}
		r.Dates = append(r.Dates, taskdomain.DateFromTime(parsed))
	}

	return r, nil
}

func MapScheduleToDTO(s *scheduledomain.Schedule) scheduledto.ScheduleDTO {
	rec := scheduledto.RecurrenceDTO{
		Type:       string(s.Recurrence.Type),
		EveryNDays: s.Recurrence.EveryNDays,
		DayOfMonth: s.Recurrence.DayOfMonth,
		Dates:      make([]string, 0, len(s.Recurrence.Dates)),
	}

	if !s.Recurrence.StartDate.IsZero() {
		rec.StartDate = s.Recurrence.StartDate.ToTime().Format("2006-01-02")
	}

	for _, d := range s.Recurrence.Dates {
		rec.Dates = append(rec.Dates, d.ToTime().Format("2006-01-02"))
	}

	dto := scheduledto.ScheduleDTO{
		ID:          s.ID,
		Title:       s.Title,
		Description: s.Description,
		Recurrence:  rec,
		Timezone:    s.Timezone,
		Active:      s.Active,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}

	if s.GeneratedUntil != nil {
		gs := s.GeneratedUntil.String()
		dto.GeneratedUntil = &gs
	}

	return dto
}
