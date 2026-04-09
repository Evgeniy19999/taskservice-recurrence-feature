ALTER TABLE tasks
ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ NULL,
ADD COLUMN IF NOT EXISTS recurrence_type TEXT NOT NULL DEFAULT 'none',
ADD COLUMN IF NOT EXISTS interval_days INT NULL,
ADD COLUMN IF NOT EXISTS day_of_month INT NULL,
ADD COLUMN IF NOT EXISTS parity TEXT NULL;

CREATE TABLE IF NOT EXISTS task_specific_dates (
    id BIGSERIAL PRIMARY KEY,
    task_id BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    scheduled_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_task_specific_dates_unique
ON task_specific_dates (task_id, scheduled_at);

CREATE INDEX IF NOT EXISTS idx_tasks_recurrence_type
ON tasks (recurrence_type);

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at
ON tasks (scheduled_at);