package domain

import (
	"encoding/json"
	"time"
)

// Lead represents a captured lead from a landing page form.
type Lead struct {
	ID           string          `json:"id"`
	ProjectID    string          `json:"project_id"`
	FormName     string          `json:"form_name,omitempty"`
	Name         string          `json:"name"`
	Phone        string          `json:"phone"`
	CustomFields json.RawMessage `json:"custom_fields,omitempty"`
	UTMSource    string          `json:"utm_source,omitempty"`
	UTMMedium    string          `json:"utm_medium,omitempty"`
	UTMCampaign  string          `json:"utm_campaign,omitempty"`
	UTMTerm      string          `json:"utm_term,omitempty"`
	UTMContent   string          `json:"utm_content,omitempty"`
	IPAddress    string          `json:"-"`
	UserAgent    string          `json:"-"`
	CreatedAt    time.Time       `json:"created_at"`
}
