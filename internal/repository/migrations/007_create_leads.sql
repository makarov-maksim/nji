-- +goose Up
CREATE TABLE leads (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    form_name       VARCHAR(255) DEFAULT '',
    name            VARCHAR(255) NOT NULL,
    phone           VARCHAR(50) NOT NULL,
    custom_fields   JSONB DEFAULT '{}',
    utm_source      VARCHAR(255) DEFAULT '',
    utm_medium      VARCHAR(255) DEFAULT '',
    utm_campaign    VARCHAR(255) DEFAULT '',
    utm_term        VARCHAR(255) DEFAULT '',
    utm_content     VARCHAR(255) DEFAULT '',
    ip_address      VARCHAR(45) DEFAULT '',
    user_agent      TEXT DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_leads_project_id ON leads(project_id);
CREATE INDEX idx_leads_created_at ON leads(created_at DESC);
CREATE INDEX idx_leads_project_created ON leads(project_id, created_at DESC);
-- +goose Down
DROP TABLE IF EXISTS leads;
