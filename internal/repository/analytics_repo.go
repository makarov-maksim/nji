package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"lp.ag-media.ru/internal/domain"
)

// AnalyticsFilter holds optional filters for listing analytics sessions.
type AnalyticsFilter struct {
	DateFrom      *time.Time
	DateTo        *time.Time
	IsBounce      *bool
	HasConversion *bool
}

// AnalyticsRepository provides database operations for the analytics module.
type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

// NewAnalyticsRepository creates a new AnalyticsRepository.
func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

// BatchInsertEvents inserts a batch of analytics events using pgx.CopyFrom for
// maximum throughput.
func (r *AnalyticsRepository) BatchInsertEvents(ctx context.Context, events []domain.AnalyticsEvent) error {
	if len(events) == 0 {
		return nil
	}

	columns := []string{
		"project_id", "session_id", "event_type", "timestamp",
		"element_selector", "element_tag", "element_id", "element_classes",
		"element_text", "section_name", "event_data",
	}

	rows := make([][]any, len(events))
	for i, e := range events {
		rows[i] = []any{
			e.ProjectID, e.SessionID, e.EventType, e.Timestamp,
			e.ElementSelector, e.ElementTag, e.ElementID, e.ElementClasses,
			e.ElementText, e.SectionName, e.EventData,
		}
	}

	_, err := r.pool.CopyFrom(
		ctx,
		pgx.Identifier{"analytics_events"},
		columns,
		pgx.CopyFromRows(rows),
	)
	if err != nil {
		return fmt.Errorf("batch inserting analytics events: %w", err)
	}
	return nil
}

