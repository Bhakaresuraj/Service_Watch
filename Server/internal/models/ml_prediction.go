package models

import "time"

type AnomalyPoint struct {
	HealthCheckID  string    `json:"health_check_id"`
	CheckedAt      time.Time `json:"checked_at"`
	ResponseTimeMs float64   `json:"response_time_ms"`
	AnomalyScore   float64   `json:"anomaly_score"`
	Reason         string    `json:"reason"`
}

type MLInsights struct {
	ServiceID          string         `json:"service_id"`
	Status             string         `json:"status"` // OK | INSUFFICIENT_DATA
	SampleCount        int            `json:"sample_count"`
	AnomalyCount       int            `json:"anomaly_count"`
	Anomalies          []AnomalyPoint `json:"anomalies"`
	FailureProbability float64        `json:"failure_probability"`
	RiskLevel          string         `json:"risk_level"` // LOW | MEDIUM | HIGH
	PredictedNextMs    *float64       `json:"predicted_next_ms"`
	LatencyTrend       string         `json:"latency_trend"` // IMPROVING | STABLE | DEGRADING | UNKNOWN
	BaselineAvgMs      *float64       `json:"baseline_avg_ms"`
	Reasons            []string       `json:"reasons"`
	ModelVersion       string         `json:"model_version"`
}

type MLPredictionRecord struct {
	ID                 string    `json:"id"`
	ServiceID          string    `json:"service_id"`
	Status             string    `json:"status"`
	SampleCount        int       `json:"sample_count"`
	AnomalyCount       int       `json:"anomaly_count"`
	FailureProbability float64   `json:"failure_probability"`
	RiskLevel          string    `json:"risk_level"`
	PredictedNextMs    *float64  `json:"predicted_next_ms"`
	LatencyTrend       string    `json:"latency_trend"`
	ModelVersion       string    `json:"model_version"`
	Reasons            []string  `json:"reasons"`
	CreatedAt          time.Time `json:"created_at"`
}