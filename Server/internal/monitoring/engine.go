package monitoring

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

// Engine is the Monitoring Engine from the architecture diagram:
//
//	Scheduler  ->  job queue  ->  worker pool (goroutines)  ->  database
type Engine struct {
	services      *repositories.ServiceRepository
	healthChecks  *repositories.HealthCheckRepository
	incidents     *repositories.IncidentRepository
	notifications *repositories.NotificationRepository
	settings      *repositories.UserSettingsRepository
	checker       *Checker

	workers       int
	tickEvery     time.Duration
	retentionDays int

	mu       sync.Mutex
	inFlight map[string]bool // service IDs that are being checked right now
}

type EngineConfig struct {
	Workers          int
	SchedulerSeconds int
	RetentionDays    int
}

func NewEngine(
	services *repositories.ServiceRepository,
	healthChecks *repositories.HealthCheckRepository,
	incidents *repositories.IncidentRepository,
	notifications *repositories.NotificationRepository,
	settings *repositories.UserSettingsRepository,
	checker *Checker,
	cfg EngineConfig,
) *Engine {
	return &Engine{
		services:      services,
		healthChecks:  healthChecks,
		incidents:     incidents,
		notifications: notifications,
		settings:      settings,
		checker:       checker,
		workers:       cfg.Workers,
		tickEvery:     time.Duration(cfg.SchedulerSeconds) * time.Second,
		retentionDays: cfg.RetentionDays,
		inFlight:      make(map[string]bool),
	}
}

// Run starts the scheduler and the worker pool. It blocks until ctx is cancelled.
func (e *Engine) Run(ctx context.Context) {
	// The queue is a buffered channel. A full queue simply means
	// "wait for the next tick", so memory use stays bounded.
	jobs := make(chan models.Service, e.workers*2)

	// 1) Start a fixed number of workers (the "bounded worker pool").
	var wg sync.WaitGroup
	for i := 1; i <= e.workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for svc := range jobs {
				e.process(ctx, svc)
				e.finish(svc.ID)
			}
		}(i)
	}

	log.Printf("monitoring engine started (%d workers, scheduler every %s)", e.workers, e.tickEvery)

	// 2) The scheduler: every tick, find due services and queue them.
	ticker := time.NewTicker(e.tickEvery)
	defer ticker.Stop()

	cleanup := time.NewTicker(6 * time.Hour)
	defer cleanup.Stop()

	e.schedule(ctx, jobs) // run once immediately at startup

loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-ticker.C:
			e.schedule(ctx, jobs)
		case <-cleanup.C:
			e.deleteOldHistory(ctx)
		}
	}

	// 3) Shutdown: stop accepting jobs and wait for running checks to end.
	close(jobs)
	wg.Wait()
	log.Println("monitoring engine stopped")
}

// schedule loads due services and puts them on the queue.
func (e *Engine) schedule(ctx context.Context, jobs chan<- models.Service) {
	due, err := e.services.GetDueServices(ctx)
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("scheduler: %v", err)
		}
		return
	}

	for _, svc := range due {
		if !e.start(svc.ID) {
			continue // already being checked
		}

		select {
		case jobs <- svc:
		default:
			// Queue is full. Try again on the next tick.
			e.finish(svc.ID)
		}
	}
}

// process runs one full check for one service (steps 3-6 of the algorithm).
func (e *Engine) process(ctx context.Context, svc models.Service) {
	checkedAt := time.Now()

	// Step 3: send the HTTP request.
	result := e.checker.Check(ctx, svc)

	// If we are shutting down, the request was cancelled by us.
	// That is not a real failure, so do not record it.
	if ctx.Err() != nil {
		return
	}

	// Step 4: save the health-check record.
	hc := &models.HealthCheck{
		ServiceID:      svc.ID,
		Status:         result.Status,
		HTTPStatusCode: result.HTTPStatusCode,
		ResponseTimeMs: &result.ResponseTimeMs,
		CheckedAt:      checkedAt,
	}
	if result.ErrorMessage != "" {
		hc.ErrorMessage = &result.ErrorMessage
	}

	// Use a fresh context so a shutdown signal does not leave a check half-saved.
	dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()

	if err := e.healthChecks.CreateHealthCheck(dbCtx, hc); err != nil {
		log.Printf("[%s] could not save health check: %v", svc.Name, err)
		return // service was probably deleted meanwhile
	}

	// Step 5: look at the latest results and decide the new status.
	need := max(svc.FailureThreshold, svc.RecoveryThreshold)
	recent, err := e.healthChecks.GetRecentHealthChecks(dbCtx, svc.ID, need)
	if err != nil {
		log.Printf("[%s] could not load history: %v", svc.Name, err)
		return
	}

	statuses := make([]string, len(recent))
	for i, r := range recent {
		statuses[i] = r.Status
	}

	newStatus := Evaluate(svc.CurrentStatus, svc.FailureThreshold, svc.RecoveryThreshold, statuses)

	if err := e.services.UpdateCheckResult(dbCtx, svc.ID, newStatus, checkedAt); err != nil {
		log.Printf("[%s] could not update status: %v", svc.Name, err)
		return
	}

	// Step 6: create or resolve incidents when the status changed.
	if newStatus != svc.CurrentStatus {
		log.Printf("[%s] status changed: %s -> %s", svc.Name, svc.CurrentStatus, newStatus)

		switch {
		case newStatus == "DOWN":
			e.openIncident(dbCtx, svc, result)
		case newStatus == "UP" && svc.CurrentStatus == "DOWN":
			e.resolveIncident(dbCtx, svc)
		}
	}
}

