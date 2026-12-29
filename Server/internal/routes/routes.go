package routes

import (
	"net/http"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/handlers"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/middleware"
)

// Handlers groups every handler so New() has a short signature.
type Handlers struct {
	Health    *handlers.HealthHandler
	Auth      *handlers.AuthHandler
	Service   *handlers.ServiceHandler
	Dashboard *handlers.DashboardHandler
	Settings  *handlers.SettingsHandler
	ML *handlers.MLHandler
}

// New builds the router: URL pattern -> handler function.
func New(h Handlers, jwtSecret, frontendURL string) http.Handler {
	mux := http.NewServeMux()

	// ---- Public routes (no login needed) ----
	mux.HandleFunc("GET /health", h.Health.Health)
	mux.HandleFunc("GET /ready", h.Health.Ready)
	mux.HandleFunc("POST /api/auth/register", h.Auth.Register)
	mux.HandleFunc("POST /api/auth/login", h.Auth.Login)

	// ---- Protected routes (JWT required) ----
	protected := http.NewServeMux()
	protected.HandleFunc("GET /api/auth/me", h.Auth.Me)

	protected.HandleFunc("GET /api/dashboard", h.Dashboard.Stats)
	protected.HandleFunc("GET /api/incidents", h.Dashboard.Incidents)
	protected.HandleFunc("GET /api/notifications", h.Dashboard.Notifications)

	protected.HandleFunc("GET /api/services", h.Service.List)
	protected.HandleFunc("POST /api/services", h.Service.Create)
	protected.HandleFunc("GET /api/services/{id}", h.Service.Get)
	protected.HandleFunc("PUT /api/services/{id}", h.Service.Update)
	protected.HandleFunc("DELETE /api/services/{id}", h.Service.Delete)
	protected.HandleFunc("GET /api/services/{id}/health-checks", h.Service.HealthChecks)
	protected.HandleFunc("GET /api/services/{id}/incidents", h.Service.Incidents)

	protected.HandleFunc("GET /api/settings", h.Settings.Get)
	protected.HandleFunc("PUT /api/settings", h.Settings.Update)
<<<<<<< HEAD
	protected.HandleFunc("POST /api/settings/send-test-report", h.Settings.SendTestReport)
=======
	protected.HandleFunc("GET /api/ml/health", h.ML.Health)
	protected.HandleFunc("GET /api/services/{id}/ml-insights", h.ML.Insights)
	protected.HandleFunc("GET /api/services/{id}/ml-history", h.ML.History)
>>>>>>> feature/ml-anomaly-detection

	// Anything under /api/ that is not public goes through the Auth middleware.
	mux.Handle("/api/", middleware.Auth(jwtSecret)(protected))

	// Global middleware wraps everything: Recover -> Logger -> CORS -> routes.
	var handler http.Handler = mux
	handler = middleware.CORS(frontendURL)(handler)
	handler = middleware.Logger(handler)
	handler = middleware.Recover(handler)

	return handler
}
