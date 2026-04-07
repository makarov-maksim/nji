-- +goose Up
CREATE TABLE analytics_sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    session_id      VARCHAR(36) NOT NULL,
    visitor_id      VARCHAR(36) NOT NULL,
    page_url        TEXT NOT NULL DEFAULT '',
    page_title      VARCHAR(500) DEFAULT '',
    referrer        TEXT DEFAULT '',
    utm_source      VARCHAR(255) DEFAULT '',
    utm_medium      VARCHAR(255) DEFAULT '',
    utm_campaign    VARCHAR(255) DEFAULT '',
    utm_term        VARCHAR(255) DEFAULT '',
    utm_content     VARCHAR(255) DEFAULT '',
    device_type     VARCHAR(20) DEFAULT '',
    screen_width    INT DEFAULT 0,
    screen_height   INT DEFAULT 0,
    browser         VARCHAR(100) DEFAULT '',
    os              VARCHAR(100) DEFAULT '',
    ip_address      VARCHAR(45) DEFAULT '',
    user_agent      TEXT DEFAULT '',
    started_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at        TIMESTAMPTZ,
    duration_seconds INT DEFAULT 0,
    max_scroll_depth INT DEFAULT 0,
    is_bounce       BOOLEAN DEFAULT TRUE,
    has_conversion  BOOLEAN DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX idx_asessions_session_id ON analytics_sessions(session_id);
CREATE INDEX idx_asessions_project ON analytics_sessions(project_id, started_at DESC);

CREATE TABLE analytics_events (
    id              BIGSERIAL,
    project_id      UUID NOT NULL,
    session_id      VARCHAR(36) NOT NULL,
    event_type      VARCHAR(50) NOT NULL,
    timestamp       TIMESTAMPTZ NOT NULL DEFAULT now(),
    element_selector TEXT DEFAULT '',
    element_tag     VARCHAR(20) DEFAULT '',
    element_id      VARCHAR(255) DEFAULT '',
    element_classes VARCHAR(500) DEFAULT '',
    element_text    VARCHAR(500) DEFAULT '',
    section_name    VARCHAR(255) DEFAULT '',
    event_data      JSONB DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

-- Initial partitions
CREATE TABLE analytics_events_2026_03 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
CREATE TABLE analytics_events_2026_04 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
CREATE TABLE analytics_events_2026_05 PARTITION OF analytics_events
    FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');

CREATE INDEX idx_aevents_session ON analytics_events(session_id, timestamp);
CREATE INDEX idx_aevents_project_type ON analytics_events(project_id, event_type, timestamp);

CREATE TABLE analytics_aggregates (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date                DATE NOT NULL,
    total_sessions      INT DEFAULT 0,
    total_pageviews     INT DEFAULT 0,
    avg_duration_seconds FLOAT DEFAULT 0,
    avg_scroll_depth    FLOAT DEFAULT 0,
    bounce_rate         FLOAT DEFAULT 0,
    conversion_rate     FLOAT DEFAULT 0,
    top_sections        JSONB DEFAULT '[]',
    top_clicked_elements JSONB DEFAULT '[]',
    rage_click_elements JSONB DEFAULT '[]',
    drop_off_sections   JSONB DEFAULT '[]',
    device_breakdown    JSONB DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(project_id, date)
);

-- +goose Down
DROP TABLE IF EXISTS analytics_aggregates;
DROP TABLE IF EXISTS analytics_events;
DROP TABLE IF EXISTS analytics_sessions;
