package models

import "time"

type EmailReportRecipient struct {
	UserID          string
	UserName        string
	UserEmail       string
	ReportFrequency string // DAILY | WEEKLY
}

type ServiceReportRow struct {
	ServiceID          string
	ServiceName        string
	ServiceURL         string
	CurrentStatus      string
	TotalChecks        int
	UpChecks           int
	UptimePercent      float64
	AvgResponseMs      float64
	MaxResponseMs      float64
	IncidentsCount     int
	MLRiskLevel        *string
	MLFailureProb      *float64
	MLAnomalyCount     *int
	MLLatencyTrend     *string
	MLPredictedNextMs  *float64
}

type EmailReportLog struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	Period       string    `json:"period"` // DAILY | WEEKLY | TEST
	Status       string    `json:"status"` // SENT | FAILED
	ServiceCount int       `json:"service_count"`
	ErrorMessage *string   `json:"error_message"`
	SentAt       time.Time `json:"sent_at"`
}