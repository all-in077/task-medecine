package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	CreateRecurrence(ctx context.Context, r *taskdomain.Recurrence) (*taskdomain.Recurrence, error)
	CreateOccurrences(ctx context.Context, occurrences []taskdomain.Occurrence) error
	ListOccurrences(ctx context.Context, from, to time.Time) ([]taskdomain.Occurrence, error)
	GetLastOccurrenceDate(ctx context.Context, taskID int64) (*time.Time, error)
	UpdateOccurrence(ctx context.Context, o *taskdomain.Occurrence) (*taskdomain.Occurrence, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)

	Schedule(ctx context.Context, from, to time.Time) ([]taskdomain.Occurrence, error)
	UpdateOccurrence(ctx context.Context, id int64, input UpdateOccurrenceInput) (*taskdomain.Occurrence, error)
	ExtendOccurrences(ctx context.Context) error
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	Recurrence  *RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
}

type RecurrenceInput struct {
	Type      taskdomain.RecurrenceType
	Interval  *int
	MonthDays []int
	Dates     []time.Time
	EvenOdd   *taskdomain.EvenOdd
	StartsAt  time.Time
}

type UpdateOccurrenceInput struct {
	Status taskdomain.Status
	Note   string
}
