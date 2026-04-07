-- +goose Up
CREATE TABLE domains (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    domain      VARCHAR(255) UNIQUE NOT NULL,
    is_primary  BOOLEAN DEFAULT false,
    ssl_status  VARCHAR(20) DEFAULT 'pending',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_domains_project_id ON domains(project_id);

-- +goose Down
DROP TABLE IF EXISTS domains;
