package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const (
	// occurrenceHorizonDays - горизонт генерации вхождений вперёд (90 дней).
	occurrenceHorizonDays = 90
	// refillThresholdDays - если до конца сгенерированных дат осталось меньше 30 дней,
	// воркер догенерирует вхождения до горизонта.
	refillThresholdDays = 30
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

// Create создаёт задачу. Если передан recurrence — сохраняет настройки
// периодичности и генерирует вхождения на 90 дней вперёд.
func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	if normalized.Recurrence != nil {
		rec := &taskdomain.Recurrence{
			TaskID:    created.ID,
			Type:      normalized.Recurrence.Type,
			Interval:  normalized.Recurrence.Interval,
			MonthDays: normalized.Recurrence.MonthDays,
			Dates:     normalized.Recurrence.Dates,
			EvenOdd:   normalized.Recurrence.EvenOdd,
			StartsAt:  normalized.Recurrence.StartsAt,
		}

		savedRec, err := s.repo.CreateRecurrence(ctx, rec)
		if err != nil {
			return nil, err
		}

		horizon := now.AddDate(0, 0, occurrenceHorizonDays)
		occurrences := generateOccurrences(created.ID, savedRec, now, horizon)

		if len(occurrences) > 0 {
			if err := s.repo.CreateOccurrences(ctx, occurrences); err != nil {
				return nil, err
			}
		}

		created.Recurrence = savedRec
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

// Schedule возвращает вхождения задач за указанный период.
// Если from не задан - используется текущий день.
// Если to не задан - используется from + 7 дней.
func (s *Service) Schedule(ctx context.Context, from, to time.Time) ([]taskdomain.Occurrence, error) {
	if from.IsZero() {
		from = s.now()
	}
	if to.IsZero() {
		to = from.AddDate(0, 0, 7)
	}
	if to.Before(from) {
		return nil, fmt.Errorf("%w: 'to' must be after 'from'", ErrInvalidInput)
	}

	return s.repo.ListOccurrences(ctx, from, to)
}

// UpdateOccurrence обновляет статус и заметку конкретного вхождения задачи.
func (s *Service) UpdateOccurrence(ctx context.Context, id int64, input UpdateOccurrenceInput) (*taskdomain.Occurrence, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return nil, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	o := &taskdomain.Occurrence{
		ID:        id,
		Status:    input.Status,
		Note:      strings.TrimSpace(input.Note),
		UpdatedAt: s.now(),
	}

	return s.repo.UpdateOccurrence(ctx, o)
}

// ExtendOccurrences вызывается фоновым воркером раз в день.
// Для каждой периодической задачи проверяет горизонт сгенерированных вхождений
// и догенерирует если осталось меньше refillThresholdDays дней.
func (s *Service) ExtendOccurrences(ctx context.Context) error {
	tasks, err := s.repo.List(ctx)
	if err != nil {
		return err
	}

	now := s.now()
	horizon := now.AddDate(0, 0, occurrenceHorizonDays)
	threshold := now.AddDate(0, 0, refillThresholdDays)

	for _, t := range tasks {
		if t.Recurrence == nil {
			continue
		}

		lastDate, err := s.repo.GetLastOccurrenceDate(ctx, t.ID)
		if err != nil {
			return err
		}

		if lastDate == nil || lastDate.Before(threshold) {
			from := now
			if lastDate != nil {
				from = lastDate.AddDate(0, 0, 1)
			}

			occurrences := generateOccurrences(t.ID, t.Recurrence, from, horizon)
			if len(occurrences) > 0 {
				if err := s.repo.CreateOccurrences(ctx, occurrences); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// generateOccurrences вычисляет даты вхождений задачи в диапазоне [from, to]
// на основе настроек периодичности.
func generateOccurrences(taskID int64, rec *taskdomain.Recurrence, from, to time.Time) []taskdomain.Occurrence {
	var occurrences []taskdomain.Occurrence

	switch rec.Type {

	case taskdomain.RecurrenceDaily:
		// шаг по умолчанию — каждый день
		interval := 1
		if rec.Interval != nil && *rec.Interval > 0 {
			interval = *rec.Interval
		}
		current := rec.StartsAt
		for !current.After(to) {
			if !current.Before(from) {
				occurrences = append(occurrences, newOccurrence(taskID, current))
			}
			current = current.AddDate(0, 0, interval)
		}

	case taskdomain.RecurrenceMonthly:
		// перебираем месяцы в диапазоне и создаём вхождения на указанные числа
		current := from
		for !current.After(to) {
			for _, day := range rec.MonthDays {
				date := time.Date(current.Year(), current.Month(), day, 0, 0, 0, 0, time.UTC)
				// проверяем что дата не съехала (например 31 февраля → март)
				if !date.Before(from) && !date.After(to) && date.Day() == day {
					occurrences = append(occurrences, newOccurrence(taskID, date))
				}
			}
			current = current.AddDate(0, 1, 0)
		}

	case taskdomain.RecurrenceSpecificDates:
		// берём только те даты которые попадают в диапазон
		for _, date := range rec.Dates {
			if !date.Before(from) && !date.After(to) {
				occurrences = append(occurrences, newOccurrence(taskID, date))
			}
		}

	case taskdomain.RecurrenceEvenOdd:
		// перебираем каждый день диапазона и фильтруем по чётности числа месяца
		current := from
		for !current.After(to) {
			day := current.Day()
			isEven := day%2 == 0
			if (rec.EvenOdd != nil && *rec.EvenOdd == taskdomain.Even && isEven) ||
				(rec.EvenOdd != nil && *rec.EvenOdd == taskdomain.Odd && !isEven) {
				occurrences = append(occurrences, newOccurrence(taskID, current))
			}
			current = current.AddDate(0, 0, 1)
		}
	}

	return occurrences
}

func newOccurrence(taskID int64, date time.Time) taskdomain.Occurrence {
	return taskdomain.Occurrence{
		TaskID:        taskID,
		ScheduledDate: date,
		Status:        taskdomain.StatusNew,
	}
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		if err := validateRecurrenceInput(input.Recurrence); err != nil {
			return CreateInput{}, err
		}
	}

	return input, nil
}

// validateRecurrenceInput проверяет корректность настроек периодичности
// в зависимости от типа повторения.
func validateRecurrenceInput(r *RecurrenceInput) error {
	if !r.Type.Valid() {
		return fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	if r.StartsAt.IsZero() {
		return fmt.Errorf("%w: recurrence starts_at is required", ErrInvalidInput)
	}

	switch r.Type {
	case taskdomain.RecurrenceDaily:
		if r.Interval != nil && *r.Interval <= 0 {
			return fmt.Errorf("%w: interval must be positive", ErrInvalidInput)
		}

	case taskdomain.RecurrenceMonthly:
		if len(r.MonthDays) == 0 {
			return fmt.Errorf("%w: month_days is required for monthly recurrence", ErrInvalidInput)
		}
		for _, d := range r.MonthDays {
			if d < 1 || d > 30 {
				return fmt.Errorf("%w: month_days must be between 1 and 30", ErrInvalidInput)
			}
		}

	case taskdomain.RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("%w: dates is required for specific_dates recurrence", ErrInvalidInput)
		}

	case taskdomain.RecurrenceEvenOdd:
		if r.EvenOdd == nil {
			return fmt.Errorf("%w: even_odd is required for even_odd recurrence", ErrInvalidInput)
		}
		if !r.EvenOdd.Valid() {
			return fmt.Errorf("%w: even_odd must be 'even' or 'odd'", ErrInvalidInput)
		}
	}

	return nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
