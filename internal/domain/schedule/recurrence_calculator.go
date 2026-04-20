package schedule

import (
	"time"

	date "example.com/taskservice/internal/domain/task"
)

type RecurrenceCalculator struct{}

func (c RecurrenceCalculator) CalculateDates(r Recurrence, from, to time.Time) []date.Date {
	switch r.Type {
	case RecurrenceDaily:
		return c.calcDaily(r, from, to)
	case RecurrenceMonthly:
		return c.calcMonthly(r, from, to)
	case RecurrenceSpecificDates:
		return c.calcSpecific(r, from, to)
	case RecurrenceEvenDays:
		return c.calcEvenOdd(from, to, func(day int) bool { return day%2 == 0 })
	case RecurrenceOddDays:
		return c.calcEvenOdd(from, to, func(day int) bool { return day%2 != 0 })
	default:
		return nil
	}
}

func (c RecurrenceCalculator) calcDaily(r Recurrence, from, to time.Time) []date.Date {
	if r.StartDate.IsZero() || r.EveryNDays <= 0 {
		return nil
	}

	loc := from.Location()

	from = truncateToDay(from)
	to = truncateToDay(to)

	start := truncateToDay(r.StartDate.ToTime().In(loc))

	cursor := start

	// Защита от дат в прошлом
	for cursor.Before(from) {
		cursor = cursor.AddDate(0, 0, r.EveryNDays)
	}

	var dates []date.Date

	for !cursor.After(to) {
		dates = append(dates, date.DateFromTime(cursor))
		cursor = cursor.AddDate(0, 0, r.EveryNDays)
	}

	return dates
}

// Числа 29-30 в месяцах, где их нет, не учитываются
func (c RecurrenceCalculator) calcMonthly(r Recurrence, from, to time.Time) []date.Date {
	var dates []date.Date

	cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, from.Location())

	for !cursor.After(to) {

		candidate := time.Date(cursor.Year(), cursor.Month(), r.DayOfMonth, 0, 0, 0, 0, cursor.Location())

		if candidate.Month() == cursor.Month() && !candidate.Before(from) && !candidate.After(to) {
			dates = append(dates, date.DateFromTime(candidate))
		}

		cursor = cursor.AddDate(0, 1, 0)
	}
	return dates
}

func (c RecurrenceCalculator) calcSpecific(r Recurrence, from, to time.Time) []date.Date {
	var dates []date.Date

	for _, d := range r.Dates {
		t := truncateToDay(d.ToTime())
		if !t.Before(from) && !t.After(to) {
			dates = append(dates, d)
		}
	}
	return dates
}

func (c RecurrenceCalculator) calcEvenOdd(from, to time.Time, predicate func(int) bool) []date.Date {
	var dates []date.Date

	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		if predicate(cursor.Day()) {
			dates = append(dates, date.DateFromTime(cursor))
		}
	}

	return dates
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
