CREATE TABLE IF NOT EXISTS recurrence_settings (
    id          BIGSERIAL PRIMARY KEY,
    task_id     BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    type        TEXT NOT NULL,
    interval    INT,
    month_days  INT[],
    dates       DATE[],
    even_odd    TEXT,
    starts_at   DATE NOT NULL
);

CREATE TABLE IF NOT EXISTS task_occurrences (
    id             BIGSERIAL PRIMARY KEY,
    task_id        BIGINT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    scheduled_date DATE NOT NULL,
    status         TEXT NOT NULL DEFAULT 'new',
    note           TEXT NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recurrence_task_id ON recurrence_settings(task_id);
CREATE INDEX IF NOT EXISTS idx_occurrences_task_id ON task_occurrences(task_id);
CREATE INDEX IF NOT EXISTS idx_occurrences_scheduled_date ON task_occurrences(scheduled_date);