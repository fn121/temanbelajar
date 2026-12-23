-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS student_kc_states (
    student_id VARCHAR(255) NOT NULL,
    kc_id VARCHAR(255) NOT NULL,
    streak INT NOT NULL DEFAULT 0,
    mastered BOOLEAN NOT NULL DEFAULT FALSE,
    total_attempts INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (student_id, kc_id)
);

CREATE TABLE IF NOT EXISTS attempts (
    id BIGSERIAL PRIMARY KEY,
    student_id VARCHAR(255) NOT NULL,
    kc_id VARCHAR(255) NOT NULL,
    template_id VARCHAR(255) NOT NULL,
    seed BIGINT NOT NULL,
    selected TEXT NOT NULL,
    is_correct BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_attempts_student_kc ON attempts (student_id, kc_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_attempts_student_kc;
DROP TABLE IF EXISTS attempts;
DROP TABLE IF EXISTS student_kc_states;
-- +goose StatementEnd
