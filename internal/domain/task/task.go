package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type RecurrenceType string

const (
	RecurrenceNone          RecurrenceType = "none"
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceParity        RecurrenceType = "parity"
)

type Parity string

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

type Recurrence struct {
	Type          RecurrenceType `json:"type"`
	IntervalDays  *int           `json:"interval_days,omitempty"`
	DayOfMonth    *int           `json:"day_of_month,omitempty"`
	Parity        *Parity        `json:"parity,omitempty"`
	SpecificDates []time.Time    `json:"specific_dates,omitempty"`
}

type Task struct {
	ID           int64      `json:"id"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Status       Status     `json:"status"`
	ScheduledAt  *time.Time `json:"scheduled_at,omitempty"`
	Recurrence   Recurrence `json:"recurrence"`
	IsTemplate   bool       `json:"is_template"`
	ParentTaskID *int64     `json:"parent_task_id,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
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
	case RecurrenceNone, RecurrenceDaily, RecurrenceMonthly, RecurrenceSpecificDates, RecurrenceParity:
		return true
	default:
		return false
	}
}

func (p Parity) Valid() bool {
	switch p {
	case ParityEven, ParityOdd:
		return true
	default:
		return false
	}
}