// UpsertSession inserts a new session or updates page_url and page_title on
// conflict.
func (r *AnalyticsRepository) UpsertSession(ctx context.Context, session *domain.AnalyticsSession) error {
	query := `
		INSERT INTO analytics_sessions (
			session_id, project_id, visitor_id, page_url, page_title,
			referrer, utm_source, utm_medium, utm_campaign, utm_term, utm_content,
			device_type, screen_width, screen_height, browser, os,
			ip_address, user_agent, started_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16,
			$17, $18, $19
		)
		ON CONFLICT (session_id) DO UPDATE SET
			page_url   = COALESCE(NULLIF(EXCLUDED.page_url, ''), analytics_sessions.page_url),
			page_title = COALESCE(NULLIF(EXCLUDED.page_title, ''), analytics_sessions.page_title)
		RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query,
		session.SessionID, session.ProjectID, session.VisitorID,
		session.PageURL, session.PageTitle,
		session.Referrer, session.UTMSource, session.UTMMedium,
		session.UTMCampaign, session.UTMTerm, session.UTMContent,
		session.DeviceType, session.ScreenWidth, session.ScreenHeight,
		session.Browser, session.OS,
		session.IPAddress, session.UserAgent, session.StartedAt,
	).Scan(&session.ID, &session.CreatedAt)
}

// UpdateSessionEnd updates the end-of-session metrics for a given session.
func (r *AnalyticsRepository) UpdateSessionEnd(ctx context.Context, sessionID string, durationSeconds int, maxScrollDepth int, isBounce bool, hasConversion bool) error {
	query := `
		UPDATE analytics_sessions SET
			duration_seconds = $2,
			max_scroll_depth = $3,
			is_bounce        = $4,
			has_conversion   = $5,
			ended_at         = NOW()
		WHERE session_id = $1`

	result, err := r.pool.Exec(ctx, query, sessionID, durationSeconds, maxScrollDepth, isBounce, hasConversion)
	if err != nil {
		return fmt.Errorf("updating session end: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("session not found: %s", sessionID)
	}
	return nil
}

// sessionColumns is the shared column list for scanning AnalyticsSession rows.
const sessionColumns = `id, session_id, project_id, visitor_id, page_url, page_title,
	referrer, utm_source, utm_medium, utm_campaign, utm_term, utm_content,
	device_type, screen_width, screen_height, browser, os,
	ip_address, user_agent, duration_seconds, max_scroll_depth, is_bounce, has_conversion,
	started_at, ended_at, created_at`

func scanSession(scan func(dest ...any) error) (*domain.AnalyticsSession, error) {
	s := &domain.AnalyticsSession{}
	err := scan(
		&s.ID, &s.SessionID, &s.ProjectID, &s.VisitorID,
		&s.PageURL, &s.PageTitle,
		&s.Referrer, &s.UTMSource, &s.UTMMedium, &s.UTMCampaign,
		&s.UTMTerm, &s.UTMContent,
		&s.DeviceType, &s.ScreenWidth, &s.ScreenHeight,
		&s.Browser, &s.OS,
		&s.IPAddress, &s.UserAgent,
		&s.DurationSeconds, &s.MaxScrollDepth, &s.IsBounce, &s.HasConversion,
		&s.StartedAt, &s.EndedAt, &s.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// GetSessionsByProject returns a paginated list of sessions with optional filters.
func (r *AnalyticsRepository) GetSessionsByProject(ctx context.Context, projectID string, filter AnalyticsFilter, limit, offset int) ([]domain.AnalyticsSession, int, error) {
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if filter.DateFrom != nil {
		where += fmt.Sprintf(" AND started_at >= $%d", argIdx)
		args = append(args, *filter.DateFrom)
		argIdx++
	}
	if filter.DateTo != nil {
		where += fmt.Sprintf(" AND started_at <= $%d", argIdx)
		args = append(args, *filter.DateTo)
		argIdx++
	}
	if filter.IsBounce != nil {
		where += fmt.Sprintf(" AND is_bounce = $%d", argIdx)
		args = append(args, *filter.IsBounce)
		argIdx++
	}
	if filter.HasConversion != nil {
		where += fmt.Sprintf(" AND has_conversion = $%d", argIdx)
		args = append(args, *filter.HasConversion)
		argIdx++
	}

	// Count total matching rows.
	var total int
	countQuery := "SELECT COUNT(*) FROM analytics_sessions " + where
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("counting sessions: %w", err)
	}
	if total == 0 {
		return []domain.AnalyticsSession{}, 0, nil
	}

	// Fetch page.
	query := fmt.Sprintf("SELECT %s FROM analytics_sessions %s ORDER BY started_at DESC LIMIT $%d OFFSET $%d",
		sessionColumns, where, argIdx, argIdx+1)
	args = append(args, limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("listing sessions: %w", err)
	}
	defer rows.Close()

	var sessions []domain.AnalyticsSession
	for rows.Next() {
		s, err := scanSession(rows.Scan)
		if err != nil {
			return nil, 0, fmt.Errorf("scanning session row: %w", err)
		}
		sessions = append(sessions, *s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterating session rows: %w", err)
	}

	return sessions, total, nil
}

// GetSessionWithEvents retrieves a session and all its events.
func (r *AnalyticsRepository) GetSessionWithEvents(ctx context.Context, sessionID string) (*domain.AnalyticsSession, []domain.AnalyticsEvent, error) {
	// Fetch session.
	query := "SELECT " + sessionColumns + " FROM analytics_sessions WHERE session_id = $1"
	session, err := scanSession(r.pool.QueryRow(ctx, query, sessionID).Scan)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil, fmt.Errorf("session not found: %s", sessionID)
		}
		return nil, nil, fmt.Errorf("querying session: %w", err)
	}

	// Fetch events.
	eventQuery := `
		SELECT id, project_id, session_id, event_type, timestamp,
			element_selector, element_tag, element_id, element_classes,
			element_text, section_name, event_data, created_at
		FROM analytics_events
		WHERE session_id = $1
		ORDER BY timestamp ASC`

	rows, err := r.pool.Query(ctx, eventQuery, sessionID)
	if err != nil {
		return nil, nil, fmt.Errorf("querying session events: %w", err)
	}
	defer rows.Close()

	var events []domain.AnalyticsEvent
	for rows.Next() {
		var e domain.AnalyticsEvent
		if err := rows.Scan(
			&e.ID, &e.ProjectID, &e.SessionID, &e.EventType, &e.Timestamp,
			&e.ElementSelector, &e.ElementTag, &e.ElementID, &e.ElementClasses,
			&e.ElementText, &e.SectionName, &e.EventData, &e.CreatedAt,
		); err != nil {
			return nil, nil, fmt.Errorf("scanning event row: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterating event rows: %w", err)
	}

	return session, events, nil
}

// GetOverview returns aggregated analytics metrics for a project over a date range.
func (r *AnalyticsRepository) GetOverview(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) (*domain.AnalyticsOverview, error) {
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if dateFrom != nil {
		where += fmt.Sprintf(" AND started_at >= $%d", argIdx)
		args = append(args, *dateFrom)
		argIdx++
	}
	if dateTo != nil {
		where += fmt.Sprintf(" AND started_at <= $%d", argIdx)
		args = append(args, *dateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			COUNT(*)                                              AS total_sessions,
			COUNT(*)                                              AS total_pageviews,
			COALESCE(AVG(duration_seconds), 0)                    AS avg_duration_seconds,
			COALESCE(AVG(max_scroll_depth), 0)                    AS avg_scroll_depth,
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE is_bounce)::float / COUNT(*)
				ELSE 0
			END                                                   AS bounce_rate,
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE has_conversion)::float / COUNT(*)
				ELSE 0
			END                                                   AS conversion_rate
		FROM analytics_sessions %s`, where)

	o := &domain.AnalyticsOverview{}
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&o.TotalSessions,
		&o.TotalPageviews,
		&o.AvgDurationSeconds,
		&o.AvgScrollDepth,
		&o.BounceRate,
		&o.ConversionRate,
	)
	if err != nil {
		return nil, fmt.Errorf("querying analytics overview: %w", err)
	}
	return o, nil
}

