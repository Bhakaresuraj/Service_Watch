package models

import "time"

type Incident struct {
	ID          string     `json:"id"`
	ServiceID   string     `json:"service_id"`
	Status      string     `json:"status"`
	StartedAt   time.Time  `json:"started_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// IncidentDetail is an incident together with the service it belongs to.
// It is used by list pages where we want to show the service name.
type IncidentDetail struct {
	Incident
	ServiceName string `json:"service_name"`
	ServiceURL  string `json:"service_url"`
}
