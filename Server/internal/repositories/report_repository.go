package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepository struct {
	DB *pgxpool.Pool
}

func NewReportRepository(db *pgxpool.Pool) *ReportRepository {
	return &ReportRepository{DB: db}
}

// GetDueRecipients finds users who have email reports enabled and are due now.
func (r *ReportRepository) GetDueRecipients(ctx context.Context) ([]models.EmailReportRecipient, error) {
	query := `
		SELECT u.id, u.name, u.email, us.report_frequency
		FROM user_settings us
		JOIN users u ON u.id = us.user_id
		WHERE us.email_notifications_enabled = TRUE
		  AND us.report_frequency IN ('DAILY', 'WEEKLY')
		  AND (
		        us.last_report_sent_at IS NULL
		        OR (us.report_frequency = 'DAILY'  AND us.last_report_sent_at <= NOW() - INTERVAL '24 hours')
		        OR (us.report_frequency = 'WEEKLY' AND us.last_report_sent_at <= NOW() - INTERVAL '7 days')
		      )
		  AND EXISTS (SELECT 1 FROM services s WHERE s.user_id = u.id)
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query due report recipients: %w", err)
	}
	defer rows.Close()

	out := make([]models.EmailReportRecipient, 0)
	for rows.Next() {
		var rec models.EmailReportRecipient
		if err := rows.Scan(&rec.UserID, &rec.UserName, &rec.UserEmail, &rec.ReportFrequency); err != nil {
			return nil, fmt.Errorf("failed to scan recipient: %w", err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// GetUserServiceStats aggregates uptime, latency, incidents, and latest ML prediction per service.
func (r *ReportRepository) GetUserServiceStats(
	ctx context.Context,
	userID string,
	since time.Time,
) ([]models.ServiceReportRow, error) {
	query := `
		SELECT
			s.id,
			s.name,
			s.url,
			s.current_status,
			COUNT(hc.id)::int AS total_checks,
			COUNT(hc.id) FILTER (WHERE hc.status = 'UP')::int AS up_checks,
			COALESCE(AVG(hc.response_time_ms) FILTER (WHERE hc.status = 'UP'), 0)::float8 AS avg_ms,
			COALESCE(MAX(hc.response_time_ms) FILTER (WHERE hc.status = 'UP'), 0)::float8 AS max_ms,
			(SELECT COUNT(*)::int FROM incidents i
			 WHERE i.service_id = s.id AND i.started_at >= $2) AS incidents_count,
			ml.risk_level,
			ml.failure_probability,
			ml.anomaly_count,
			ml.latency_trend,
			ml.predicted_next_ms
		FROM services s
		LEFT JOIN health_checks hc
			ON hc.service_id = s.id AND hc.checked_at >= $2
		LEFT JOIN LATERAL (
			SELECT risk_level, failure_probability, anomaly_count, latency_trend, predicted_next_ms
			FROM ml_predictions
			WHERE service_id = s.id
			ORDER BY created_at DESC
			LIMIT 1
		) ml ON TRUE
		WHERE s.user_id = $1
		GROUP BY s.id, ml.risk_level, ml.failure_probability, ml.anomaly_count, ml.latency_trend, ml.predicted_next_ms
		ORDER BY s.name ASC
	`

	rows, err := r.DB.Query(ctx, query, userID, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get service report stats: %w", err)
	}
	defer rows.Close()

	out := make([]models.ServiceReportRow, 0)
	for rows.Next() {
		var row models.ServiceReportRow
		if err := rows.Scan(
			&row.ServiceID, &row.ServiceName, &row.ServiceURL, &row.CurrentStatus,
			&row.TotalChecks, &row.UpChecks, &row.AvgResponseMs, &row.MaxResponseMs,
			&row.IncidentsCount,
			&row.MLRiskLevel, &row.MLFailureProb, &row.MLAnomalyCount,
			&row.MLLatencyTrend, &row.MLPredictedNextMs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan service report row: %w", err)
		}
		if row.TotalChecks > 0 {
			row.UptimePercent = (float64(row.UpChecks) / float64(row.TotalChecks)) * 100.0
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *ReportRepository) MarkReportSent(ctx context.Context, userID string) error {
	_, err := r.DB.Exec(ctx,
		`UPDATE user_settings SET last_report_sent_at = NOW(), updated_at = NOW() WHERE user_id = $1`,
		userID)
	return err
}

func (r *ReportRepository) LogReport(
	ctx context.Context,
	userID, period, status string,
	serviceCount int,
	errMsg *string,
) error {
	_, err := r.DB.Exec(ctx, `
		INSERT INTO email_reports (user_id, period, status, service_count, error_message)
		VALUES ($1, $2, $3, $4, $5)
	`, userID, period, status, serviceCount, errMsg)
	return err
}

func (r *ReportRepository) GetUserBasicInfo(ctx context.Context, userID string) (name, email string, err error) {
	err = r.DB.QueryRow(ctx, `SELECT name, email FROM users WHERE id = $1`, userID).Scan(&name, &email)
	return name, email, err
}