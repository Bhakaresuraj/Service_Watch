package services

import (
	"context"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

// DashboardService builds the read-only views: summary, incidents, alerts.
type DashboardService struct {
	services      *repositories.ServiceRepository
	healthChecks  *repositories.HealthCheckRepository
	incidents     *repositories.IncidentRepository
	notifications *repositories.NotificationRepository
}

func NewDashboardService(
	services *repositories.ServiceRepository,
	healthChecks *repositories.HealthCheckRepository,
	incidents *repositories.IncidentRepository,
	notifications *repositories.NotificationRepository,
) *DashboardService {
	return &DashboardService{
		services:      services,
		healthChecks:  healthChecks,
		incidents:     incidents,
		notifications: notifications,
	}
}

// GetStats returns the numbers for the four dashboard cards.
func (d *DashboardService) GetStats(ctx context.Context, userID string) (*models.DashboardStats, error) {
	counts, err := d.services.CountByStatus(ctx, userID)
	if err != nil {
		return nil, err
	}

	avg, err := d.healthChecks.AverageResponseTime(ctx, userID, time.Now().Add(-1*time.Hour))
	if err != nil {
		return nil, err
	}

	open, err := d.incidents.CountOpenIncidentsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	stats := &models.DashboardStats{
		UpServices:      counts["UP"],
		DownServices:    counts["DOWN"],
		UnknownServices: counts["UNKNOWN"],
		OpenIncidents:   open,
		AvgResponseMs:   avg,
	}
	stats.TotalServices = stats.UpServices + stats.DownServices + stats.UnknownServices

	return stats, nil
}

// ListIncidents returns incidents of all the user's services.
func (d *DashboardService) ListIncidents(
	ctx context.Context,
	userID, status string,
) ([]models.IncidentDetail, error) {
	if status != "" && status != "OPEN" && status != "RESOLVED" {
		return nil, invalid("status must be OPEN or RESOLVED")
	}
	return d.incidents.GetIncidentsByUserID(ctx, userID, status, 100)
}

// ListNotifications returns the latest alerts sent to the user.
func (d *DashboardService) ListNotifications(
	ctx context.Context,
	userID string,
) ([]models.NotificationDetail, error) {
	return d.notifications.GetNotificationsByUserID(ctx, userID, 50)
}
