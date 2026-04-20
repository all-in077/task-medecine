package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// RecurrenceType определяет тип периодичности задачи.
type RecurrenceType string

const (
	RecurrenceDaily         RecurrenceType = "daily"          // каждые N дней
	RecurrenceMonthly       RecurrenceType = "monthly"        // конкретные числа месяца
	RecurrenceSpecificDates RecurrenceType = "specific_dates" // конкретные даты
	RecurrenceEvenOdd       RecurrenceType = "even_odd"       // чётные или нечётные дни
)

type EvenOdd string

const (
	Even EvenOdd = "even"
	Odd  EvenOdd = "odd"
)

type Task struct {
	ID          int64       `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Status      Status      `json:"status"`
	Recurrence  *Recurrence `json:"recurrence,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// Recurrence хранит настройки периодичности задачи.
// Заполняется только одна из групп полей в зависимости от Type.
type Recurrence struct {
	ID        int64          `json:"id"`
	TaskID    int64          `json:"task_id"`
	Type      RecurrenceType `json:"type"`
	Interval  *int           `json:"interval,omitempty"`   // для daily: шаг в днях
	MonthDays []int          `json:"month_days,omitempty"` // для monthly: числа месяца от 1 до 30
	Dates     []time.Time    `json:"dates,omitempty"`      // для specific_dates: список дат
	EvenOdd   *EvenOdd       `json:"even_odd,omitempty"`   // для even_odd: "even" или "odd"
	StartsAt  time.Time      `json:"starts_at"`            // дата начала генерации вхождений
}

// Occurrence представляет конкретное вхождение периодической задачи.
// Каждое вхождение имеет свой статус и заметку.
type Occurrence struct {
	ID            int64     `json:"id"`
	TaskID        int64     `json:"task_id"`
	ScheduledDate time.Time `json:"scheduled_date"`
	Status        Status    `json:"status"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (r RecurrenceType) Valid() bool {
	switch r {
	case RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceEvenOdd:
		return true
	default:
		return false
	}
}

func (e EvenOdd) Valid() bool {
	switch e {
	case Even, Odd:
		return true
	default:
		return false
	}
}
