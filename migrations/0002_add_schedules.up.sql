CREATE TABLE IF NOT EXISTS task_schedules (
    id              BIGSERIAL    PRIMARY KEY,
    title           TEXT         NOT NULL,
    description     TEXT         NOT NULL DEFAULT '',
    recurrence      JSONB        NOT NULL,
    timezone        TEXT         NOT NULL DEFAULT '',
    active          BOOLEAN      NOT NULL DEFAULT TRUE,
    generated_until DATE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Индекс для active=TRUE.
CREATE INDEX IF NOT EXISTS idx_task_schedules_active
    ON task_schedules (id)
    WHERE active = TRUE;

ALTER TABLE tasks
    ADD COLUMN IF NOT EXISTS schedule_id    BIGINT REFERENCES task_schedules (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS scheduled_date DATE;

-- Защита от дублей
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_schedule_date
    ON tasks (schedule_id, scheduled_date)
    WHERE schedule_id IS NOT NULL AND scheduled_date IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_schedule_id
    ON tasks (schedule_id);
