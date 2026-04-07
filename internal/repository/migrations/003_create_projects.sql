-- +goose Up
CREATE TABLE projects (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(100) UNIQUE NOT NULL,
    display_name    VARCHAR(255) NOT NULL,
    description     TEXT DEFAULT '',
    git_url         VARCHAR(500) DEFAULT '',
    git_branch      VARCHAR(100) DEFAULT 'main',
    build_command   VARCHAR(500) DEFAULT 'npm run build',
    install_command VARCHAR(500) DEFAULT 'npm install',
    node_version    VARCHAR(20) DEFAULT '20',
    port            INTEGER DEFAULT 3000,
    cpu_limit       DOUBLE PRECISION DEFAULT 1.0,
    memory_limit    BIGINT DEFAULT 536870912,
    auto_deploy     BOOLEAN DEFAULT true,
    webhook_secret  VARCHAR(64) DEFAULT '',
    status          VARCHAR(20) NOT NULL DEFAULT 'created',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS projects;
