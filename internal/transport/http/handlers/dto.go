package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	IntervalDays  *int                      `json:"interval_days,omitempty"`
	DayOfMonth    *int                      `json:"day_of_month,omitempty"`
	Parity        *taskdomain.Parity        `json:"parity,omitempty"`
	SpecificDates []time.Time               `json:"specific_dates,omitempty"`
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	ScheduledAt  *time.Time        `json:"scheduled_at,omitempty"`
	Recurrence   recurrenceDTO     `json:"recurrence"`
	IsTemplate   bool              `json:"is_template"`
	ParentTaskID *int64            `json:"parent_task_id,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		ScheduledAt: task.ScheduledAt,
		Recurrence: recurrenceDTO{
			Type:          task.Recurrence.Type,
			IntervalDays:  task.Recurrence.IntervalDays,
			DayOfMonth:    task.Recurrence.DayOfMonth,
			Parity:        task.Recurrence.Parity,
			SpecificDates: task.Recurrence.SpecificDates,
		},
		IsTemplate:   task.IsTemplate,
		ParentTaskID: task.ParentTaskID,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}
