-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE skills (
    id              BIGSERIAL PRIMARY KEY,
    name            TEXT NOT NULL UNIQUE,
    category        TEXT NOT NULL CHECK (category IN
                    ('language','framework','database','cloud','devops','tool','practice','domain','soft')),
    hours_per_level INT NOT NULL DEFAULT 10,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE skill_aliases (
    alias      TEXT PRIMARY KEY,               -- normalizado: minúsculas, sin puntuación
    skill_id   BIGINT NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    source     TEXT NOT NULL CHECK (source IN ('seed','manual','llm')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX skill_aliases_trgm ON skill_aliases USING gin (alias gin_trgm_ops);
CREATE INDEX skill_aliases_skill_id ON skill_aliases (skill_id);

CREATE TABLE profile_skills (
    skill_id   BIGINT PRIMARY KEY REFERENCES skills(id) ON DELETE CASCADE,
    level      SMALLINT NOT NULL CHECK (level BETWEEN 0 AND 4),
    notes      TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE profile_skill_history (
    id         BIGSERIAL PRIMARY KEY,
    skill_id   BIGINT NOT NULL REFERENCES skills(id) ON DELETE CASCADE,
    old_level  SMALLINT,
    new_level  SMALLINT NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX profile_skill_history_skill_id ON profile_skill_history (skill_id, changed_at);

CREATE TABLE offers (
    id             BIGSERIAL PRIMARY KEY,
    title          TEXT,
    company        TEXT,
    platform       TEXT,
    url            TEXT,
    country        TEXT,
    modality       TEXT,
    seniority      TEXT,
    posted_at      DATE,
    raw_text       TEXT NOT NULL,
    clean_text     TEXT,
    content_hash   TEXT NOT NULL UNIQUE,
    prompt_version TEXT,
    status         TEXT NOT NULL DEFAULT 'pending'
                   CHECK (status IN ('pending','processing','processed','failed')),
    attempts       INT NOT NULL DEFAULT 0,
    last_error     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    processed_at   TIMESTAMPTZ
);
-- El worker busca trabajo pendiente; el índice parcial solo contiene esas filas.
CREATE INDEX offers_pending ON offers (created_at) WHERE status = 'pending';

CREATE TABLE offer_skills (
    offer_id    BIGINT NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    skill_id    BIGINT NOT NULL REFERENCES skills(id),
    raw_name    TEXT NOT NULL,                  -- nombre tal como vino del LLM
    requirement TEXT NOT NULL CHECK (requirement IN ('required','nice')),
    level       SMALLINT NOT NULL CHECK (level BETWEEN 0 AND 4),
    evidence    TEXT,
    corrected   BOOLEAN NOT NULL DEFAULT false,
    PRIMARY KEY (offer_id, skill_id)
);
CREATE INDEX offer_skills_skill_id ON offer_skills (skill_id);

CREATE TABLE study_plans (
    id         BIGSERIAL PRIMARY KEY,
    params     JSONB NOT NULL,                  -- horas/semana, semanas/ciclo, categorías
    is_current BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Garantiza que haya como máximo un plan vigente.
CREATE UNIQUE INDEX study_plans_one_current ON study_plans (is_current) WHERE is_current;

CREATE TABLE plan_topics (
    id           BIGSERIAL PRIMARY KEY,
    plan_id      BIGINT NOT NULL REFERENCES study_plans(id) ON DELETE CASCADE,
    skill_id     BIGINT NOT NULL REFERENCES skills(id),
    cycle_number INT NOT NULL,
    from_level   SMALLINT NOT NULL,
    to_level     SMALLINT NOT NULL,
    priority     NUMERIC(8,4) NOT NULL,
    est_hours    INT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','in_progress','done','skipped')),
    subtopics    JSONB,                         -- caché de subtemas generados bajo demanda
    completed_at TIMESTAMPTZ
);
CREATE INDEX plan_topics_plan_id ON plan_topics (plan_id, cycle_number);

CREATE TABLE llm_calls (
    id                 BIGSERIAL PRIMARY KEY,
    purpose            TEXT NOT NULL,           -- extract | normalize | subtopics | cv_import | agent
    model              TEXT NOT NULL,
    offer_id           BIGINT REFERENCES offers(id) ON DELETE SET NULL,
    input_tokens       INT NOT NULL,
    output_tokens      INT NOT NULL,
    cache_read_tokens  INT NOT NULL DEFAULT 0,
    cache_write_tokens INT NOT NULL DEFAULT 0,
    cost_usd           NUMERIC(10,6) NOT NULL,
    latency_ms         INT NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX llm_calls_created_at ON llm_calls (created_at);

CREATE TABLE settings (
    key   TEXT PRIMARY KEY,                     -- p. ej. scoring, model_pricing, plan_defaults
    value JSONB NOT NULL
);

-- +goose Down
DROP TABLE settings;
DROP TABLE llm_calls;
DROP TABLE plan_topics;
DROP TABLE study_plans;
DROP TABLE offer_skills;
DROP TABLE offers;
DROP TABLE profile_skill_history;
DROP TABLE profile_skills;
DROP TABLE skill_aliases;
DROP TABLE skills;
