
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

    // Initialize repositories
    serviceRepo := repositories.NewServiceRepository(db)
    healthRepo := repositories.NewHealthCheckRepository(db)
    incidentRepo := repositories.NewIncidentRepository(db)
    notificationRepo := repositories.NewNotificationRepository(db)
    settingsRepo := repositories.NewUserSettingsRepository(db)
    reportRepo := repositories.NewReportRepository(db)

    if cfg.AllowPrivateTargets {
        log.Println("WARNING: ALLOW_PRIVATE_TARGETS=true (use only for local development)")
    }

    // Initialize monitoring engine
    engine := monitoring.NewEngine(
        serviceRepo,
        healthRepo,
        incidentRepo,
        notificationRepo,
        settingsRepo,
        monitoring.NewChecker(cfg.AllowPrivateTargets),
        monitoring.EngineConfig{
            Workers:          cfg.CheckWorkers,
            SchedulerSeconds: cfg.SchedulerSeconds,
            RetentionDays:    cfg.RetentionDays,
        },
    )

    // Initialize mailer
    mailer := notifications.NewMailer(
        cfg.SMTPHost,
        cfg.SMTPPort,
        cfg.SMTPUsername,
        cfg.SMTPPassword,
        cfg.SMTPFrom,
    )

    // Initialize notification processor
    processor := notifications.NewProcessor(
        notificationRepo,
        mailer,
        cfg.NotifyPollSeconds,
        cfg.FrontendURL,
    )

    // Initialize report scheduler
    reportScheduler := notifications.NewReportScheduler(
        reportRepo,
        mailer,
        cfg.ReportPollMinutes,
        cfg.FrontendURL,
    )

    // Handle graceful shutdown
    ctx, stop := signal.NotifyContext(
        context.Background(),
        syscall.SIGINT,
        syscall.SIGTERM,
    )
    defer stop()

    // Run all three background engines concurrently
    var wg sync.WaitGroup
    wg.Add(3)

    // 1. Monitoring Engine
    go func() {
        defer wg.Done()
        engine.Run(ctx)
    }()

    // 2. Notification Engine
    go func() {
        defer wg.Done()
        processor.Run(ctx)
    }()

    // 3. Report Scheduler
    go func() {
        defer wg.Done()
        reportScheduler.Run(ctx)
    }()

    log.Println("Service Watch worker started successfully")

    // Wait until all engines stop
    wg.Wait()

    log.Println("Worker stopped")
}