// GetSectionAnalytics returns event aggregates grouped by section_name.
func (r *AnalyticsRepository) GetSectionAnalytics(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.SectionAnalytics, error) {
	where := "WHERE e.project_id = $1 AND e.section_name != ''"
	args := []any{projectID}
	argIdx := 2

	if dateFrom != nil {
		where += fmt.Sprintf(" AND e.timestamp >= $%d", argIdx)
		args = append(args, *dateFrom)
		argIdx++
	}
	if dateTo != nil {
		where += fmt.Sprintf(" AND e.timestamp <= $%d", argIdx)
		args = append(args, *dateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			e.section_name,
			CASE WHEN total_sessions > 0
				THEN COUNT(DISTINCT e.session_id) FILTER (WHERE e.event_type = 'section_view')::float / total_sessions
				ELSE 0
			END                                                   AS view_rate,
			0                                                     AS avg_view_duration,
			CASE WHEN COUNT(DISTINCT e.session_id) > 0
				THEN COUNT(*) FILTER (WHERE e.event_type = 'click')::float / COUNT(DISTINCT e.session_id)
				ELSE 0
			END                                                   AS click_rate
		FROM analytics_events e
		CROSS JOIN (SELECT COUNT(DISTINCT session_id) AS total_sessions FROM analytics_sessions WHERE project_id = $1) t
		%s
		GROUP BY e.section_name, t.total_sessions
		ORDER BY view_rate DESC`, where)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying section analytics: %w", err)
	}
	defer rows.Close()

	var result []domain.SectionAnalytics
	for rows.Next() {
		var sa domain.SectionAnalytics
		if err := rows.Scan(
			&sa.Name, &sa.ViewRate, &sa.AvgViewDuration,
			&sa.ClickRate,
		); err != nil {
			return nil, fmt.Errorf("scanning section analytics row: %w", err)
		}
		result = append(result, sa)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating section analytics rows: %w", err)
	}

	return result, nil
}

// ComputeAggregate computes daily aggregates for a project on a given date and
// upserts into the session_aggregates table.
func (r *AnalyticsRepository) ComputeAggregate(ctx context.Context, projectID string, date time.Time) error {
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	query := `
		INSERT INTO analytics_aggregates (
			project_id, date,
			total_sessions, total_pageviews,
			avg_duration_seconds, avg_scroll_depth,
			bounce_rate, conversion_rate,
			device_breakdown
		)
		SELECT
			$1,
			$2,
			COUNT(*),
			COUNT(*),
			COALESCE(AVG(duration_seconds), 0),
			COALESCE(AVG(max_scroll_depth), 0),
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE is_bounce)::float / COUNT(*)
				ELSE 0
			END,
			CASE WHEN COUNT(*) > 0
				THEN COUNT(*) FILTER (WHERE has_conversion)::float / COUNT(*)
				ELSE 0
			END,
			jsonb_build_object(
				'desktop', COUNT(*) FILTER (WHERE device_type = 'desktop'),
				'mobile', COUNT(*) FILTER (WHERE device_type = 'mobile'),
				'tablet', COUNT(*) FILTER (WHERE device_type = 'tablet')
			)
		FROM analytics_sessions
		WHERE project_id = $1 AND started_at >= $3 AND started_at < $4
		ON CONFLICT (project_id, date) DO UPDATE SET
			total_sessions       = EXCLUDED.total_sessions,
			total_pageviews      = EXCLUDED.total_pageviews,
			avg_duration_seconds = EXCLUDED.avg_duration_seconds,
			avg_scroll_depth     = EXCLUDED.avg_scroll_depth,
			bounce_rate          = EXCLUDED.bounce_rate,
			conversion_rate      = EXCLUDED.conversion_rate,
			device_breakdown     = EXCLUDED.device_breakdown`

	_, err := r.pool.Exec(ctx, query, projectID, dayStart, dayStart, dayEnd)
	if err != nil {
		return fmt.Errorf("computing aggregate for %s on %s: %w", projectID, date.Format("2006-01-02"), err)
	}
	return nil
}

// GetAggregates returns pre-computed daily aggregates for a project within a date range.
func (r *AnalyticsRepository) GetAggregates(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.SessionAggregate, error) {
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if dateFrom != nil {
		where += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, *dateFrom)
		argIdx++
	}
	if dateTo != nil {
		where += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, *dateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT id, project_id, date,
			total_sessions, total_pageviews,
			avg_duration_seconds, avg_scroll_depth,
			bounce_rate, conversion_rate,
			COALESCE(top_sections, '[]'), COALESCE(top_clicked_elements, '[]'),
			COALESCE(rage_click_elements, '[]'), COALESCE(drop_off_sections, '[]'),
			COALESCE(device_breakdown, '{}'),
			created_at
		FROM analytics_aggregates %s
		ORDER BY date ASC`, where)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying aggregates: %w", err)
	}
	defer rows.Close()

	var result []domain.SessionAggregate
	for rows.Next() {
		var a domain.SessionAggregate
		if err := rows.Scan(
			&a.ID, &a.ProjectID, &a.Date,
			&a.TotalSessions, &a.TotalPageviews,
			&a.AvgDurationSeconds, &a.AvgScrollDepth,
			&a.BounceRate, &a.ConversionRate,
			&a.TopSections, &a.TopClickedElements,
			&a.RageClickElements, &a.DropOffSections,
			&a.DeviceBreakdown,
			&a.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning aggregate row: %w", err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating aggregate rows: %w", err)
	}

	return result, nil
}

