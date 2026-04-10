CREATE TABLE IF NOT EXISTS task_schedules (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	recurrence_type TEXT NOT NULL,
	starts_on DATE,
	every_n_days INTEGER,
	day_of_month INTEGER,
	specific_dates JSONB NOT NULL DEFAULT '[]'::jsonb,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT chk_task_schedules_recurrence_type CHECK (
		recurrence_type IN ('daily', 'monthly', 'specific_dates', 'odd_days', 'even_days')
	),
	CONSTRAINT chk_task_schedules_every_n_days CHECK (
		every_n_days IS NULL OR every_n_days > 0
	),
	CONSTRAINT chk_task_schedules_day_of_month CHECK (
		day_of_month IS NULL OR (day_of_month BETWEEN 1 AND 30)
	)
);

CREATE TABLE IF NOT EXISTS tasks (
	id BIGSERIAL PRIMARY KEY,
	schedule_id BIGINT REFERENCES task_schedules (id) ON DELETE SET NULL,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL,
	scheduled_for DATE NOT NULL DEFAULT CURRENT_DATE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks (status);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
CREATE INDEX IF NOT EXISTS idx_tasks_schedule_id ON tasks (schedule_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_unique_schedule_occurrence
	ON tasks (schedule_id, scheduled_for)
	WHERE schedule_id IS NOT NULL;
