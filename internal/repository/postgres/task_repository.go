package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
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
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const query = `
		INSERT INTO tasks (
			title,
			description,
			status,
			scheduled_at,
			recurrence_type,
			interval_days,
			day_of_month,
			parity,
			is_template,
			parent_task_id,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING
			id,
			title,
			description,
			status,
			scheduled_at,
			recurrence_type,
			interval_days,
			day_of_month,
			parity,
			is_template,
			parent_task_id,
			created_at,
			updated_at
	`

	row := tx.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledAt,
		task.Recurrence.Type,
		task.Recurrence.IntervalDays,
		task.Recurrence.DayOfMonth,
		task.Recurrence.Parity,
		task.IsTemplate,
		task.ParentTaskID,
		task.CreatedAt,
		task.UpdatedAt,
	)

	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	if err := r.replaceSpecificDates(ctx, tx, created.ID, task.Recurrence.SpecificDates); err != nil {
		return nil, err
	}
	created.Recurrence.SpecificDates = cloneTimes(task.Recurrence.SpecificDates)

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT
			id,
			title,
			description,
			status,
			scheduled_at,
			recurrence_type,
			interval_days,
			day_of_month,
			parity,
			is_template,
			parent_task_id,
			created_at,
			updated_at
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

	found.Recurrence.SpecificDates, err = r.loadSpecificDates(ctx, found.ID)
	if err != nil {
		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			scheduled_at = $4,
			recurrence_type = $5,
			interval_days = $6,
			day_of_month = $7,
			parity = $8,
			is_template = $9,
			parent_task_id = $10,
			updated_at = $11
		WHERE id = $12
		RETURNING
			id,
			title,
			description,
			status,
			scheduled_at,
			recurrence_type,
			interval_days,
			day_of_month,
			parity,
			is_template,
			parent_task_id,
			created_at,
			updated_at
	`

	row := tx.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.ScheduledAt,
		task.Recurrence.Type,
		task.Recurrence.IntervalDays,
		task.Recurrence.DayOfMonth,
		task.Recurrence.Parity,
		task.IsTemplate,
		task.ParentTaskID,
		task.UpdatedAt,
		task.ID,
	)

	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}

	if err := r.replaceSpecificDates(ctx, tx, updated.ID, task.Recurrence.SpecificDates); err != nil {
		return nil, err
	}
	updated.Recurrence.SpecificDates = cloneTimes(task.Recurrence.SpecificDates)

	if err := tx.Commit(ctx); err != nil {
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
		SELECT
			id,
			title,
			description,
			status,
			scheduled_at,
			recurrence_type,
			interval_days,
			day_of_month,
			parity,
			is_template,
			parent_task_id,
			created_at,
			updated_at
		FROM tasks
		WHERE is_template = FALSE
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

		task.Recurrence.SpecificDates, err = r.loadSpecificDates(ctx, task.ID)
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

func (r *Repository) loadSpecificDates(ctx context.Context, taskID int64) ([]time.Time, error) {
	const query = `
		SELECT scheduled_at
		FROM task_specific_dates
		WHERE task_id = $1
		ORDER BY scheduled_at ASC
	`

	rows, err := r.pool.Query(ctx, query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dates := make([]time.Time, 0)
	for rows.Next() {
		var value time.Time
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		dates = append(dates, value.UTC())
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dates, nil
}

func (r *Repository) replaceSpecificDates(ctx context.Context, tx pgx.Tx, taskID int64, dates []time.Time) error {
	const deleteQuery = `DELETE FROM task_specific_dates WHERE task_id = $1`
	if _, err := tx.Exec(ctx, deleteQuery, taskID); err != nil {
		return err
	}

	if len(dates) == 0 {
		return nil
	}

	const insertQuery = `
		INSERT INTO task_specific_dates (task_id, scheduled_at)
		VALUES ($1, $2)
	`

	for _, date := range dates {
		if _, err := tx.Exec(ctx, insertQuery, taskID, date.UTC()); err != nil {
			return err
		}
	}

	return nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task           taskdomain.Task
		status         string
		scheduledAt    pgtype.Timestamptz
		recurrenceType string
		intervalDays   pgtype.Int4
		dayOfMonth     pgtype.Int4
		parity         pgtype.Text
		parentTaskID   pgtype.Int8
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&scheduledAt,
		&recurrenceType,
		&intervalDays,
		&dayOfMonth,
		&parity,
		&task.IsTemplate,
		&parentTaskID,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.Recurrence.Type = taskdomain.RecurrenceType(recurrenceType)

	if scheduledAt.Valid {
		value := scheduledAt.Time.UTC()
		task.ScheduledAt = &value
	}

	if intervalDays.Valid {
		value := int(intervalDays.Int32)
		task.Recurrence.IntervalDays = &value
	}

	if dayOfMonth.Valid {
		value := int(dayOfMonth.Int32)
		task.Recurrence.DayOfMonth = &value
	}

	if parity.Valid {
		value := taskdomain.Parity(parity.String)
		task.Recurrence.Parity = &value
	}

	if parentTaskID.Valid {
		value := parentTaskID.Int64
		task.ParentTaskID = &value
	}

	return &task, nil
}

func cloneTimes(values []time.Time) []time.Time {
	if len(values) == 0 {
		return nil
	}

	result := make([]time.Time, 0, len(values))
	for _, value := range values {
		result = append(result, value.UTC())
	}

	return result
}
