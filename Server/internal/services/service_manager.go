package services

import (
	"context"
	"strings"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

const maxServicesPerUser = 50

// ServiceInput is what the user sends when adding or editing a service.
// Pointers mean "optional": nil = not provided.
type ServiceInput struct {
	Name               string `json:"name"`
	URL                string `json:"url"`
	MonitoringInterval *int   `json:"monitoring_interval"`
	TimeoutSeconds     *int   `json:"timeout_seconds"`
	FailureThreshold   *int   `json:"failure_threshold"`
	RecoveryThreshold  *int   `json:"recovery_threshold"`
	IsEnabled          *bool  `json:"is_enabled"`
}

// ServiceManager contains the business rules for monitored services.
type ServiceManager struct {
	services     *repositories.ServiceRepository
	healthChecks *repositories.HealthCheckRepository
	incidents    *repositories.IncidentRepository
	allowPrivate bool
}

func NewServiceManager(
	services *repositories.ServiceRepository,
	healthChecks *repositories.HealthCheckRepository,
	incidents *repositories.IncidentRepository,
	allowPrivate bool,
) *ServiceManager {
	return &ServiceManager{
		services:     services,
		healthChecks: healthChecks,
		incidents:    incidents,
		allowPrivate: allowPrivate,
	}
}

// Create adds a new service. Missing settings get the default values
// from the presentation: 60 s interval, 10 s timeout, 3 failures, 2 recoveries.
func (m *ServiceManager) Create(
	ctx context.Context,
	userID string,
	in ServiceInput,
) (*models.Service, error) {
	existing, err := m.services.GetServicesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(existing) >= maxServicesPerUser {
		return nil, ErrServiceLimit
	}

	svc := &models.Service{
		UserID:             userID,
		Name:               strings.TrimSpace(in.Name),
		URL:                strings.TrimSpace(in.URL),
		MonitoringInterval: valueOr(in.MonitoringInterval, 60),
		TimeoutSeconds:     valueOr(in.TimeoutSeconds, 10),
		FailureThreshold:   valueOr(in.FailureThreshold, 3),
		RecoveryThreshold:  valueOr(in.RecoveryThreshold, 2),
	}

	if err := m.validate(svc); err != nil {
		return nil, err
	}

	if err := m.services.CreateService(ctx, svc); err != nil {
		return nil, err
	}

	return svc, nil
}

// Update changes only the fields that were sent.
func (m *ServiceManager) Update(
	ctx context.Context,
	userID, serviceID string,
	in ServiceInput,
) (*models.Service, error) {
	svc, err := m.services.GetServiceByID(ctx, serviceID, userID)
	if err != nil {
		return nil, err
	}

	if strings.TrimSpace(in.Name) != "" {
		svc.Name = strings.TrimSpace(in.Name)
	}
	if strings.TrimSpace(in.URL) != "" {
		svc.URL = strings.TrimSpace(in.URL)
	}
	if in.MonitoringInterval != nil {
		svc.MonitoringInterval = *in.MonitoringInterval
	}
	if in.TimeoutSeconds != nil {
		svc.TimeoutSeconds = *in.TimeoutSeconds
	}
	if in.FailureThreshold != nil {
		svc.FailureThreshold = *in.FailureThreshold
	}
	if in.RecoveryThreshold != nil {
		svc.RecoveryThreshold = *in.RecoveryThreshold
	}
	if in.IsEnabled != nil {
		svc.IsEnabled = *in.IsEnabled
	}

	if err := m.validate(svc); err != nil {
		return nil, err
	}

	if err := m.services.UpdateService(ctx, svc); err != nil {
		return nil, err
	}

	return svc, nil
}

func (m *ServiceManager) List(ctx context.Context, userID string) ([]models.Service, error) {
	return m.services.GetServicesByUserID(ctx, userID)
}

func (m *ServiceManager) Get(ctx context.Context, userID, serviceID string) (*models.Service, error) {
	return m.services.GetServiceByID(ctx, serviceID, userID)
}

func (m *ServiceManager) Delete(ctx context.Context, userID, serviceID string) error {
	return m.services.DeleteService(ctx, serviceID, userID)
}

// GetHealthChecks returns the latest checks of one service.
// The ownership check (GetServiceByID with userID) stops users
// from reading other people's data.
func (m *ServiceManager) GetHealthChecks(
	ctx context.Context,
	userID, serviceID string,
	limit int,
) ([]models.HealthCheck, error) {
	if _, err := m.services.GetServiceByID(ctx, serviceID, userID); err != nil {
		return nil, err
	}
	return m.healthChecks.GetRecentHealthChecks(ctx, serviceID, limit)
}

// GetIncidents returns all incidents of one service.
func (m *ServiceManager) GetIncidents(
	ctx context.Context,
	userID, serviceID string,
) ([]models.Incident, error) {
	if _, err := m.services.GetServiceByID(ctx, serviceID, userID); err != nil {
		return nil, err
	}
	return m.incidents.GetIncidentsByServiceID(ctx, serviceID)
}

func (m *ServiceManager) validate(svc *models.Service) error {
	if len(svc.Name) < 1 || len(svc.Name) > 100 {
		return invalid("name is required (max 100 characters)")
	}
	if err := utils.ValidateServiceURL(svc.URL, m.allowPrivate); err != nil {
		return invalid(err.Error())
	}
	if svc.MonitoringInterval < 10 || svc.MonitoringInterval > 86400 {
		return invalid("monitoring interval must be between 10 and 86400 seconds")
	}
	if svc.TimeoutSeconds < 1 || svc.TimeoutSeconds > 60 {
		return invalid("timeout must be between 1 and 60 seconds")
	}
	if svc.TimeoutSeconds > svc.MonitoringInterval {
		return invalid("timeout cannot be longer than the monitoring interval")
	}
	if svc.FailureThreshold < 1 || svc.FailureThreshold > 10 {
		return invalid("failure threshold must be between 1 and 10")
	}
	if svc.RecoveryThreshold < 1 || svc.RecoveryThreshold > 10 {
		return invalid("recovery threshold must be between 1 and 10")
	}
	return nil
}

func valueOr(p *int, fallback int) int {
	if p == nil {
		return fallback
	}
	return *p
}
