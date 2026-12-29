package repositories

import (
	"context"
	"fmt"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MLPredictionRepository struct {
	DB *pgxpool.Pool
}

func NewMLPredictionRepository(db *pgxpool.Pool) *MLPredictionRepository {
	return &MLPredictionRepository{DB: db}
}

func (r *MLPredictionRepository) Create(ctx context.Context, p *models.MLPredictionRecord) error {
	query := `
		INSERT INTO ml_predictions (
			service_id, status, sample_count, anomaly_count,
			failure_probability, risk_level, predicted_next_ms,
			latency_trend, model_version, reasons
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`
	err := r.DB.QueryRow(
		ctx, query,
		p.ServiceID, p.Status, p.SampleCount, p.AnomalyCount,
		p.FailureProbability, p.RiskLevel, p.PredictedNextMs,
		p.LatencyTrend, p.ModelVersion, p.Reasons,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to save ml prediction: %w", err)
	}
	return nil
}

func (r *MLPredictionRepository) GetRecentByServiceID(
	ctx context.Context,
	serviceID string,
	limit int,
) ([]models.MLPredictionRecord, error) {
	query := `
		SELECT id, service_id, status, sample_count, anomaly_count,
		       failure_probability, risk_level, predicted_next_ms,
		       latency_trend, model_version, reasons, created_at
		FROM ml_predictions
		WHERE service_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	rows, err := r.DB.Query(ctx, query, serviceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query ml predictions: %w", err)
	}
	defer rows.Close()

	out := make([]models.MLPredictionRecord, 0)
	for rows.Next() {
		var rec models.MLPredictionRecord
		if err := rows.Scan(
			&rec.ID, &rec.ServiceID, &rec.Status, &rec.SampleCount, &rec.AnomalyCount,
			&rec.FailureProbability, &rec.RiskLevel, &rec.PredictedNextMs,
			&rec.LatencyTrend, &rec.ModelVersion, &rec.Reasons, &rec.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan ml prediction: %w", err)
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}