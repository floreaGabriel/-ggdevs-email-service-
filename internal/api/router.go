package api

import (
	"net/http"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(handler *Handler) *http.ServeMux {
	mux := http.NewServeMux()

	// Health checks (Kubernetes probes)
	mux.HandleFunc("/healthz", handler.HealthCheck)
	mux.HandleFunc("/readyz", handler.ReadinessCheck)

	// API endpoints
	mux.HandleFunc("/api/v1/email/send", handler.SendEmail)

	return mux
}
