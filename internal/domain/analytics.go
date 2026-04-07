package domain

import (
	"encoding/json"
	"time"
)

// Analytics event type constants.
const (
	EventTypePageview       = "pageview"
	EventTypeScroll         = "scroll"
	EventTypeClick          = "click"
	EventTypeHover          = "hover"
	EventTypeFormSubmit     = "form_submit"
	EventTypeFormFocus      = "form_focus"
	EventTypeCopy           = "copy"
	EventTypeSectionView    = "section_view"
	EventTypeRageClick      = "rage_click"
	EventTypeEngagementTime = "engagement_time"
)

// AnalyticsSession represents a user visit session on a landing page.
type AnalyticsSession struct {
	ID              string     `json:"id"`
	ProjectID       string     `json:"project_id"`
	SessionID       string     `json:"session_id"`
	VisitorID       string     `json:"visitor_id"`
	PageURL         string     `json:"page_url"`
	PageTitle       string     `json:"page_title,omitempty"`
	Referrer        string     `json:"referrer,omitempty"`
	UTMSource       string     `json:"utm_source,omitempty"`
	UTMMedium       string     `json:"utm_medium,omitempty"`
	UTMCampaign     string     `json:"utm_campaign,omitempty"`
	UTMTerm         string     `json:"utm_term,omitempty"`
	UTMContent      string     `json:"utm_content,omitempty"`
	DeviceType      string     `json:"device_type,omitempty"`
	ScreenWidth     int        `json:"screen_width,omitempty"`
	ScreenHeight    int        `json:"screen_height,omitempty"`
	Browser         string     `json:"browser,omitempty"`
	OS              string     `json:"os,omitempty"`
	IPAddress       string     `json:"-"`
	UserAgent       string     `json:"-"`
	StartedAt       time.Time  `json:"started_at"`
	EndedAt         *time.Time `json:"ended_at,omitempty"`
	DurationSeconds int        `json:"duration_seconds"`
	MaxScrollDepth  int        `json:"max_scroll_depth"`
	IsBounce        bool       `json:"is_bounce"`
	HasConversion   bool       `json:"has_conversion"`
	CreatedAt       time.Time  `json:"created_at"`
}

// AnalyticsEvent represents a single user interaction event on a landing page.
type AnalyticsEvent struct {
	ID              int64           `json:"id"`
	ProjectID       string          `json:"project_id"`
	SessionID       string          `json:"session_id"`
	EventType       string          `json:"event_type"`
	Timestamp       time.Time       `json:"timestamp"`
	ElementSelector string          `json:"element_selector,omitempty"`
	ElementTag      string          `json:"element_tag,omitempty"`
	ElementID       string          `json:"element_id,omitempty"`
	ElementClasses  string          `json:"element_classes,omitempty"`
	ElementText     string          `json:"element_text,omitempty"`
	SectionName     string          `json:"section_name,omitempty"`
	EventData       json.RawMessage `json:"event_data,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// SessionAggregate represents daily aggregated analytics for a project.
type SessionAggregate struct {
	ID                 string          `json:"id"`
	ProjectID          string          `json:"project_id"`
	Date               time.Time       `json:"date"`
	TotalSessions      int             `json:"total_sessions"`
	TotalPageviews     int             `json:"total_pageviews"`
	AvgDurationSeconds float64         `json:"avg_duration_seconds"`
	AvgScrollDepth     float64         `json:"avg_scroll_depth"`
	BounceRate         float64         `json:"bounce_rate"`
	ConversionRate     float64         `json:"conversion_rate"`
	TopSections        json.RawMessage `json:"top_sections"`
	TopClickedElements json.RawMessage `json:"top_clicked_elements"`
	RageClickElements  json.RawMessage `json:"rage_click_elements"`
	DropOffSections    json.RawMessage `json:"drop_off_sections"`
	DeviceBreakdown    json.RawMessage `json:"device_breakdown"`
	CreatedAt          time.Time       `json:"created_at"`
}

// AnalyticsOverview is the response model for the dashboard (aggregated metrics for a period).
type AnalyticsOverview struct {
	TotalSessions      int     `json:"total_sessions"`
	TotalPageviews     int     `json:"total_pageviews"`
	AvgDurationSeconds float64 `json:"avg_duration_seconds"`
	AvgScrollDepth     float64 `json:"avg_scroll_depth"`
	BounceRate         float64 `json:"bounce_rate"`
	ConversionRate     float64 `json:"conversion_rate"`
}

// SectionAnalytics represents engagement analytics for a single page section.
type SectionAnalytics struct {
	Name            string           `json:"name"`
	ViewRate        float64          `json:"view_rate"`
	AvgViewDuration float64          `json:"avg_view_duration"`
	ClickRate       float64          `json:"click_rate"`
	TopClicks       []ClickedElement `json:"top_clicks"`
}

// ClickedElement represents a clicked element with its frequency.
type ClickedElement struct {
	Selector string `json:"selector"`
	Text     string `json:"text"`
	Count    int    `json:"count"`
}

// FrictionPoint represents a problematic UI element (rage clicks, drop-offs, low engagement).
type FrictionPoint struct {
	Type     string `json:"type"`
	Selector string `json:"selector"`
	Text     string `json:"text"`
	Count    int    `json:"count"`
}

// FunnelStep represents a step in the section view funnel.
type FunnelStep struct {
	Section  string  `json:"section"`
	ViewRate float64 `json:"view_rate"`
}

// AnalyticsExport is the full export payload for AI analysis.
type AnalyticsExport struct {
	Project         string             `json:"project"`
	Period          ExportPeriod       `json:"period"`
	Summary         AnalyticsOverview  `json:"summary"`
	Funnel          []FunnelStep       `json:"funnel"`
	Sections        []SectionAnalytics `json:"sections"`
	FrictionPoints  []FrictionPoint    `json:"friction_points"`
	DeviceBreakdown map[string]int     `json:"device_breakdown"`
}

// ExportPeriod represents the date range for an analytics export.
type ExportPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}
