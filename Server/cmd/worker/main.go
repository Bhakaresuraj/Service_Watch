// Command worker runs the two background engines:
//
//	Monitoring Engine   - checks websites and APIs, creates incidents
//	Notification Engine - sends email alerts
//
// It is a separate program from the API, exactly like in the
// architecture diagram.
package main

import (
	"context"
	"log"
	"os/signal"
	"sync"
	"syscall"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/config"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/database"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/monitoring"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/notifications"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error: ", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()
	log.Println("PostgreSQL connected successfully")

	serviceRepo := repositories.NewServiceRepository(db)
	healthRepo := repositories.NewHealthCheckRepository(db)
	incidentRepo := repositories.NewIncidentRepository(db)
	notificationRepo := repositories.NewNotificationRepository(db)
	settingsRepo := repositories.NewUserSettingsRepository(db)

	if cfg.AllowPrivateTargets {
		log.Println("WARNING: ALLOW_PRIVATE_TARGETS=true (use only for local development)")
	}

	engine := monitoring.NewEngine(
		serviceRepo, healthRepo, incidentRepo, notificationRepo, settingsRepo,
		monitoring.NewChecker(cfg.AllowPrivateTargets),
		monitoring.EngineConfig{
			Workers:          cfg.CheckWorkers,
			SchedulerSeconds: cfg.SchedulerSeconds,
			RetentionDays:    cfg.RetentionDays,
		},
	)

	mailer := notifications.NewMailer(
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom,
	)
	processor := notifications.NewProcessor(notificationRepo, mailer, cfg.NotifyPollSeconds, cfg.FrontendURL)

	// ctx is cancelled when the user presses Ctrl+C.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Run both engines at the same time (each in its own goroutine).
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		engine.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		processor.Run(ctx)
	}()

	wg.Wait()
	log.Println("worker stopped")
}