// openIncident creates an incident and queues a DOWN alert.
func (e *Engine) openIncident(ctx context.Context, svc models.Service, result Result) {
	reason := result.ErrorMessage
	if reason == "" {
		reason = "service did not respond correctly"
	}
	description := fmt.Sprintf("Service went DOWN after %d failed checks. Last error: %s",
		svc.FailureThreshold, reason)

	incident := &models.Incident{
		ServiceID:   svc.ID,
		StartedAt:   time.Now(),
		Description: &description,
	}

	if err := e.incidents.CreateIncident(ctx, incident); err != nil {
		// The database allows only one OPEN incident per service,
		// so a duplicate here is harmless.
		log.Printf("[%s] could not create incident: %v", svc.Name, err)
		return
	}

	e.queueNotification(ctx, svc, incident.ID, "DOWN")
}

// resolveIncident closes the open incident and queues a RECOVERY alert.
func (e *Engine) resolveIncident(ctx context.Context, svc models.Service) {
	incident, err := e.incidents.GetOpenIncidentByServiceID(ctx, svc.ID)
	if err != nil {
		if !errors.Is(err, repositories.ErrIncidentNotFound) {
			log.Printf("[%s] could not find open incident: %v", svc.Name, err)
		}
		return
	}

	if err := e.incidents.ResolveIncident(ctx, incident.ID); err != nil {
		log.Printf("[%s] could not resolve incident: %v", svc.Name, err)
		return
	}

	e.queueNotification(ctx, svc, incident.ID, "RECOVERY")
}

// queueNotification checks the user's preferences and, if allowed,
// inserts a PENDING notification. The Notification Engine sends it later.
func (e *Engine) queueNotification(ctx context.Context, svc models.Service, incidentID, kind string) {
	settings, err := e.settings.GetUserSettingsByUserID(ctx, svc.UserID)
	if err != nil {
		if !errors.Is(err, repositories.ErrUserSettingsNotFound) {
			log.Printf("[%s] could not read user settings: %v", svc.Name, err)
			return
		}
		// No settings row: use the defaults (everything enabled).
		settings = &models.UserSettings{
			EmailNotificationsEnabled: true,
			DownAlertsEnabled:         true,
			RecoveryAlertsEnabled:     true,
		}
	}

	if !settings.EmailNotificationsEnabled {
		return
	}
	if kind == "DOWN" && !settings.DownAlertsEnabled {
		return
	}
	if kind == "RECOVERY" && !settings.RecoveryAlertsEnabled {
		return
	}

	n := &models.Notification{IncidentID: incidentID, UserID: svc.UserID, Type: kind}
	if err := e.notifications.CreateNotification(ctx, n); err != nil {
		log.Printf("[%s] could not queue %s notification: %v", svc.Name, kind, err)
	}
}

func (e *Engine) deleteOldHistory(ctx context.Context) {
	before := time.Now().AddDate(0, 0, -e.retentionDays)

	deleted, err := e.healthChecks.DeleteOlderThan(ctx, before)
	if err != nil {
		log.Printf("cleanup: %v", err)
		return
	}
	if deleted > 0 {
		log.Printf("cleanup: removed %d old health checks", deleted)
	}
}

// start marks a service as "being checked". It returns false if it already is.
func (e *Engine) start(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.inFlight[id] {
		return false
	}
	e.inFlight[id] = true
	return true
}

func (e *Engine) finish(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.inFlight, id)
}
