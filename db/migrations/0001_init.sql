CREATE TABLE IF NOT EXISTS student_kc_states (
    student_id     TEXT        NOT NULL,
    kc_id          TEXT        NOT NULL,
    streak         INT         NOT NULL DEFAULT 0 CHECK (streak >= 0),
    mastered       BOOLEAN     NOT NULL DEFAULT FALSE,
    total_attempts INT         NOT NULL DEFAULT 0 CHECK (total_attempts >= 0),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (student_id, kc_id)
);

CREATE TABLE IF NOT EXISTS attempts (
    id           BIGSERIAL   PRIMARY KEY,
    student_id   TEXT        NOT NULL,
    kc_id        TEXT        NOT NULL,
    template_id  TEXT        NOT NULL,
    seed         BIGINT      NOT NULL CHECK (seed <> 0),
    selected     TEXT        NOT NULL,
    is_correct   BOOLEAN     NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_attempts_student_kc_created
    ON attempts (student_id, kc_id, created_at DESC);