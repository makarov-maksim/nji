package domain

import "time"

type Domain struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Domain    string    `json:"domain"`
	IsPrimary bool      `json:"is_primary"`
	SSLStatus string    `json:"ssl_status"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	SSLStatusPending = "pending"
	SSLStatusActive  = "active"
	SSLStatusError   = "error"
)
