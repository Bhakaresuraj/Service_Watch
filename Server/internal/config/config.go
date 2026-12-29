package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds every setting the application needs.
// Values come from environment variables (or a local .env file).
type Config struct {
	// API server
	Port        string
	DatabaseURL string
	FrontendURL string // used for CORS and for links inside emails
	ReportPollMinutes int

	// ML microservice
	MLEnabled    bool
	MLServiceURL string

	// Authentication
	JWTSecret      string
	JWTExpiryHours int

	// Monitoring engine
	AllowPrivateTargets bool // false = block localhost/private IPs (SSRF protection)
	CheckWorkers        int  // size of the worker pool
	SchedulerSeconds    int  // how often the scheduler looks for due services
	RetentionDays       int  // delete health checks older than this

	// Notification engine
	NotifyPollSeconds int
	SMTPHost          string
	SMTPPort          string
	SMTPUsername      string
	SMTPPassword      string
	SMTPFrom          string
}


func Load() (*Config, error) {
    // Load local environment variables from .env
    _ = godotenv.Load()

    cfg := &Config{
        Port:              getEnv("PORT", "8080"),
        DatabaseURL:       os.Getenv("DATABASE_URL"),
        FrontendURL:       strings.TrimRight(getEnv("FRONTEND_URL", "http://localhost:5173"), "/"),
        ReportPollMinutes: getEnvInt("REPORT_POLL_MINUTES", 15),

        JWTSecret:      os.Getenv("JWT_SECRET"),
        JWTExpiryHours: getEnvInt("JWT_EXPIRY_HOURS", 24),

        AllowPrivateTargets: getEnv("ALLOW_PRIVATE_TARGETS", "false") == "true",
        CheckWorkers:        getEnvInt("CHECK_WORKERS", 10),
        SchedulerSeconds:    getEnvInt("SCHEDULER_SECONDS", 5),
        RetentionDays:       getEnvInt("RETENTION_DAYS", 30),

<<<<<<< HEAD
        NotifyPollSeconds: getEnvInt("NOTIFY_POLL_SECONDS", 10),
        SMTPHost:          os.Getenv("SMTP_HOST"),
        SMTPPort:          getEnv("SMTP_PORT", "587"),
        SMTPUsername:      os.Getenv("SMTP_USERNAME"),
        SMTPPassword:      os.Getenv("SMTP_PASSWORD"),
        SMTPFrom:          getEnv("SMTP_FROM", "ServiceWatch <no-reply@servicewatch.local>"),
    }
=======
		NotifyPollSeconds: getEnvInt("NOTIFY_POLL_SECONDS", 10),
		SMTPHost:          os.Getenv("SMTP_HOST"),
		SMTPPort:          getEnv("SMTP_PORT", "587"),
		SMTPUsername:      os.Getenv("SMTP_USERNAME"),
		SMTPPassword:      os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:          getEnv("SMTP_FROM", "ServiceWatch <no-reply@servicewatch.local>"),
		MLEnabled:    getEnv("ML_ENABLED", "true") == "true",
		MLServiceURL: strings.TrimRight(getEnv("ML_SERVICE_URL", "http://localhost:8000"), "/"),
	}
>>>>>>> feature/ml-anomaly-detection

    if cfg.DatabaseURL == "" {
        return nil, fmt.Errorf("DATABASE_URL is not configured")
    }

    if len(cfg.JWTSecret) < 16 {
        return nil, fmt.Errorf("JWT_SECRET must be set and at least 16 characters long")
    }

    return cfg, nil
}


func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		return fallback
	}

	return number
}
