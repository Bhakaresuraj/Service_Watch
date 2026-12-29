package services

import (
	"context"
	"errors"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

// SettingsService manages alert preferences.
type SettingsService struct {
	settings *repositories.UserSettingsRepository
}

func NewSettingsService(settings *repositories.UserSettingsRepository) *SettingsService {
	return &SettingsService{settings: settings}
}

// Get returns the user's settings, creating defaults if none exist.
func (s *SettingsService) Get(ctx context.Context, userID string) (*models.UserSettings, error) {
	settings, err := s.settings.GetUserSettingsByUserID(ctx, userID)
	if errors.Is(err, repositories.ErrUserSettingsNotFound) {
		settings = &models.UserSettings{UserID: userID}
		if err := s.settings.CreateUserSettings(ctx, settings); err != nil {
			return nil, err
		}
		return settings, nil
	}
	return settings, err
}

// Update saves new alert preferences.
func (s *SettingsService) Update(
	ctx context.Context,
	userID string,
	email, down, recovery, mlAlerts bool,
	reportFrequency string,
) (*models.UserSettings, error) {
	if reportFrequency == "" {
		reportFrequency = "WEEKLY"
	}
	if reportFrequency != "OFF" && reportFrequency != "DAILY" && reportFrequency != "WEEKLY" {
		return nil, invalid("report frequency must be OFF, DAILY, or WEEKLY")
	}

	settings, err := s.Get(ctx, userID)
	if err != nil {
		return nil, err
	}

	settings.EmailNotificationsEnabled = email
	settings.DownAlertsEnabled = down
	settings.RecoveryAlertsEnabled = recovery
	settings.MLAlertsEnabled = mlAlerts
	settings.ReportFrequency = reportFrequency

	if err := s.settings.UpdateUserSettings(ctx, settings); err != nil {
		return nil, err
	}
	return settings, nil
}