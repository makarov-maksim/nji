package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lp.ag-media.ru/internal/analytics"
	"lp.ag-media.ru/internal/domain"
	"lp.ag-media.ru/internal/repository"
)

// IngestEventsRequest holds the payload for ingesting analytics events.
type IngestEventsRequest struct {
	SessionID string         `json:"session_id"`
	VisitorID string         `json:"visitor_id"`
	Project   string         `json:"project"`
	Events    []EventPayload `json:"events"`
}

// EventPayload represents a single event inside an ingest request.
type EventPayload struct {
	Type      string          `json:"type"`
	Timestamp string          `json:"timestamp"`
	Element   *ElementInfo    `json:"element,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
}

// ElementInfo describes the DOM element associated with an event.
type ElementInfo struct {
	Selector string `json:"selector"`
	Tag      string `json:"tag"`
	ID       string `json:"id"`
	Classes  string `json:"classes"`
	Text     string `json:"text"`
	Section  string `json:"section"`
}

// SessionSignalRequest holds the payload for session start/end signals.
type SessionSignalRequest struct {
	SessionID    string `json:"session_id"`
	VisitorID    string `json:"visitor_id"`
	Project      string `json:"project"`
	Action       string `json:"action"` // "start" or "end"
	PageURL      string `json:"page_url"`
	PageTitle    string `json:"page_title"`
	Referrer     string `json:"referrer"`
	UTMSource    string `json:"utm_source"`
	UTMMedium    string `json:"utm_medium"`
	UTMCampaign  string `json:"utm_campaign"`
	UTMTerm      string `json:"utm_term"`
	UTMContent   string `json:"utm_content"`
	DeviceType   string `json:"device_type"`
	ScreenWidth  int    `json:"screen_width"`
	ScreenHeight int    `json:"screen_height"`
	Browser      string `json:"browser"`
	OS           string `json:"os"`
	// End-specific fields:
	Duration       int  `json:"duration"`
	MaxScrollDepth int  `json:"max_scroll_depth"`
	HasConversion  bool `json:"has_conversion"`
}

// AnalyticsService provides business logic for the analytics module.
type AnalyticsService struct {
	repo        *repository.AnalyticsRepository
	projectRepo *repository.ProjectRepository
	buffer      *analytics.EventBuffer
}

// NewAnalyticsService creates a new AnalyticsService.
func NewAnalyticsService(
	repo *repository.AnalyticsRepository,
	projectRepo *repository.ProjectRepository,
	buffer *analytics.EventBuffer,
) *AnalyticsService {
	return &AnalyticsService{
		repo:        repo,
		projectRepo: projectRepo,
		buffer:      buffer,
	}
}

// resolveProject finds a project by name first, then falls back to by ID.
func (s *AnalyticsService) resolveProject(ctx context.Context, project string) (*domain.Project, error) {
	p, err := s.projectRepo.GetByName(ctx, project)
	if err != nil {
		p, err = s.projectRepo.GetByID(ctx, project)
		if err != nil {
			return nil, fmt.Errorf("project not found: %s", project)
		}
	}
	return p, nil
}

// IngestEvents validates and buffers a batch of analytics events.
func (s *AnalyticsService) IngestEvents(ctx context.Context, req IngestEventsRequest, ip, userAgent string) error {
	if req.SessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	if req.Project == "" {
		return fmt.Errorf("project is required")
	}
	if len(req.Events) == 0 {
		return nil
	}

	project, err := s.resolveProject(ctx, req.Project)
	if err != nil {
		return err
	}

	for _, ep := range req.Events {
		ts, err := time.Parse(time.RFC3339, ep.Timestamp)
		if err != nil {
			ts = time.Now()
		}

		event := domain.AnalyticsEvent{
			ProjectID: project.ID,
			SessionID: req.SessionID,
			EventType: ep.Type,
			Timestamp: ts,
			EventData: ep.Data,
		}

		if ep.Element != nil {
			event.ElementSelector = ep.Element.Selector
			event.ElementTag = ep.Element.Tag
			event.ElementID = ep.Element.ID
			event.ElementClasses = ep.Element.Classes
			event.ElementText = ep.Element.Text
			event.SectionName = ep.Element.Section
		}

		s.buffer.Add(event)
	}

	return nil
}

// HandleSessionSignal processes session start or end signals.
func (s *AnalyticsService) HandleSessionSignal(ctx context.Context, req SessionSignalRequest, ip, userAgent string) error {
	if req.SessionID == "" {
		return fmt.Errorf("session_id is required")
	}
	if req.Project == "" {
		return fmt.Errorf("project is required")
	}

	project, err := s.resolveProject(ctx, req.Project)
	if err != nil {
		return err
	}

	switch req.Action {
	case "start":
		session := &domain.AnalyticsSession{
			SessionID:    req.SessionID,
			ProjectID:    project.ID,
			VisitorID:    req.VisitorID,
			PageURL:      req.PageURL,
			PageTitle:    req.PageTitle,
			Referrer:     req.Referrer,
			UTMSource:    req.UTMSource,
			UTMMedium:    req.UTMMedium,
			UTMCampaign:  req.UTMCampaign,
			UTMTerm:      req.UTMTerm,
			UTMContent:   req.UTMContent,
			DeviceType:   req.DeviceType,
			ScreenWidth:  req.ScreenWidth,
			ScreenHeight: req.ScreenHeight,
			Browser:      req.Browser,
			OS:           req.OS,
			IPAddress:    ip,
			UserAgent:    userAgent,
			StartedAt:    time.Now(),
		}
		return s.repo.UpsertSession(ctx, session)

	case "end":
		isBounce := req.Duration < 10 && req.MaxScrollDepth < 5
		return s.repo.UpdateSessionEnd(ctx, req.SessionID, req.Duration, req.MaxScrollDepth, isBounce, req.HasConversion)

	default:
		return fmt.Errorf("unknown session action: %s", req.Action)
	}
}

// GetOverview returns aggregated analytics for a project over a date range.
func (s *AnalyticsService) GetOverview(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) (*domain.AnalyticsOverview, error) {
	return s.repo.GetOverview(ctx, projectID, dateFrom, dateTo)
}

// ListSessions returns a paginated list of sessions for a project.
func (s *AnalyticsService) ListSessions(ctx context.Context, projectID string, filter repository.AnalyticsFilter, page, perPage int) ([]domain.AnalyticsSession, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	offset := (page - 1) * perPage

	return s.repo.GetSessionsByProject(ctx, projectID, filter, perPage, offset)
}

// GetSession retrieves a session and its events.
func (s *AnalyticsService) GetSession(ctx context.Context, sessionID string) (*domain.AnalyticsSession, []domain.AnalyticsEvent, error) {
	return s.repo.GetSessionWithEvents(ctx, sessionID)
}

// GetSectionAnalytics returns event aggregates grouped by section.
func (s *AnalyticsService) GetSectionAnalytics(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) ([]domain.SectionAnalytics, error) {
	return s.repo.GetSectionAnalytics(ctx, projectID, dateFrom, dateTo)
}

// GetExport builds a full export structure for a project.
func (s *AnalyticsService) GetExport(ctx context.Context, projectID string, dateFrom, dateTo *time.Time) (*domain.AnalyticsExport, error) {
	return s.repo.GetExportData(ctx, projectID, dateFrom, dateTo)
}

// RunAggregation computes daily aggregates for each day in the given range.
func (s *AnalyticsService) RunAggregation(ctx context.Context, projectID string, dateFrom, dateTo time.Time) error {
	for d := dateFrom; !d.After(dateTo); d = d.AddDate(0, 0, 1) {
		if err := s.repo.ComputeAggregate(ctx, projectID, d); err != nil {
			return fmt.Errorf("aggregation failed for %s: %w", d.Format("2006-01-02"), err)
		}
	}
	return nil
}

// EnsurePartitions creates partitions for the current month and the next 2 months.
func (s *AnalyticsService) EnsurePartitions(ctx context.Context) error {
	now := time.Now()
	for i := 0; i < 3; i++ {
		t := now.AddDate(0, i, 0)
		if err := s.repo.EnsurePartition(ctx, t.Year(), int(t.Month())); err != nil {
			return fmt.Errorf("ensuring partition for %d-%02d: %w", t.Year(), int(t.Month()), err)
		}
	}
	return nil
}
