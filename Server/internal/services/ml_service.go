package services

import (
	"context"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/mlclient"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

type MLService struct {
	services     *repositories.ServiceRepository
	healthChecks *repositories.HealthCheckRepository
	predictions  *repositories.MLPredictionRepository
	client       *mlclient.Client
}

func NewMLService(
	services *repositories.ServiceRepository,
	healthChecks *repositories.HealthCheckRepository,
	predictions *repositories.MLPredictionRepository,
	client *mlclient.Client,
) *MLService {
	return &MLService{
		services:     services,
		healthChecks: healthChecks,
		predictions:  predictions,
		client:       client,
	}
}

func (s *MLService) Health(ctx context.Context) error {
	return s.client.Health(ctx)
}

func (s *MLService) GetInsights(
	ctx context.Context,
	userID, serviceID string,
	limit int,
) (*models.MLInsights, error) {
	// Enforces ownership check: another user gets 404.
	svc, err := s.services.GetServiceByID(ctx, serviceID, userID)
	if err != nil {
		return nil, err
	}

	checks, err := s.healthChecks.GetRecentHealthChecks(ctx, serviceID, limit)
	if err != nil {
		return nil, err
	}

	insights, err := s.client.Analyze(ctx, svc, checks)
	if err != nil {
		return nil, err
	}

	// Best-effort snapshot persistence so you have historical ML records in Postgres.
	if insights.Status == "OK" {
		reasons := insights.Reasons
		if reasons == nil {
			reasons = []string{}
		}
		_ = s.predictions.Create(ctx, &models.MLPredictionRecord{
			ServiceID:          svc.ID,
			Status:             insights.Status,
			SampleCount:        insights.SampleCount,
			AnomalyCount:       insights.AnomalyCount,
			FailureProbability: insights.FailureProbability,
			RiskLevel:          insights.RiskLevel,
			PredictedNextMs:    insights.PredictedNextMs,
			LatencyTrend:       insights.LatencyTrend,
			ModelVersion:       insights.ModelVersion,
			Reasons:            reasons,
		})
	}

	return insights, nil
}

func (s *MLService) GetHistory(
	ctx context.Context,
	userID, serviceID string,
) ([]models.MLPredictionRecord, error) {
	if _, err := s.services.GetServiceByID(ctx, serviceID, userID); err != nil {
		return nil, err
	}
	return s.predictions.GetRecentByServiceID(ctx, serviceID, 30)
}