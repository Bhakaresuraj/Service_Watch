package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrServiceNotFound = errors.New("service not found")

type ServiceRepository struct {
	DB *pgxpool.Pool
}

func NewServiceRepository(db *pgxpool.Pool) *ServiceRepository {
	return &ServiceRepository{
		DB: db,
	}
}

func (r *ServiceRepository) CreateService(ctx context.Context, service *models.Service) error {
	query := `
        INSERT INTO services (
            user_id,
            name,
            url,
            monitoring_interval,
            timeout_seconds,
            failure_threshold,
            recovery_threshold
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id, current_status, is_enabled, created_at, updated_at
    `

	err := r.DB.QueryRow(
		ctx,
		query,
		service.UserID,
		service.Name,
		service.URL,
		service.MonitoringInterval,
		service.TimeoutSeconds,
		service.FailureThreshold,
		service.RecoveryThreshold,
	).Scan(
		&service.ID,
		&service.CurrentStatus,
		&service.IsEnabled,
		&service.CreatedAt,
		&service.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	return nil
}
func (r *ServiceRepository) GetServiceByID(
	ctx context.Context,
	serviceID string,
	userID string,
) (*models.Service, error) {

	service := &models.Service{}

	query := `
        SELECT
            id,
            user_id,
            name,
            url,
            monitoring_interval,
            timeout_seconds,
            failure_threshold,
            recovery_threshold,
            current_status,
            is_enabled,
            last_checked_at,
            created_at,
            updated_at,
            (SELECT hc.response_time_ms FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1),
            (SELECT hc.http_status_code FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1),
            (SELECT hc.error_message FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1)
        FROM services
        WHERE id = $1 AND user_id = $2
    `

	err := r.DB.QueryRow(ctx, query, serviceID, userID).Scan(
		&service.ID,
		&service.UserID,
		&service.Name,
		&service.URL,
		&service.MonitoringInterval,
		&service.TimeoutSeconds,
		&service.FailureThreshold,
		&service.RecoveryThreshold,
		&service.CurrentStatus,
		&service.IsEnabled,
		&service.LastCheckedAt,
		&service.CreatedAt,
		&service.UpdatedAt,
		&service.LastResponseMs,
		&service.LastStatusCode,
		&service.LastError,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrServiceNotFound
		}

		return nil, fmt.Errorf("failed to get service by ID: %w", err)
	}

	return service, nil
}
func (r *ServiceRepository) GetServicesByUserID(
	ctx context.Context,
	userID string,
) ([]models.Service, error) {

	query := `
        SELECT
            id,
            user_id,
            name,
            url,
            monitoring_interval,
            timeout_seconds,
            failure_threshold,
            recovery_threshold,
            current_status,
            is_enabled,
            last_checked_at,
            created_at,
            updated_at,
            (SELECT hc.response_time_ms FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1),
            (SELECT hc.http_status_code FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1),
            (SELECT hc.error_message FROM health_checks hc
              WHERE hc.service_id = services.id ORDER BY hc.checked_at DESC LIMIT 1)
        FROM services
        WHERE user_id = $1
        ORDER BY created_at DESC
    `

	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get services by user ID: %w", err)
	}

	defer rows.Close()

	services := make([]models.Service, 0)

	for rows.Next() {
		var service models.Service

		err := rows.Scan(
			&service.ID,
			&service.UserID,
			&service.Name,
			&service.URL,
			&service.MonitoringInterval,
			&service.TimeoutSeconds,
			&service.FailureThreshold,
			&service.RecoveryThreshold,
			&service.CurrentStatus,
			&service.IsEnabled,
			&service.LastCheckedAt,
			&service.CreatedAt,
			&service.UpdatedAt,
			&service.LastResponseMs,
			&service.LastStatusCode,
			&service.LastError,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan service: %w", err)
		}

		services = append(services, service)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating services: %w", err)
	}

	return services, nil
}
func (r *ServiceRepository) UpdateService(
	ctx context.Context,
	service *models.Service,
) error {

	query := `
        UPDATE services
        SET
            name = $1,
            url = $2,
            monitoring_interval = $3,
            timeout_seconds = $4,
            failure_threshold = $5,
            recovery_threshold = $6,
            is_enabled = $7,
            updated_at = NOW()
        WHERE id = $8 AND user_id = $9
        RETURNING updated_at
    `

	err := r.DB.QueryRow(
		ctx,
		query,
		service.Name,
		service.URL,
		service.MonitoringInterval,
		service.TimeoutSeconds,
		service.FailureThreshold,
		service.RecoveryThreshold,
		service.IsEnabled,
		service.ID,
		service.UserID,
	).Scan(&service.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrServiceNotFound
		}

		return fmt.Errorf("failed to update service: %w", err)
	}

	return nil
}
func (r *ServiceRepository) DeleteService(
	ctx context.Context,
	serviceID string,
	userID string,
) error {

	query := `
        DELETE FROM services
        WHERE id = $1 AND user_id = $2
    `

	result, err := r.DB.Exec(ctx, query, serviceID, userID)
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrServiceNotFound
	}

	return nil
}

// serviceColumns is the column list used by the monitoring queries below.
const serviceColumns = `
	id, user_id, name, url, monitoring_interval, timeout_seconds,
	failure_threshold, recovery_threshold, current_status, is_enabled,
	last_checked_at, created_at, updated_at`

// GetDueServices returns enabled services whose next check time has arrived.
// A service that was never checked (last_checked_at IS NULL) is always due.
func (r *ServiceRepository) GetDueServices(
	ctx context.Context,
) ([]models.Service, error) {
	query := `
		SELECT ` + serviceColumns + `
		FROM services
		WHERE is_enabled = TRUE
		  AND (
		        last_checked_at IS NULL
		        OR last_checked_at + (monitoring_interval * INTERVAL '1 second') <= NOW()
		      )
		ORDER BY last_checked_at ASC NULLS FIRST
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get due services: %w", err)
	}
	defer rows.Close()

	services := make([]models.Service, 0)

	for rows.Next() {
		var s models.Service

		if err := rows.Scan(
			&s.ID, &s.UserID, &s.Name, &s.URL, &s.MonitoringInterval,
			&s.TimeoutSeconds, &s.FailureThreshold, &s.RecoveryThreshold,
			&s.CurrentStatus, &s.IsEnabled, &s.LastCheckedAt,
			&s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan due service: %w", err)
		}

		services = append(services, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating due services: %w", err)
	}

	return services, nil
}

// UpdateCheckResult stores the new status and the time of the latest check.
func (r *ServiceRepository) UpdateCheckResult(
	ctx context.Context,
	serviceID string,
	status string,
	checkedAt time.Time,
) error {
	query := `
		UPDATE services
		SET current_status = $2,
		    last_checked_at = $3,
		    updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.DB.Exec(ctx, query, serviceID, status, checkedAt)
	if err != nil {
		return fmt.Errorf("failed to update check result: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrServiceNotFound
	}

	return nil
}

// CountByStatus returns how many services a user has in each status.
func (r *ServiceRepository) CountByStatus(
	ctx context.Context,
	userID string,
) (map[string]int, error) {
	query := `
		SELECT current_status, COUNT(*)
		FROM services
		WHERE user_id = $1
		GROUP BY current_status
	`

	rows, err := r.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to count services: %w", err)
	}
	defer rows.Close()

	counts := map[string]int{}

	for rows.Next() {
		var status string
		var count int

		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("failed to scan service count: %w", err)
		}

		counts[status] = count
	}

	return counts, rows.Err()
}
