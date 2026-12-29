package models

import "time"

type Notification struct {
	ID           string     `json:"id"`
	IncidentID   string     `json:"incident_id"`
	UserID       string     `json:"user_id"`
	Type         string     `json:"type"`
	Status       string     `json:"status"`
	RetryCount   int        `json:"retry_count"`
	MaxRetries   int        `json:"max_retries"`
	NextRetryAt  *time.Time `json:"next_retry_at"`
	SentAt       *time.Time `json:"sent_at"`
	ErrorMessage *string    `json:"error_message"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// NotificationDetail is a notification plus the service name (for the UI).
type NotificationDetail struct {
	Notification
	ServiceName string `json:"service_name"`
}

// NotificationEmailData has everything needed to write a rich alert email.
type NotificationEmailData struct {
	NotificationID string
	Type           string // DOWN or RECOVERY
	UserName       string
	UserEmail      string
	ServiceName    string
	ServiceURL     string
	IncidentStart  time.Time
	IncidentEnd    *time.Time
	Description    *string

	// Latest health check info (optional)
	LastStatusCode *int
	LastResponseMs *int64
	LastError      *string

	// Latest ML prediction snapshot (optional)
	MLRiskLevel          *string
	MLFailureProbability *float64
	MLAnomalyCount       *int
	MLLatencyTrend       *string
}