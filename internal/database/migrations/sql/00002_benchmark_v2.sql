-- +goose Up
ALTER TABLE benchmark_task_configs
    ADD COLUMN IF NOT EXISTS expectation    TEXT    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS good_example   TEXT    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS bad_example    TEXT    NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS strip_markdown BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS checks         JSONB   NOT NULL DEFAULT '[]';

CREATE TABLE IF NOT EXISTS benchmark_categories (
    name            TEXT PRIMARY KEY,
    description     TEXT NOT NULL DEFAULT '',
    example_prompts JSONB NOT NULL DEFAULT '[]',
    terms           JSONB NOT NULL DEFAULT '[]',
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW());
CREATE TABLE IF NOT EXISTS benchmark_settings (
    id               INT PRIMARY KEY CHECK (id = 1),
    answers_per_task INT NOT NULL DEFAULT 2 CHECK (answers_per_task BETWEEN 2 AND 5),
    max_calls        INT NOT NULL DEFAULT 5000 CHECK (max_calls BETWEEN 1 AND 100000),
    fresh            BOOLEAN NOT NULL DEFAULT FALSE); -- new installation, tasks not yet inserted (D14)
INSERT INTO benchmark_settings (id) VALUES (1) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS benchmark_judges (
    position INT PRIMARY KEY CHECK (position BETWEEN 1 AND 3),
    provider TEXT NOT NULL,
    model    TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS model_facts (
    model_name      TEXT NOT NULL,
    source          TEXT NOT NULL,
    vendor_family   TEXT NOT NULL DEFAULT '',
    context_tokens  INT,
    supports_tools  BOOLEAN,
    supports_images BOOLEAN,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (model_name, source));
CREATE TABLE IF NOT EXISTS benchmark_runs (
    id             UUID PRIMARY KEY,
    trigger        TEXT NOT NULL,           -- manual, schedule
    state          TEXT NOT NULL,           -- running, complete, incomplete, interrupted
    owner          UUID NOT NULL,           -- new at each start and resume (D6)
    cause          TEXT NOT NULL DEFAULT '',
    method         INT  NOT NULL,           -- benchmark version, 2
    plan           JSONB NOT NULL,          -- frozen tasks, yardsticks, answers per task; models and judges by provider, name and family only
    planned_calls  INT NOT NULL,
    max_calls      INT NOT NULL,
    used_calls     INT NOT NULL DEFAULT 0,
    started_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    heartbeat_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at    TIMESTAMPTZ);
CREATE UNIQUE INDEX IF NOT EXISTS benchmark_runs_one_active ON benchmark_runs (state) WHERE state = 'running';
CREATE TABLE IF NOT EXISTS benchmark_answers (
    id          BIGSERIAL PRIMARY KEY,
    run_id      UUID NOT NULL REFERENCES benchmark_runs (id) ON DELETE CASCADE,
    yardstick   TEXT NOT NULL,
    category    TEXT NOT NULL,
    task_id     TEXT NOT NULL,
    answer_no   INT  NOT NULL,
    model_name  TEXT NOT NULL,
    source      TEXT NOT NULL,
    state       TEXT NOT NULL,              -- ok, failed
    cause       TEXT NOT NULL DEFAULT '',
    checks      JSONB NOT NULL DEFAULT '[]',
    code_score  DOUBLE PRECISION,           -- fixed-answer and format tasks
    latency_ms  BIGINT,
    response    TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (run_id, model_name, source, task_id, answer_no));
CREATE TABLE IF NOT EXISTS benchmark_verdicts (
    id             BIGSERIAL PRIMARY KEY,
    answer_id      BIGINT NOT NULL REFERENCES benchmark_answers (id) ON DELETE CASCADE,
    judge_provider TEXT NOT NULL,
    judge_model    TEXT NOT NULL,
    judge_family   TEXT NOT NULL,
    state          TEXT NOT NULL,           -- ok, failed
    cause          TEXT NOT NULL DEFAULT '',
    criteria       JSONB NOT NULL DEFAULT '[]', -- number, name, passage, passage_found, finding, score
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (answer_id, judge_provider, judge_model));
CREATE TABLE IF NOT EXISTS benchmark_scores (
    yardstick   TEXT NOT NULL,
    category    TEXT NOT NULL,
    model_name  TEXT NOT NULL,
    source      TEXT NOT NULL,
    run_id      UUID NOT NULL,
    score       DOUBLE PRECISION NOT NULL,
    margin      DOUBLE PRECISION NOT NULL,
    tasks       INT NOT NULL,
    answers     INT NOT NULL,
    latency_ms  BIGINT,
    comparable  BOOLEAN NOT NULL,
    judges      JSONB NOT NULL DEFAULT '[]', -- those whose verdicts are in this result, sorted
    last_run_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (yardstick, category, model_name, source));
CREATE TABLE IF NOT EXISTS benchmark_counting (
    category   TEXT PRIMARY KEY,
    yardstick  TEXT NOT NULL);              -- the one the router reads (D8)
CREATE TABLE IF NOT EXISTS benchmark_reviews (
    id          UUID PRIMARY KEY,
    answer_a    BIGINT NOT NULL REFERENCES benchmark_answers (id) ON DELETE CASCADE,
    answer_b    BIGINT NOT NULL REFERENCES benchmark_answers (id) ON DELETE CASCADE,
    choice      TEXT NOT NULL DEFAULT '',   -- '' while open, then a, b, equal
    score_a     DOUBLE PRECISION,           -- 0 to 1, his own score, optional
    score_b     DOUBLE PRECISION,
    decided_at  TIMESTAMPTZ);
