package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (title, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, title, description, status, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4
		WHERE id = $5
		RETURNING id, title, description, status, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// CreateRecurrence сохраняет настройки периодичности для задачи.
func (r *Repository) CreateRecurrence(ctx context.Context, rec *taskdomain.Recurrence) (*taskdomain.Recurrence, error) {
	const query = `
		INSERT INTO recurrence_settings (task_id, type, interval, month_days, dates, even_odd, starts_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, task_id, type, interval, month_days, dates, even_odd, starts_at
	`

	row := r.pool.QueryRow(ctx, query,
		rec.TaskID,
		rec.Type,
		rec.Interval,
		rec.MonthDays,
		rec.Dates,
		rec.EvenOdd,
		rec.StartsAt,
	)

	return scanRecurrence(row)
}

// CreateOccurrences сохраняет пачку вхождений задачи.
// ON CONFLICT DO NOTHING защищает от дублей при повторном запуске воркера.
func (r *Repository) CreateOccurrences(ctx context.Context, occurrences []taskdomain.Occurrence) error {
	for _, o := range occurrences {
		const query = `
			INSERT INTO task_occurrences (task_id, scheduled_date, status, note, created_at, updated_at)
			VALUES ($1, $2, $3, $4, NOW(), NOW())
			ON CONFLICT DO NOTHING
		`

		_, err := r.pool.Exec(ctx, query, o.TaskID, o.ScheduledDate, o.Status, o.Note)
		if err != nil {
			return err
		}
	}

	return nil
}

// ListOccurrences возвращает все вхождения задач в диапазоне дат [from, to],
// отсортированные по дате и task_id.
func (r *Repository) ListOccurrences(ctx context.Context, from, to time.Time) ([]taskdomain.Occurrence, error) {
	const query = `
		SELECT id, task_id, scheduled_date, status, note, created_at, updated_at
		FROM task_occurrences
		WHERE scheduled_date >= $1 AND scheduled_date <= $2
		ORDER BY scheduled_date ASC, task_id ASC
	`

	rows, err := r.pool.Query(ctx, query, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	occurrences := make([]taskdomain.Occurrence, 0)
	for rows.Next() {
		o, err := scanOccurrence(rows)
		if err != nil {
			return nil, err
		}
		occurrences = append(occurrences, *o)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return occurrences, nil
}

// GetLastOccurrenceDate возвращает максимальную дату вхождения для задачи.
// Используется воркером чтобы понять до какой даты уже сгенерированы вхождения.
func (r *Repository) GetLastOccurrenceDate(ctx context.Context, taskID int64) (*time.Time, error) {
	const query = `
		SELECT MAX(scheduled_date)
		FROM task_occurrences
		WHERE task_id = $1
	`

	var date *time.Time
	err := r.pool.QueryRow(ctx, query, taskID).Scan(&date)
	if err != nil {
		return nil, err
	}

	return date, nil
}

// UpdateOccurrence обновляет статус и заметку конкретного вхождения.
func (r *Repository) UpdateOccurrence(ctx context.Context, o *taskdomain.Occurrence) (*taskdomain.Occurrence, error) {
	const query = `
		UPDATE task_occurrences
		SET status = $1,
			note = $2,
			updated_at = $3
		WHERE id = $4
		RETURNING id, task_id, scheduled_date, status, note, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, o.Status, o.Note, o.UpdatedAt, o.ID)
	updated, err := scanOccurrence(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	return updated, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	return &task, nil
}

// scanRecurrence читает строку recurrence_settings из БД.
func scanRecurrence(scanner taskScanner) (*taskdomain.Recurrence, error) {
	var (
		rec     taskdomain.Recurrence
		recType string
		evenOdd *string
	)

	if err := scanner.Scan(
		&rec.ID,
		&rec.TaskID,
		&recType,
		&rec.Interval,
		&rec.MonthDays,
		&rec.Dates,
		&evenOdd,
		&rec.StartsAt,
	); err != nil {
		return nil, err
	}

	rec.Type = taskdomain.RecurrenceType(recType)
	if evenOdd != nil {
		e := taskdomain.EvenOdd(*evenOdd)
		rec.EvenOdd = &e
	}

	return &rec, nil
}

// scanOccurrence читает строку task_occurrences из БД.
func scanOccurrence(scanner taskScanner) (*taskdomain.Occurrence, error) {
	var o taskdomain.Occurrence

	if err := scanner.Scan(
		&o.ID,
		&o.TaskID,
		&o.ScheduledDate,
		&o.Status,
		&o.Note,
		&o.CreatedAt,
		&o.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return &o, nil
}
