ALTER TABLE tasks
ADD COLUMN IF NOT EXISTS is_template BOOLEAN NOT NULL DEFAULT FALSE,
ADD COLUMN IF NOT EXISTS parent_task_id BIGINT NULL REFERENCES tasks(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_tasks_is_template
ON tasks (is_template);

CREATE INDEX IF NOT EXISTS idx_tasks_parent_task_id
ON tasks (parent_task_id);