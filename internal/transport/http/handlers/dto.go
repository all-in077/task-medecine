package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

// ─── Request DTOs ───────────────────────────────────────────

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type recurrenceDTO struct {
	Type      taskdomain.RecurrenceType `json:"type"`
	Interval  *int                      `json:"interval,omitempty"`
	MonthDays []int                     `json:"month_days,omitempty"`
	Dates     []time.Time               `json:"dates,omitempty"`
	EvenOdd   *taskdomain.EvenOdd       `json:"even_odd,omitempty"`
	StartsAt  time.Time                 `json:"starts_at"`
}

type updateOccurrenceDTO struct {
	Status taskdomain.Status `json:"status"`
	Note   string            `json:"note"`
}

// ─── Response DTOs ──────────────────────────────────────────

type taskResponseDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type occurrenceResponseDTO struct {
	ID            int64             `json:"id"`
	TaskID        int64             `json:"task_id"`
	ScheduledDate time.Time         `json:"scheduled_date"`
	Status        taskdomain.Status `json:"status"`
	Note          string            `json:"note"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

// ─── Converters ─────────────────────────────────────────────

func newTaskResponseDTO(task *taskdomain.Task) taskResponseDTO {
	dto := taskResponseDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}

	if task.Recurrence != nil {
		dto.Recurrence = newRecurrenceDTO(task.Recurrence)
	}

	return dto
}

func newRecurrenceDTO(r *taskdomain.Recurrence) *recurrenceDTO {
	return &recurrenceDTO{
		Type:      r.Type,
		Interval:  r.Interval,
		MonthDays: r.MonthDays,
		Dates:     r.Dates,
		EvenOdd:   r.EvenOdd,
		StartsAt:  r.StartsAt,
	}
}

func newOccurrenceResponseDTO(o *taskdomain.Occurrence) occurrenceResponseDTO {
	return occurrenceResponseDTO{
		ID:            o.ID,
		TaskID:        o.TaskID,
		ScheduledDate: o.ScheduledDate,
		Status:        o.Status,
		Note:          o.Note,
		CreatedAt:     o.CreatedAt,
		UpdatedAt:     o.UpdatedAt,
	}
}

func recurrenceDTOToInput(dto *recurrenceDTO) *taskusecase.RecurrenceInput {
	if dto == nil {
		return nil
	}

	return &taskusecase.RecurrenceInput{
		Type:      dto.Type,
		Interval:  dto.Interval,
		MonthDays: dto.MonthDays,
		Dates:     dto.Dates,
		EvenOdd:   dto.EvenOdd,
		StartsAt:  dto.StartsAt,
	}
}