// GetExportData builds a full export structure for a project within a date range.
func (r *AnalyticsRepository) GetExportData(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) (*domain.AnalyticsExport, error) {
	overview, err := r.GetOverview(ctx, projectID, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("getting overview for export: %w", err)
	}

	sections, err := r.GetSectionAnalytics(ctx, projectID, dateFrom, dateTo)
	if err != nil {
		return nil, fmt.Errorf("getting sections for export: %w", err)
	}

	// Build funnel from sections (ordered by view_rate descending).
	funnel := make([]domain.FunnelStep, len(sections))
	for i, s := range sections {
		funnel[i] = domain.FunnelStep{
			Section:  s.Name,
			ViewRate: s.ViewRate,
		}
	}

	// Build device breakdown from aggregates.
	deviceBreakdown := map[string]int{}
	aggregates, err := r.GetAggregates(ctx, projectID, dateFrom, dateTo)
	if err == nil {
		for _, agg := range aggregates {
			var bd map[string]int
			if err := json.Unmarshal(agg.DeviceBreakdown, &bd); err == nil {
				for k, v := range bd {
					deviceBreakdown[k] += v
				}
			}
		}
	}

	// Build friction points from rage click events.
	frictionPoints, _ := r.getFrictionPoints(ctx, projectID, dateFrom, dateTo)

	period := domain.ExportPeriod{}
	if dateFrom != nil {
		period.From = dateFrom.Format("2006-01-02")
	}
	if dateTo != nil {
		period.To = dateTo.Format("2006-01-02")
	}

	return &domain.AnalyticsExport{
		Project:         projectID,
		Period:          period,
		Summary:         *overview,
		Funnel:          funnel,
		Sections:        sections,
		FrictionPoints:  frictionPoints,
		DeviceBreakdown: deviceBreakdown,
	}, nil
}

