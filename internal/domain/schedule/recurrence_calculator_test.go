package schedule_test

import (
	"testing"
	"time"

	schedule "example.com/taskservice/internal/domain/schedule"
	task "example.com/taskservice/internal/domain/task"
)

func d(year int, month time.Month, day int) task.Date {
	return task.Date{Year: year, Month: month, Day: day}
}

func loc(name string) *time.Location {
	l, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return l
}

func tAt(year int, month time.Month, day int, l *time.Location) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, l)
}

var calc = schedule.RecurrenceCalculator{}

func TestCalculateDates_Daily_BasicStep(t *testing.T) {
	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 3,
		StartDate:  d(2025, 1, 1),
	}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 1, 10, utc))
	want := []task.Date{
		d(2025, 1, 1),
		d(2025, 1, 4),
		d(2025, 1, 7),
		d(2025, 1, 10),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_Daily_FromAfterStart(t *testing.T) {

	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 3,
		StartDate:  d(2025, 1, 1),
	}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 5, utc), tAt(2025, 1, 15, utc))
	want := []task.Date{
		d(2025, 1, 7),
		d(2025, 1, 10),
		d(2025, 1, 13),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_Daily_FromBeforeStart(t *testing.T) {

	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 2,
		StartDate:  d(2025, 1, 5),
	}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 1, 9, utc))
	want := []task.Date{
		d(2025, 1, 5),
		d(2025, 1, 7),
		d(2025, 1, 9),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_Daily_EmptyRange(t *testing.T) {

	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 1,
		StartDate:  d(2025, 1, 1),
	}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 10, utc), tAt(2025, 1, 5, utc))
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

func TestCalculateDates_Daily_Timezone(t *testing.T) {

	novosibirsk := loc("Asia/Novosibirsk")
	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 2,
		StartDate:  d(2025, 1, 1),
	}
	got := calc.CalculateDates(r,
		tAt(2025, 1, 1, novosibirsk),
		tAt(2025, 1, 5, novosibirsk),
	)
	want := []task.Date{
		d(2025, 1, 1),
		d(2025, 1, 3),
		d(2025, 1, 5),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_Monthly_Day30_SkipsFebruary(t *testing.T) {

	r := schedule.Recurrence{Type: schedule.RecurrenceMonthly, DayOfMonth: 30}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 4, 30, utc))
	want := []task.Date{
		d(2025, 1, 30),
		// февраль пропущен
		d(2025, 3, 30),
		d(2025, 4, 30),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_SpecificDates_Basic(t *testing.T) {
	r := schedule.Recurrence{
		Type: schedule.RecurrenceSpecificDates,
		Dates: []task.Date{
			d(2025, 3, 8),
			d(2025, 5, 9),
			d(2025, 12, 31),
		},
	}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 6, 1, utc))
	want := []task.Date{
		d(2025, 3, 8),
		d(2025, 5, 9),
	}
	assertDates(t, got, want)
}

// --- even/odd ---

func TestCalculateDates_EvenDays(t *testing.T) {
	r := schedule.Recurrence{Type: schedule.RecurrenceEvenDays}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 1, 6, utc))
	want := []task.Date{
		d(2025, 1, 2),
		d(2025, 1, 4),
		d(2025, 1, 6),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_OddDays(t *testing.T) {
	r := schedule.Recurrence{Type: schedule.RecurrenceOddDays}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 1, 6, utc))
	want := []task.Date{
		d(2025, 1, 1),
		d(2025, 1, 3),
		d(2025, 1, 5),
	}
	assertDates(t, got, want)
}

func TestCalculateDates_UnknownType_ReturnsNil(t *testing.T) {
	r := schedule.Recurrence{Type: "weekly"}
	utc := time.UTC
	got := calc.CalculateDates(r, tAt(2025, 1, 1, utc), tAt(2025, 1, 31, utc))
	if got != nil {
		t.Errorf("expected nil for unknown type, got %v", got)
	}
}

// --- helpers ---

func assertDates(t *testing.T, got, want []task.Date) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len mismatch: got %d %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestCalculateDates_Monthly_EndOfMonthEdge(t *testing.T) {

	r := schedule.Recurrence{
		Type:       schedule.RecurrenceMonthly,
		DayOfMonth: 31,
	}

	utc := time.UTC
	got := calc.CalculateDates(
		r,
		tAt(2025, 1, 1, utc),
		tAt(2025, 4, 30, utc),
	)

	want := []task.Date{
		d(2025, 1, 31),
		d(2025, 3, 31),
	}

	assertDates(t, got, want)
}

func TestCalculateDates_Monthly_FromAfterTargetDay(t *testing.T) {

	r := schedule.Recurrence{
		Type:       schedule.RecurrenceMonthly,
		DayOfMonth: 15,
	}

	utc := time.UTC
	got := calc.CalculateDates(
		r,
		tAt(2025, 1, 16, utc),
		tAt(2025, 3, 31, utc),
	)

	want := []task.Date{
		d(2025, 2, 15),
		d(2025, 3, 15),
	}

	assertDates(t, got, want)
}

func TestCalculateDates_SpecificDates_EmptyList(t *testing.T) {
	r := schedule.Recurrence{
		Type:  schedule.RecurrenceSpecificDates,
		Dates: []task.Date{},
	}

	utc := time.UTC
	got := calc.CalculateDates(
		r,
		tAt(2025, 1, 1, utc),
		tAt(2025, 12, 31, utc),
	)

	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

func TestCalculateDates_EvenOdd_MonthBoundary(t *testing.T) {
	r := schedule.Recurrence{Type: schedule.RecurrenceOddDays}

	utc := time.UTC
	got := calc.CalculateDates(
		r,
		tAt(2025, 1, 30, utc),
		tAt(2025, 2, 2, utc),
	)

	want := []task.Date{
		d(2025, 1, 31),
		d(2025, 2, 1),
	}

	assertDates(t, got, want)
}

func TestRecurrence_Validate_InvalidDaily(t *testing.T) {
	r := schedule.Recurrence{
		Type:       schedule.RecurrenceDaily,
		EveryNDays: 0,
		StartDate:  task.Date{Year: 2025, Month: 1, Day: 1},
	}

	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestRecurrence_Validate_UnknownType(t *testing.T) {
	r := schedule.Recurrence{Type: "weekly"}

	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func TestSchedule_Location_Empty(t *testing.T) {
	s := &schedule.Schedule{}
	if got := s.Location(); got != time.UTC {
		t.Fatal("expected UTC")
	}
}

func TestSchedule_Location_Invalid(t *testing.T) {
	s := &schedule.Schedule{Timezone: "not-a-zone"}
	if got := s.Location(); got != time.UTC {
		t.Fatal("expected UTC")
	}
}
