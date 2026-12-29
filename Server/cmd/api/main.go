// Command api starts the REST API used by the React frontend.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/config"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/database"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/handlers"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/mlclient"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/routes"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/services"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/notifications"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error: ", err)
	}

	// 2. Connect to PostgreSQL
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()
	log.Println("PostgreSQL connected successfully")

	// 3. Repositories (database access)
	userRepo := repositories.NewUserRepository(db)
	settingsRepo := repositories.NewUserSettingsRepository(db)
	serviceRepo := repositories.NewServiceRepository(db)
	healthRepo := repositories.NewHealthCheckRepository(db)
	incidentRepo := repositories.NewIncidentRepository(db)
	notificationRepo := repositories.NewNotificationRepository(db)
<<<<<<< HEAD
	reportRepo := repositories.NewReportRepository(db)
=======
	mlRepo := repositories.NewMLPredictionRepository(db)
>>>>>>> feature/ml-anomaly-detection

	// 4. Services (business logic)
	authService := services.NewAuthService(
		userRepo, settingsRepo, cfg.JWTSecret,
		time.Duration(cfg.JWTExpiryHours)*time.Hour,
	)
	serviceManager := services.NewServiceManager(serviceRepo, healthRepo, incidentRepo, cfg.AllowPrivateTargets)
	dashboardService := services.NewDashboardService(serviceRepo, healthRepo, incidentRepo, notificationRepo)
	settingsService := services.NewSettingsService(settingsRepo)
	mailer := notifications.NewMailer(
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPFrom,
	)
	reportScheduler := notifications.NewReportScheduler(reportRepo, mailer, cfg.ReportPollMinutes, cfg.FrontendURL)

	// 5. Handlers (HTTP) and routes (URLs)

router := routes.New(routes.Handlers{
    Health:    handlers.NewHealthHandler(db),
    Auth:      handlers.NewAuthHandler(authService),
    Service:   handlers.NewServiceHandler(serviceManager),
    Dashboard: handlers.NewDashboardHandler(dashboardService),
    Settings:  handlers.NewSettingsHandler(settingsService, reportScheduler),
}, cfg.JWTSecret, cfg.FrontendURL)

	mlClient := mlclient.New(cfg.MLServiceURL, cfg.MLEnabled)
	mlService := services.NewMLService(serviceRepo, healthRepo, mlRepo, mlClient)

	// 5. Handlers (HTTP) and routes (URLs)
	router := routes.New(routes.Handlers{
		Health:    handlers.NewHealthHandler(db),
		Auth:      handlers.NewAuthHandler(authService),
		Service:   handlers.NewServiceHandler(serviceManager),
		Dashboard: handlers.NewDashboardHandler(dashboardService),
		Settings:  handlers.NewSettingsHandler(settingsService),
		ML:        handlers.NewMLHandler(mlService),
	}, cfg.JWTSecret, cfg.FrontendURL)

	// 6. Start the HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}


	// Run the server in a goroutine so main can wait for Ctrl+C.
	go func() {
		log.Println("ServiceWatch API starting on port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server error: ", err)
		}
	}()

	// 7. Graceful shutdown: finish running requests before exiting.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down API...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}