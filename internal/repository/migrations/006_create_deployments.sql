-- +goose Up
CREATE TABLE deployments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source          VARCHAR(20) NOT NULL,
    git_commit      VARCHAR(40) DEFAULT '',
    git_message     TEXT DEFAULT '',
    docker_image    VARCHAR(500) DEFAULT '',
    container_id    VARCHAR(64) DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    build_log       TEXT DEFAULT '',
    error_message   TEXT DEFAULT '',
    deployed_by     UUID REFERENCES users(id),
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_deployments_project_id ON deployments(project_id);
CREATE INDEX idx_deployments_status ON deployments(status);
CREATE INDEX idx_deployments_created_at ON deployments(created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS deployments;