// getFrictionPoints returns friction points (rage clicks, etc.) for a project.
func (r *AnalyticsRepository) getFrictionPoints(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.FrictionPoint, error) {
	where := "WHERE e.project_id = $1 AND e.event_type = 'rage_click'"
	args := []any{projectID}
	argIdx := 2

	if dateFrom != nil {
		where += fmt.Sprintf(" AND e.timestamp >= $%d", argIdx)
		args = append(args, *dateFrom)
		argIdx++
	}
	if dateTo != nil {
		where += fmt.Sprintf(" AND e.timestamp <= $%d", argIdx)
		args = append(args, *dateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			'rage_click' AS type,
			e.element_selector,
			e.element_text,
			COUNT(*) AS count
		FROM analytics_events e
		%s
		GROUP BY e.element_selector, e.element_text
		ORDER BY count DESC
		LIMIT 20`, where)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying friction points: %w", err)
	}
	defer rows.Close()

	var result []domain.FrictionPoint
	for rows.Next() {
		var fp domain.FrictionPoint
		if err := rows.Scan(&fp.Type, &fp.Selector, &fp.Text, &fp.Count); err != nil {
			return nil, fmt.Errorf("scanning friction point row: %w", err)
		}
		result = append(result, fp)
	}
	return result, rows.Err()
}

// getEventsByProject fetches all events for a project within a date range.
func (r *AnalyticsRepository) getEventsByProject(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.AnalyticsEvent, error) {
	where := "WHERE project_id = $1"
	args := []any{projectID}
	argIdx := 2

	if dateFrom != nil {
		where += fmt.Sprintf(" AND timestamp >= $%d", argIdx)
		args = append(args, *dateFrom)
		argIdx++
	}
	if dateTo != nil {
		where += fmt.Sprintf(" AND timestamp <= $%d", argIdx)
		args = append(args, *dateTo)
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT id, project_id, session_id, event_type, timestamp,
			element_selector, element_tag, element_id, element_classes,
			element_text, section_name, event_data, created_at
		FROM analytics_events %s
		ORDER BY timestamp ASC`, where)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying events by project: %w", err)
	}
	defer rows.Close()

	var events []domain.AnalyticsEvent
	for rows.Next() {
		var e domain.AnalyticsEvent
		if err := rows.Scan(
			&e.ID, &e.ProjectID, &e.SessionID, &e.EventType, &e.Timestamp,
			&e.ElementSelector, &e.ElementTag, &e.ElementID, &e.ElementClasses,
			&e.ElementText, &e.SectionName, &e.EventData, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning event row: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating event rows: %w", err)
	}

	return events, nil
}

// EnsurePartition creates a monthly partition table for analytics_events if it
// does not already exist.
func (r *AnalyticsRepository) EnsurePartition(ctx context.Context, year int, month int) error {
	partName := fmt.Sprintf("analytics_events_%d_%02d", year, month)
	rangeStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	rangeEnd := rangeStart.AddDate(0, 1, 0)

	query := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s PARTITION OF analytics_events
		FOR VALUES FROM ('%s') TO ('%s')`,
		partName,
		rangeStart.Format("2006-01-02"),
		rangeEnd.Format("2006-01-02"),
	)

	_, err := r.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("ensuring partition %s: %w", partName, err)
	}
	return nil
}

// PurgeOldEvents deletes analytics events older than the given time and returns
// the number of rows removed.
func (r *AnalyticsRepository) PurgeOldEvents(ctx context.Context, olderThan time.Time) (int64, error) {
	result, err := r.pool.Exec(ctx,
		"DELETE FROM analytics_events WHERE created_at < $1",
		olderThan,
	)
	if err != nil {
		return 0, fmt.Errorf("purging old events: %w", err)
	}
	return result.RowsAffected(), nil
}
