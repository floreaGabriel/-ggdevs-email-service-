package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/floreaGabriel/ggdevs-email-service/internal/email"
)

// Handler handles HTTP requests for the email API
type Handler struct {
	emailService *email.Service
	logger       *slog.Logger
}

// NewHandler creates a new API handler
func NewHandler(emailService *email.Service, logger *slog.Logger) *Handler {
	return &Handler{
		emailService: emailService,
		logger:       logger,
	}
}

// SendEmail handles POST /api/v1/email/send
func (h *Handler) SendEmail(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Only accept POST
	if r.Method != http.MethodPost {
		h.errorResponse(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req email.SendRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode request", "error", err)
		h.errorResponse(w, "invalid request body", http.StatusBadRequest)
		return
	}

	// Log request (without sensitive data)
	h.logger.Info("sending email",
		"to_count", len(req.To),
		"subject", req.Subject,
	)

	// Send email
	start := time.Now()
	if err := h.emailService.Send(ctx, &req); err != nil {
		duration := time.Since(start)
		h.logger.Error("failed to send email",
			"error", err,
			"duration_ms", duration.Milliseconds(),
		)
		h.errorResponse(w, fmt.Sprintf("failed to send email: %v", err), http.StatusInternalServerError)
		return
	}

	duration := time.Since(start)
	h.logger.Info("email sent successfully",
		"duration_ms", duration.Milliseconds(),
	)

	// Success response
	response := email.SendResponse{
		Success:   true,
		MessageID: fmt.Sprintf("%d", time.Now().UnixNano()), // Simple message ID for now
	}

	h.jsonResponse(w, response, http.StatusOK)
}

// HealthCheck handles GET /healthz
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// ReadinessCheck handles GET /readyz
func (h *Handler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	// For now, same as health check
	// Later we can add checks for SMTP connectivity, queue, etc.
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("READY"))
}

// jsonResponse writes a JSON response
func (h *Handler) jsonResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("failed to encode response", "error", err)
	}
}

// errorResponse writes an error response
func (h *Handler) errorResponse(w http.ResponseWriter, message string, statusCode int) {
	response := email.SendResponse{
		Success: false,
		Error:   message,
	}
	h.jsonResponse(w, response, statusCode)
}
